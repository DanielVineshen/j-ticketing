package service

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	dto "j-ticketing/internal/core/dto/visitor_analytics"
	"j-ticketing/pkg/utils"
	"log"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

type VisitorAnalyticsService struct {
	tempoBaseURL string
	username     string
	password     string
	// Add HTTP client with connection pooling
	httpClient        *http.Client
	clickHouseService *ClickHouseService
}

func NewVisitorAnalyticsService(tempoBaseURL, username, password string, clickHouseService *ClickHouseService) *VisitorAnalyticsService {
	// Configure HTTP client with connection pooling and timeouts
	transport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     90 * time.Second,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true,
		},
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   60 * time.Second, // Increased timeout for larger requests
	}

	return &VisitorAnalyticsService{
		tempoBaseURL:      tempoBaseURL,
		username:          username,
		password:          password,
		httpClient:        client,
		clickHouseService: clickHouseService,
	}
}

// Batch processing structure
type TraceProcessor struct {
	spans []Span
	mu    sync.RWMutex
}

func (tp *TraceProcessor) AddSpans(spans []Span) {
	tp.mu.Lock()
	defer tp.mu.Unlock()
	tp.spans = append(tp.spans, spans...)
}

func (tp *TraceProcessor) GetSpans() []Span {
	tp.mu.RLock()
	defer tp.mu.RUnlock()
	return tp.spans
}

// Updated structures (keeping existing ones)
type TempoSearchResponse struct {
	Traces  []TempoTraceResult `json:"traces"`
	Metrics TempoMetrics       `json:"metrics"`
}

type TempoTraceResult struct {
	TraceID           string         `json:"traceID"`
	RootServiceName   string         `json:"rootServiceName"`
	RootTraceName     string         `json:"rootTraceName"`
	StartTimeUnixNano string         `json:"startTimeUnixNano"`
	DurationMs        int            `json:"durationMs"`
	SpanSet           *TempoSpanSet  `json:"spanSet,omitempty"`
	SpanSets          []TempoSpanSet `json:"spanSets,omitempty"`
}

type TempoSpanSet struct {
	Spans   []TempoSpan `json:"spans"`
	Matched int         `json:"matched"`
}

type TempoSpan struct {
	SpanID            string      `json:"spanID"`
	StartTimeUnixNano string      `json:"startTimeUnixNano"`
	DurationNanos     string      `json:"durationNanos"`
	Attributes        []Attribute `json:"attributes"`
}

type TempoMetrics struct {
	InspectedBytes  string `json:"inspectedBytes"`
	TotalBlocks     int    `json:"totalBlocks"`
	CompletedJobs   int    `json:"completedJobs"`
	TotalJobs       int    `json:"totalJobs"`
	TotalBlockBytes string `json:"totalBlockBytes"`
}

// Keep existing structures for trace details
type TempoBatchResponse struct {
	Batches []ResourceSpan `json:"batches"`
}

type TempoDirectResponse []ResourceSpan

type ResourceSpan struct {
	Resource   Resource    `json:"resource"`
	ScopeSpans []ScopeSpan `json:"scopeSpans"`
}

type Resource struct {
	Attributes []Attribute `json:"attributes"`
}

type ScopeSpan struct {
	Scope Scope  `json:"scope"`
	Spans []Span `json:"spans"`
}

type Scope struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type Span struct {
	TraceID           string      `json:"traceId"`
	SpanID            string      `json:"spanId"`
	Name              string      `json:"name"`
	Kind              interface{} `json:"kind"`
	StartTimeUnixNano string      `json:"startTimeUnixNano"`
	EndTimeUnixNano   string      `json:"endTimeUnixNano"`
	Attributes        []Attribute `json:"attributes"`
	Status            *SpanStatus `json:"status,omitempty"`
	Events            []SpanEvent `json:"events,omitempty"`
	Links             []SpanLink  `json:"links,omitempty"`
}

type SpanStatus struct {
	Code    int    `json:"code"`
	Message string `json:"message,omitempty"`
}

type SpanEvent struct {
	TimeUnixNano string      `json:"timeUnixNano"`
	Name         string      `json:"name"`
	Attributes   []Attribute `json:"attributes,omitempty"`
}

type SpanLink struct {
	TraceID    string      `json:"traceId"`
	SpanID     string      `json:"spanId"`
	Attributes []Attribute `json:"attributes,omitempty"`
}

type Attribute struct {
	Key   string         `json:"key"`
	Value AttributeValue `json:"value"`
}

type AttributeValue struct {
	StringValue string      `json:"stringValue,omitempty"`
	BoolValue   bool        `json:"boolValue,omitempty"`
	IntValue    interface{} `json:"intValue,omitempty"`
	DoubleValue float64     `json:"doubleValue,omitempty"`
}

// OPTIMIZATION 1: Use TraceQL to filter at source and get spans directly
func (s *VisitorAnalyticsService) queryTempoTraces(startDate, endDate string) ([]Span, error) {
	startTime, err := time.Parse(utils.DateOnlyFormat, startDate)
	if err != nil {
		return nil, fmt.Errorf("invalid start date: %w", err)
	}

	endTime, err := time.Parse(utils.DateOnlyFormat, endDate)
	if err != nil {
		return nil, fmt.Errorf("invalid end date: %w", err)
	}

	endTime = endTime.Add(24 * time.Hour)

	// Try TraceQL first for better performance
	spans, err := s.queryWithTraceQL(startTime, endTime)
	if err != nil {
		log.Printf("TraceQL query failed, falling back to search: %v", err)
		// Fallback to optimized search approach
		return s.queryTempoSearchOptimized(startTime, endTime)
	}

	return spans, nil
}

// OPTIMIZATION 2: Use TraceQL to get spans with required attributes directly
func (s *VisitorAnalyticsService) queryWithTraceQL(startTime, endTime time.Time) ([]Span, error) {
	// TraceQL query to get spans with visitor attributes
	traceQLQuery := `{span.visitor.id != nil}`

	params := url.Values{}
	params.Add("q", traceQLQuery)
	params.Add("start", strconv.FormatInt(startTime.Unix(), 10))
	params.Add("end", strconv.FormatInt(endTime.Unix(), 10))
	params.Add("limit", "10000")
	params.Add("spss", "10") // spans per span-set

	searchURL := fmt.Sprintf("%s/api/search?%s", s.tempoBaseURL, params.Encode())
	log.Printf("DEBUG: TraceQL Query URL: %s", searchURL)

	req, err := http.NewRequest("GET", searchURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create TraceQL request: %w", err)
	}

	if s.username != "" && s.password != "" {
		req.SetBasicAuth(s.username, s.password)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute TraceQL query: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read TraceQL response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("TraceQL API returned status %d: %s", resp.StatusCode, string(body))
	}

	var searchResponse TempoSearchResponse
	if err := json.Unmarshal(body, &searchResponse); err != nil {
		return nil, fmt.Errorf("failed to parse TraceQL response: %w", err)
	}

	// Extract spans directly from the search response
	var allSpans []Span
	for _, traceResult := range searchResponse.Traces {
		// Check if spans are already included in the response
		if traceResult.SpanSet != nil && len(traceResult.SpanSet.Spans) > 0 {
			spans := s.convertTempoSpansToSpans(traceResult.SpanSet.Spans, traceResult.TraceID)
			allSpans = append(allSpans, spans...)
		} else if len(traceResult.SpanSets) > 0 {
			for _, spanSet := range traceResult.SpanSets {
				spans := s.convertTempoSpansToSpans(spanSet.Spans, traceResult.TraceID)
				allSpans = append(allSpans, spans...)
			}
		}
	}

	log.Printf("DEBUG: TraceQL extracted %d spans directly", len(allSpans))
	return allSpans, nil
}

// Convert TempoSpan to Span format
func (s *VisitorAnalyticsService) convertTempoSpansToSpans(tempoSpans []TempoSpan, traceID string) []Span {
	var spans []Span
	for _, tempoSpan := range tempoSpans {
		// Calculate end time from start time + duration
		startNano, _ := strconv.ParseInt(tempoSpan.StartTimeUnixNano, 10, 64)
		durationNano, _ := strconv.ParseInt(tempoSpan.DurationNanos, 10, 64)
		endNano := startNano + durationNano

		span := Span{
			TraceID:           traceID,
			SpanID:            tempoSpan.SpanID,
			StartTimeUnixNano: tempoSpan.StartTimeUnixNano,
			EndTimeUnixNano:   strconv.FormatInt(endNano, 10),
			Attributes:        tempoSpan.Attributes,
		}
		spans = append(spans, span)
	}
	return spans
}

// OPTIMIZATION 3: Batch process trace details with concurrency
func (s *VisitorAnalyticsService) queryTempoSearchOptimized(startTime, endTime time.Time) ([]Span, error) {
	params := url.Values{}
	params.Add("start", strconv.FormatInt(startTime.Unix(), 10))
	params.Add("end", strconv.FormatInt(endTime.Unix(), 10))
	params.Add("limit", "10000")

	searchURL := fmt.Sprintf("%s/api/search?%s", s.tempoBaseURL, params.Encode())
	log.Printf("DEBUG: Search URL: %s", searchURL)

	req, err := http.NewRequest("GET", searchURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if s.username != "" && s.password != "" {
		req.SetBasicAuth(s.username, s.password)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to query Tempo: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tempo API returned status %d: %s", resp.StatusCode, string(body))
	}

	var searchResponse TempoSearchResponse
	if err := json.Unmarshal(body, &searchResponse); err != nil {
		return nil, fmt.Errorf("failed to parse Tempo search response: %w", err)
	}

	log.Printf("DEBUG: Found %d traces, processing with concurrency", len(searchResponse.Traces))

	// OPTIMIZATION 4: Process traces concurrently with worker pool
	return s.fetchTraceDetailsConcurrently(searchResponse.Traces)
}

// Concurrent trace processing with worker pool
func (s *VisitorAnalyticsService) fetchTraceDetailsConcurrently(traces []TempoTraceResult) ([]Span, error) {
	const maxWorkers = 10 // Adjust based on your Tempo server capacity
	const batchSize = 20  // Process traces in batches

	processor := &TraceProcessor{}
	var wg sync.WaitGroup

	// Create worker pool
	traceChan := make(chan []TempoTraceResult, len(traces)/batchSize+1)

	// Start workers
	for i := 0; i < maxWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for traceBatch := range traceChan {
				spans := s.processBatch(traceBatch)
				if len(spans) > 0 {
					processor.AddSpans(spans)
				}
			}
		}()
	}

	// Send work in batches
	go func() {
		defer close(traceChan)
		for i := 0; i < len(traces); i += batchSize {
			end := i + batchSize
			if end > len(traces) {
				end = len(traces)
			}
			traceChan <- traces[i:end]
		}
	}()

	wg.Wait()

	allSpans := processor.GetSpans()
	log.Printf("DEBUG: Concurrent processing completed, total spans: %d", len(allSpans))
	return allSpans, nil
}

// Process a batch of traces
func (s *VisitorAnalyticsService) processBatch(traces []TempoTraceResult) []Span {
	var batchSpans []Span

	for _, trace := range traces {
		spans, err := s.fetchTraceDetailsWithTimeout(trace.TraceID)
		if err != nil {
			log.Printf("DEBUG: Failed to fetch trace %s: %v", trace.TraceID, err)
			continue
		}
		batchSpans = append(batchSpans, spans...)
	}

	return batchSpans
}

// Fetch trace details with timeout and retry
func (s *VisitorAnalyticsService) fetchTraceDetailsWithTimeout(traceID string) ([]Span, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	traceURL := fmt.Sprintf("%s/api/traces/%s", s.tempoBaseURL, traceID)

	req, err := http.NewRequestWithContext(ctx, "GET", traceURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create trace request: %w", err)
	}

	if s.username != "" && s.password != "" {
		req.SetBasicAuth(s.username, s.password)
	}

	req.Header.Set("Accept", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch trace: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read trace response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("trace API returned status %d", resp.StatusCode)
	}

	// Try parsing formats (keeping existing logic)
	var batchResponse TempoBatchResponse
	if err := json.Unmarshal(body, &batchResponse); err == nil && len(batchResponse.Batches) > 0 {
		return s.extractSpansFromBatchResponse(batchResponse.Batches), nil
	}

	var directResponse TempoDirectResponse
	if err := json.Unmarshal(body, &directResponse); err == nil && len(directResponse) > 0 {
		return s.extractSpansFromBatchResponse(directResponse), nil
	}

	return nil, fmt.Errorf("failed to parse trace response for %s", traceID)
}

// OPTIMIZATION 5: Cache and reuse computed data structures
type AnalyticsCache struct {
	dailyStats     map[string]*dto.NewVsReturningTrend
	uniqueVisitors map[string]map[string]bool
	hourlyStats    map[int]int
	dayStats       map[string]int
	deviceStats    map[string]int
	durations      map[string][]time.Duration
	mu             sync.RWMutex
}

func NewAnalyticsCache(startDate, endDate string) *AnalyticsCache {
	cache := &AnalyticsCache{
		dailyStats:     make(map[string]*dto.NewVsReturningTrend),
		uniqueVisitors: make(map[string]map[string]bool),
		hourlyStats:    make(map[int]int),
		dayStats:       make(map[string]int),
		deviceStats:    make(map[string]int),
		durations:      make(map[string][]time.Duration),
	}

	// Initialize data structures
	dates := generateDateRange(startDate, endDate)
	for _, date := range dates {
		cache.dailyStats[date] = &dto.NewVsReturningTrend{
			Date:              date,
			NewVisitors:       0,
			ReturningVisitors: 0,
			TotalVisitors:     0,
		}
		cache.uniqueVisitors[date] = make(map[string]bool)
		cache.durations[date] = []time.Duration{}
	}

	// Initialize hourly stats
	for i := 0; i < 24; i++ {
		cache.hourlyStats[i] = 0
	}

	// Initialize day stats
	days := []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}
	for _, day := range days {
		cache.dayStats[day] = 0
	}

	// Initialize device stats
	devices := []string{"Desktop", "Mobile", "Tablet", "Unknown"}
	for _, device := range devices {
		cache.deviceStats[device] = 0
	}

	return cache
}

// OPTIMIZATION 6: Single-pass processing for all analytics
func (s *VisitorAnalyticsService) ProcessAllAnalytics(startDate, endDate string) (*AllAnalyticsResult, error) {
	traces, err := s.queryTempoTraces(startDate, endDate)
	if err != nil {
		log.Printf("Warning: Failed to query Tempo traces: %v", err)
		return s.getEmptyAllAnalytics(startDate, endDate), nil
	}

	cache := NewAnalyticsCache(startDate, endDate)

	// Single pass through all spans
	for _, span := range traces {
		s.processSpanForAllAnalytics(span, cache)
	}

	return s.buildAllAnalyticsResult(cache, startDate, endDate), nil
}

func (s *VisitorAnalyticsService) processSpanForAllAnalytics(span Span, cache *AnalyticsCache) {
	cache.mu.Lock()
	defer cache.mu.Unlock()

	date := s.extractDateFromTrace(span)
	if date == "" {
		return
	}

	visitorID := s.getAttributeStringValue(span.Attributes, "visitor.id")
	isNew := s.getAttributeBoolValue(span.Attributes, "visitor.is_new")
	hour := s.extractHourFromTrace(span)
	dayOfWeek := s.extractDayOfWeekFromTrace(span)
	deviceType := s.determineDeviceType(span)
	duration := s.calculateSessionDuration(span)

	// Process new vs returning
	if stats, exists := cache.dailyStats[date]; exists {
		if isNew {
			stats.NewVisitors++
		} else {
			stats.ReturningVisitors++
		}
		stats.TotalVisitors++
	}

	// Process unique visitors
	if visitorID != "" {
		if visitors, exists := cache.uniqueVisitors[date]; exists {
			visitors[visitorID] = true
		}
	}

	// Process peak time
	if hour >= 0 && hour <= 23 {
		cache.hourlyStats[hour]++
	}

	// Process peak day
	if dayOfWeek != "" {
		cache.dayStats[dayOfWeek]++
	}

	// Process device
	cache.deviceStats[deviceType]++

	// Process session duration
	if duration > 0 {
		if durations, exists := cache.durations[date]; exists {
			cache.durations[date] = append(durations, duration)
		}
	}
}

type AllAnalyticsResult struct {
	NewVsReturning  *dto.NewVsReturningVisitorsResponse
	UniqueVisitors  *dto.TotalUniqueVisitorsResponse
	PeakTime        *dto.PeakTimeAnalysisResponse
	PeakDay         *dto.PeakDayAnalysisResponse
	SessionDuration *dto.AverageSessionDurationResponse
	DeviceAnalysis  *dto.VisitorsByDeviceResponse
}

// Individual method implementations using cached processing
func (s *VisitorAnalyticsService) GetNewVsReturningVisitors(startDate, endDate string) (*dto.NewVsReturningVisitorsResponse, error) {
	result, err := s.ProcessAllAnalytics(startDate, endDate)
	if err != nil {
		return nil, err
	}
	return result.NewVsReturning, nil
}

func (s *VisitorAnalyticsService) GetTotalUniqueVisitors(startDate, endDate string) (*dto.TotalUniqueVisitorsResponse, error) {
	result, err := s.clickHouseService.QueryUniqueVisitors(startDate, endDate)
	if err != nil {
		log.Printf("[VisitorAnalytics] ClickHouse unique visitors query failed: %v", err)
		return s.getEmptyUniqueVisitorsResponse(startDate, endDate), nil
	}

	// ClickHouse only returns rows that have data; fill in missing dates with 0
	// so the trend array always covers the full requested range.
	result.UniqueVisitorsTrend = fillMissingDates(result.UniqueVisitorsTrend, startDate, endDate)

	return result, nil
}

func fillMissingDates(trend []dto.UniqueVisitorsTrend, startDate, endDate string) []dto.UniqueVisitorsTrend {
	// Index existing data by date for O(1) lookup
	existing := make(map[string]int, len(trend))
	for _, t := range trend {
		existing[t.Date] = t.UniqueVisitors
	}

	start, _ := time.Parse(utils.DateOnlyFormat, startDate)
	end, _ := time.Parse(utils.DateOnlyFormat, endDate)

	var filled []dto.UniqueVisitorsTrend
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		dateStr := d.Format(utils.DateOnlyFormat)
		filled = append(filled, dto.UniqueVisitorsTrend{
			Date:           dateStr,
			UniqueVisitors: existing[dateStr], // 0 if absent
		})
	}

	return filled
}

//// queryClickHouseOnlineNow fetches the count of unique IPs active in the last 5 minutes from ClickHouse.
//func (s *VisitorAnalyticsService) queryClickHouseOnlineNow() (int, error) {
//	query := `
//SELECT
//    uniq(client_ip) AS online_now
//FROM analytics.access_logs
//WHERE timestamp >= now() - INTERVAL 5 MINUTE
//FORMAT JSON
//`
//	req, err := http.NewRequest("POST", s.clickhouseBaseURL, strings.NewReader(query))
//	if err != nil {
//		return 0, fmt.Errorf("failed to create ClickHouse request: %w", err)
//	}
//
//	if s.clickhouseUsername != "" {
//		req.SetBasicAuth(s.clickhouseUsername, s.clickhousePassword)
//	}
//	req.Header.Set("Content-Type", "text/plain")
//
//	resp, err := s.httpClient.Do(req)
//	if err != nil {
//		return 0, fmt.Errorf("failed to query ClickHouse: %w", err)
//	}
//	defer resp.Body.Close()
//
//	body, err := io.ReadAll(resp.Body)
//	if err != nil {
//		return 0, fmt.Errorf("failed to read ClickHouse response: %w", err)
//	}
//
//	if resp.StatusCode != http.StatusOK {
//		return 0, fmt.Errorf("ClickHouse returned status %d: %s", resp.StatusCode, string(body))
//	}
//
//	var chResp struct {
//		Data []struct {
//			OnlineNow string `json:"online_now"`
//		} `json:"data"`
//	}
//	if err := json.Unmarshal(body, &chResp); err != nil {
//		return 0, fmt.Errorf("failed to parse ClickHouse response: %w", err)
//	}
//
//	if len(chResp.Data) == 0 {
//		return 0, nil
//	}
//
//	count, err := strconv.Atoi(chResp.Data[0].OnlineNow)
//	if err != nil {
//		return 0, fmt.Errorf("failed to parse online_now value %q: %w", chResp.Data[0].OnlineNow, err)
//	}
//
//	return count, nil
//}

func (s *VisitorAnalyticsService) GetPeakTimeAnalysis(startDate, endDate string) (*dto.PeakTimeAnalysisResponse, error) {
	result, err := s.ProcessAllAnalytics(startDate, endDate)
	if err != nil {
		return nil, err
	}
	return result.PeakTime, nil
}

func (s *VisitorAnalyticsService) GetPeakDayAnalysis(startDate, endDate string) (*dto.PeakDayAnalysisResponse, error) {
	result, err := s.ProcessAllAnalytics(startDate, endDate)
	if err != nil {
		return nil, err
	}
	return result.PeakDay, nil
}

func (s *VisitorAnalyticsService) GetAverageSessionDuration(startDate, endDate string) (*dto.AverageSessionDurationResponse, error) {
	result, err := s.ProcessAllAnalytics(startDate, endDate)
	if err != nil {
		return nil, err
	}
	return result.SessionDuration, nil
}

func (s *VisitorAnalyticsService) GetVisitorsByDevice(startDate, endDate string) (*dto.VisitorsByDeviceResponse, error) {
	result, err := s.ProcessAllAnalytics(startDate, endDate)
	if err != nil {
		return nil, err
	}
	return result.DeviceAnalysis, nil
}

// Helper methods (keeping existing implementations)
func (s *VisitorAnalyticsService) extractSpansFromBatchResponse(response []ResourceSpan) []Span {
	var spans []Span
	for _, resourceSpan := range response {
		for _, scopeSpan := range resourceSpan.ScopeSpans {
			for _, span := range scopeSpan.Spans {
				decodedSpan := s.decodeSpanIDs(span)
				spans = append(spans, decodedSpan)
			}
		}
	}
	return spans
}

func (s *VisitorAnalyticsService) decodeSpanIDs(span Span) Span {
	if span.TraceID != "" {
		if decoded, err := base64.StdEncoding.DecodeString(span.TraceID); err == nil {
			span.TraceID = fmt.Sprintf("%x", decoded)
		}
	}

	if span.SpanID != "" {
		if decoded, err := base64.StdEncoding.DecodeString(span.SpanID); err == nil {
			span.SpanID = fmt.Sprintf("%x", decoded)
		}
	}

	return span
}

// Keep all existing helper methods for extracting data from spans
func (s *VisitorAnalyticsService) getAttributeStringValue(attributes []Attribute, key string) string {
	for _, attr := range attributes {
		if attr.Key == key {
			return attr.Value.StringValue
		}
	}
	return ""
}

func (s *VisitorAnalyticsService) getAttributeBoolValue(attributes []Attribute, key string) bool {
	for _, attr := range attributes {
		if attr.Key == key {
			return attr.Value.BoolValue
		}
	}
	return false
}

func (s *VisitorAnalyticsService) getAttributeIntValue(attributes []Attribute, key string) int64 {
	for _, attr := range attributes {
		if attr.Key == key {
			switch v := attr.Value.IntValue.(type) {
			case int64:
				return v
			case float64:
				return int64(v)
			case string:
				if val, err := strconv.ParseInt(v, 10, 64); err == nil {
					return val
				}
			case int:
				return int64(v)
			case nil:
				return 0
			}
		}
	}
	return 0
}

func (s *VisitorAnalyticsService) extractDateFromTrace(span Span) string {
	nanoTime, err := strconv.ParseInt(span.StartTimeUnixNano, 10, 64)
	if err != nil {
		return ""
	}

	location, err := time.LoadLocation("Asia/Kuala_Lumpur")
	if err != nil {
		location = time.UTC
	}

	timestamp := time.Unix(0, nanoTime).In(location)
	return timestamp.Format(utils.DateOnlyFormat)
}

func (s *VisitorAnalyticsService) extractHourFromTrace(span Span) int {
	nanoTime, err := strconv.ParseInt(span.StartTimeUnixNano, 10, 64)
	if err != nil {
		return -1
	}

	location, err := time.LoadLocation("Asia/Kuala_Lumpur")
	if err != nil {
		location = time.UTC
	}

	timestamp := time.Unix(0, nanoTime).In(location)
	return timestamp.Hour()
}

func (s *VisitorAnalyticsService) extractDayOfWeekFromTrace(span Span) string {
	nanoTime, err := strconv.ParseInt(span.StartTimeUnixNano, 10, 64)
	if err != nil {
		return ""
	}

	location, err := time.LoadLocation("Asia/Kuala_Lumpur")
	if err != nil {
		location = time.UTC
	}

	timestamp := time.Unix(0, nanoTime).In(location)
	return timestamp.Weekday().String()
}

func (s *VisitorAnalyticsService) calculateSessionDuration(span Span) time.Duration {
	startNano, err1 := strconv.ParseInt(span.StartTimeUnixNano, 10, 64)
	endNano, err2 := strconv.ParseInt(span.EndTimeUnixNano, 10, 64)

	if err1 != nil || err2 != nil {
		return 0
	}

	return time.Duration(endNano - startNano)
}

func (s *VisitorAnalyticsService) determineDeviceType(span Span) string {
	userAgent := s.getAttributeStringValue(span.Attributes, "visitor.user_agent")
	osName := s.getAttributeStringValue(span.Attributes, "visitor.os_name")
	deviceType := s.getAttributeStringValue(span.Attributes, "visitor.device_type")

	if deviceType != "" && deviceType != "unknown" {
		return strings.Title(strings.ToLower(deviceType))
	}

	userAgentLower := strings.ToLower(userAgent)
	osNameLower := strings.ToLower(osName)

	if strings.Contains(userAgentLower, "mobile") ||
		strings.Contains(userAgentLower, "android") ||
		strings.Contains(osNameLower, "android") ||
		strings.Contains(osNameLower, "ios") {
		return "Mobile"
	}

	if strings.Contains(userAgentLower, "tablet") ||
		strings.Contains(userAgentLower, "ipad") {
		return "Tablet"
	}

	if strings.Contains(osNameLower, "windows") ||
		strings.Contains(osNameLower, "macos") ||
		strings.Contains(osNameLower, "linux") ||
		strings.Contains(userAgentLower, "windows") ||
		strings.Contains(userAgentLower, "macintosh") {
		return "Desktop"
	}

	return "Unknown"
}

func generateDateRange(startDate, endDate string) []string {
	start, _ := time.Parse(utils.DateOnlyFormat, startDate)
	end, _ := time.Parse(utils.DateOnlyFormat, endDate)

	var dates []string
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		dates = append(dates, d.Format(utils.DateOnlyFormat))
	}

	return dates
}

// Build final analytics result from cache
func (s *VisitorAnalyticsService) buildAllAnalyticsResult(cache *AnalyticsCache, startDate, endDate string) *AllAnalyticsResult {
	dates := generateDateRange(startDate, endDate)

	// Build New vs Returning response
	var newVsReturningTrend []dto.NewVsReturningTrend
	for _, date := range dates {
		newVsReturningTrend = append(newVsReturningTrend, *cache.dailyStats[date])
	}

	// Build Unique Visitors response
	var uniqueVisitorsTrend []dto.UniqueVisitorsTrend
	totalUniqueVisitors := 0
	allVisitors := make(map[string]bool)

	for _, date := range dates {
		uniqueCount := len(cache.uniqueVisitors[date])
		uniqueVisitorsTrend = append(uniqueVisitorsTrend, dto.UniqueVisitorsTrend{
			Date:           date,
			UniqueVisitors: uniqueCount,
		})

		for visitorID := range cache.uniqueVisitors[date] {
			allVisitors[visitorID] = true
		}
	}
	totalUniqueVisitors = len(allVisitors)

	// Build Peak Time response
	peakHour := 0
	maxVisitors := 0
	for hour, visitors := range cache.hourlyStats {
		if visitors > maxVisitors {
			maxVisitors = visitors
			peakHour = hour
		}
	}

	var peakTimeTrend []dto.PeakTimeTrend
	for i := 0; i < 24; i++ {
		peakTimeTrend = append(peakTimeTrend, dto.PeakTimeTrend{
			Time:          fmt.Sprintf("%02d:00", i),
			TotalVisitors: cache.hourlyStats[i],
		})
	}

	// Build Peak Day response
	peakDay := "Monday"
	maxDayVisitors := 0
	days := []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}

	for day, visitors := range cache.dayStats {
		if visitors > maxDayVisitors {
			maxDayVisitors = visitors
			peakDay = day
		}
	}

	var peakDayTrend []dto.PeakDayTrend
	for _, day := range days {
		peakDayTrend = append(peakDayTrend, dto.PeakDayTrend{
			Time:          day,
			TotalVisitors: cache.dayStats[day],
		})
	}

	// Build Session Duration response
	var averageDurationTrend []dto.AverageDurationTrend
	var totalDuration time.Duration
	var totalSessions int

	for _, date := range dates {
		durations := cache.durations[date]
		var avgDuration time.Duration

		if len(durations) > 0 {
			var sum time.Duration
			for _, d := range durations {
				sum += d
				totalDuration += d
			}
			avgDuration = sum / time.Duration(len(durations))
			totalSessions += len(durations)
		}

		avgDurationSeconds := int(avgDuration.Seconds())
		averageDurationTrend = append(averageDurationTrend, dto.AverageDurationTrend{
			Date:            date,
			AverageDuration: avgDurationSeconds,
		})
	}

	var overallAvgSeconds int
	if totalSessions > 0 {
		overallAvg := totalDuration / time.Duration(totalSessions)
		overallAvgSeconds = int(overallAvg.Seconds())
	}

	// Build Device response
	totalVisitorsForDevice := 0
	for _, count := range cache.deviceStats {
		totalVisitorsForDevice += count
	}

	var deviceTrend []dto.DeviceTrend
	devices := []string{"Desktop", "Mobile", "Tablet", "Unknown"}

	for _, device := range devices {
		count := cache.deviceStats[device]
		percentage := 0.0
		if totalVisitorsForDevice > 0 {
			percentage = math.Round((float64(count)/float64(totalVisitorsForDevice))*100*100) / 100
		}

		deviceTrend = append(deviceTrend, dto.DeviceTrend{
			Device:        device,
			TotalVisitors: count,
			Percentage:    percentage,
		})
	}

	return &AllAnalyticsResult{
		NewVsReturning: &dto.NewVsReturningVisitorsResponse{
			NewVsReturningTrend: newVsReturningTrend,
		},
		UniqueVisitors: &dto.TotalUniqueVisitorsResponse{
			SumTotalUniqueVisitors: totalUniqueVisitors,
			UniqueVisitorsTrend:    uniqueVisitorsTrend,
		},
		PeakTime: &dto.PeakTimeAnalysisResponse{
			PeakTime:      fmt.Sprintf("%02d:00", peakHour),
			PeakTimeTrend: peakTimeTrend,
		},
		PeakDay: &dto.PeakDayAnalysisResponse{
			PeakDay:      peakDay,
			PeakDayTrend: peakDayTrend,
		},
		SessionDuration: &dto.AverageSessionDurationResponse{
			SumAverageDuration:   overallAvgSeconds,
			AverageDurationTrend: averageDurationTrend,
		},
		DeviceAnalysis: &dto.VisitorsByDeviceResponse{
			DeviceTrend: deviceTrend,
		},
	}
}

// Empty response helpers
func (s *VisitorAnalyticsService) getEmptyAllAnalytics(startDate, endDate string) *AllAnalyticsResult {
	return &AllAnalyticsResult{
		NewVsReturning:  s.getEmptyNewVsReturningResponse(startDate, endDate),
		UniqueVisitors:  s.getEmptyUniqueVisitorsResponse(startDate, endDate),
		PeakTime:        s.getEmptyPeakTimeResponse(),
		PeakDay:         s.getEmptyPeakDayResponse(),
		SessionDuration: s.getEmptySessionDurationResponse(startDate, endDate),
		DeviceAnalysis:  s.getEmptyDeviceResponse(),
	}
}

func (s *VisitorAnalyticsService) getEmptyNewVsReturningResponse(startDate, endDate string) *dto.NewVsReturningVisitorsResponse {
	dates := generateDateRange(startDate, endDate)
	var trend []dto.NewVsReturningTrend

	for _, date := range dates {
		trend = append(trend, dto.NewVsReturningTrend{
			Date:              date,
			NewVisitors:       0,
			ReturningVisitors: 0,
			TotalVisitors:     0,
		})
	}

	return &dto.NewVsReturningVisitorsResponse{
		NewVsReturningTrend: trend,
	}
}

func (s *VisitorAnalyticsService) getEmptyUniqueVisitorsResponse(startDate, endDate string) *dto.TotalUniqueVisitorsResponse {
	dates := generateDateRange(startDate, endDate)
	var trend []dto.UniqueVisitorsTrend

	for _, date := range dates {
		trend = append(trend, dto.UniqueVisitorsTrend{
			Date:           date,
			UniqueVisitors: 0,
		})
	}

	return &dto.TotalUniqueVisitorsResponse{
		SumTotalUniqueVisitors: 0,
		UniqueVisitorsTrend:    trend,
	}
}

func (s *VisitorAnalyticsService) getEmptyPeakTimeResponse() *dto.PeakTimeAnalysisResponse {
	var trend []dto.PeakTimeTrend
	for i := 0; i < 24; i++ {
		trend = append(trend, dto.PeakTimeTrend{
			Time:          fmt.Sprintf("%02d:00", i),
			TotalVisitors: 0,
		})
	}

	return &dto.PeakTimeAnalysisResponse{
		PeakTime:      "00:00",
		PeakTimeTrend: trend,
	}
}

func (s *VisitorAnalyticsService) getEmptyPeakDayResponse() *dto.PeakDayAnalysisResponse {
	days := []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}
	var trend []dto.PeakDayTrend

	for _, day := range days {
		trend = append(trend, dto.PeakDayTrend{
			Time:          day,
			TotalVisitors: 0,
		})
	}

	return &dto.PeakDayAnalysisResponse{
		PeakDay:      "Monday",
		PeakDayTrend: trend,
	}
}

func (s *VisitorAnalyticsService) getEmptySessionDurationResponse(startDate, endDate string) *dto.AverageSessionDurationResponse {
	dates := generateDateRange(startDate, endDate)
	var trend []dto.AverageDurationTrend

	for _, date := range dates {
		trend = append(trend, dto.AverageDurationTrend{
			Date:            date,
			AverageDuration: 0,
		})
	}

	return &dto.AverageSessionDurationResponse{
		SumAverageDuration:   0,
		AverageDurationTrend: trend,
	}
}

func (s *VisitorAnalyticsService) getEmptyDeviceResponse() *dto.VisitorsByDeviceResponse {
	devices := []string{"Desktop", "Mobile", "Tablet", "Unknown"}
	var trend []dto.DeviceTrend

	for _, device := range devices {
		trend = append(trend, dto.DeviceTrend{
			Device:        device,
			TotalVisitors: 0,
			Percentage:    0.0,
		})
	}

	return &dto.VisitorsByDeviceResponse{
		DeviceTrend: trend,
	}
}
