package service

import (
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
	"time"
)

type VisitorAnalyticsService struct {
	tempoBaseURL string
	username     string
	password     string
}

func NewVisitorAnalyticsService(tempoBaseURL, username, password string) *VisitorAnalyticsService {
	return &VisitorAnalyticsService{
		tempoBaseURL: tempoBaseURL,
		username:     username,
		password:     password,
	}
}

// Updated structures to match the actual API response with spanSets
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

// Trace details structures - updated to handle the "batches" format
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
	Kind              interface{} `json:"kind"` // Can be int or string
	StartTimeUnixNano string      `json:"startTimeUnixNano"`
	EndTimeUnixNano   string      `json:"endTimeUnixNano"`
	Attributes        []Attribute `json:"attributes"`
	// Additional fields that might be present
	Status *SpanStatus `json:"status,omitempty"`
	Events []SpanEvent `json:"events,omitempty"`
	Links  []SpanLink  `json:"links,omitempty"`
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
	IntValue    interface{} `json:"intValue,omitempty"` // Can be int64 or string
	DoubleValue float64     `json:"doubleValue,omitempty"`
}

// Main service methods
func (s *VisitorAnalyticsService) GetNewVsReturningVisitors(startDate, endDate string) (*dto.NewVsReturningVisitorsResponse, error) {
	traces, err := s.queryTempoTraces(startDate, endDate)
	if err != nil {
		log.Printf("Warning: Failed to query Tempo traces: %v", err)
		return s.getEmptyNewVsReturningResponse(startDate, endDate), nil
	}

	// log.Printf("DEBUG: Processing %d traces for new vs returning", len(traces))

	// Process traces to get daily new vs returning visitors
	dailyStats := make(map[string]*dto.NewVsReturningTrend)

	// Initialize all dates in the range
	dates := s.generateDateRange(startDate, endDate)
	for _, date := range dates {
		dailyStats[date] = &dto.NewVsReturningTrend{
			Date:              date,
			NewVisitors:       0,
			ReturningVisitors: 0,
			TotalVisitors:     0,
		}
	}

	// Process each trace
	for _, trace := range traces {
		date := s.extractDateFromTrace(trace)
		if date == "" {
			continue
		}

		isNew := s.getAttributeBoolValue(trace.Attributes, "visitor.is_new")
		// log.Printf("DEBUG: Trace on %s, isNew: %v", date, isNew)

		if stats, exists := dailyStats[date]; exists {
			if isNew {
				stats.NewVisitors++
			} else {
				stats.ReturningVisitors++
			}
			stats.TotalVisitors++
		}
	}

	// Convert to slice
	var trend []dto.NewVsReturningTrend
	for _, date := range dates {
		trend = append(trend, *dailyStats[date])
	}

	return &dto.NewVsReturningVisitorsResponse{
		NewVsReturningTrend: trend,
	}, nil
}

func (s *VisitorAnalyticsService) GetTotalUniqueVisitors(startDate, endDate string) (*dto.TotalUniqueVisitorsResponse, error) {
	traces, err := s.queryTempoTraces(startDate, endDate)
	if err != nil {
		log.Printf("Warning: Failed to query Tempo traces: %v", err)
		return s.getEmptyUniqueVisitorsResponse(startDate, endDate), nil
	}

	// Track unique visitors per day
	dailyUniqueVisitors := make(map[string]map[string]bool)
	dates := s.generateDateRange(startDate, endDate)

	// Initialize maps for each date
	for _, date := range dates {
		dailyUniqueVisitors[date] = make(map[string]bool)
	}

	// Process traces
	for _, trace := range traces {
		date := s.extractDateFromTrace(trace)
		visitorID := s.getAttributeStringValue(trace.Attributes, "visitor.id")

		if date != "" && visitorID != "" {
			if _, exists := dailyUniqueVisitors[date]; exists {
				dailyUniqueVisitors[date][visitorID] = true
			}
		}
	}

	// Calculate totals and create trend
	var trend []dto.UniqueVisitorsTrend
	totalUniqueVisitors := 0
	allVisitors := make(map[string]bool)

	for _, date := range dates {
		uniqueCount := len(dailyUniqueVisitors[date])
		trend = append(trend, dto.UniqueVisitorsTrend{
			Date:           date,
			UniqueVisitors: uniqueCount,
		})

		// Add to overall unique visitors
		for visitorID := range dailyUniqueVisitors[date] {
			allVisitors[visitorID] = true
		}
	}

	totalUniqueVisitors = len(allVisitors)

	return &dto.TotalUniqueVisitorsResponse{
		SumTotalUniqueVisitors: totalUniqueVisitors,
		UniqueVisitorsTrend:    trend,
	}, nil
}

func (s *VisitorAnalyticsService) GetPeakTimeAnalysis(startDate, endDate string) (*dto.PeakTimeAnalysisResponse, error) {
	traces, err := s.queryTempoTraces(startDate, endDate)
	if err != nil {
		log.Printf("Warning: Failed to query Tempo traces: %v", err)
		return s.getEmptyPeakTimeResponse(), nil
	}

	// Track visitors by hour (0-23)
	hourlyStats := make(map[int]int)

	// Initialize all hours
	for i := 0; i < 24; i++ {
		hourlyStats[i] = 0
	}

	// Process traces
	for _, trace := range traces {
		hour := s.extractHourFromTrace(trace)
		if hour >= 0 && hour <= 23 {
			hourlyStats[hour]++
		}
	}

	// Find peak hour
	peakHour := 0
	maxVisitors := 0
	for hour, visitors := range hourlyStats {
		if visitors > maxVisitors {
			maxVisitors = visitors
			peakHour = hour
		}
	}

	// Create trend data
	var trend []dto.PeakTimeTrend
	for i := 0; i < 24; i++ {
		trend = append(trend, dto.PeakTimeTrend{
			Time:          fmt.Sprintf("%02d:00", i),
			TotalVisitors: hourlyStats[i],
		})
	}

	return &dto.PeakTimeAnalysisResponse{
		PeakTime:      fmt.Sprintf("%02d:00", peakHour),
		PeakTimeTrend: trend,
	}, nil
}

func (s *VisitorAnalyticsService) GetPeakDayAnalysis(startDate, endDate string) (*dto.PeakDayAnalysisResponse, error) {
	traces, err := s.queryTempoTraces(startDate, endDate)
	if err != nil {
		log.Printf("Warning: Failed to query Tempo traces: %v", err)
		return s.getEmptyPeakDayResponse(), nil
	}

	// Track visitors by day of week
	dayStats := make(map[string]int)
	days := []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}

	// Initialize all days
	for _, day := range days {
		dayStats[day] = 0
	}

	// Process traces
	for _, trace := range traces {
		dayOfWeek := s.extractDayOfWeekFromTrace(trace)
		if dayOfWeek != "" {
			dayStats[dayOfWeek]++
		}
	}

	// Find peak day
	peakDay := "Monday"
	maxVisitors := 0
	for day, visitors := range dayStats {
		if visitors > maxVisitors {
			maxVisitors = visitors
			peakDay = day
		}
	}

	// Create trend data
	var trend []dto.PeakDayTrend
	for _, day := range days {
		trend = append(trend, dto.PeakDayTrend{
			Time:          day,
			TotalVisitors: dayStats[day],
		})
	}

	return &dto.PeakDayAnalysisResponse{
		PeakDay:      peakDay,
		PeakDayTrend: trend,
	}, nil
}

func (s *VisitorAnalyticsService) GetAverageSessionDuration(startDate, endDate string) (*dto.AverageSessionDurationResponse, error) {
	traces, err := s.queryTempoTraces(startDate, endDate)
	if err != nil {
		log.Printf("Warning: Failed to query Tempo traces: %v", err)
		return s.getEmptySessionDurationResponse(startDate, endDate), nil
	}

	// Track session durations per day
	dailyDurations := make(map[string][]time.Duration)
	dates := s.generateDateRange(startDate, endDate)

	// Initialize maps
	for _, date := range dates {
		dailyDurations[date] = []time.Duration{}
	}

	// Process traces
	for _, trace := range traces {
		date := s.extractDateFromTrace(trace)
		duration := s.calculateSessionDuration(trace)

		if date != "" && duration > 0 {
			if _, exists := dailyDurations[date]; exists {
				dailyDurations[date] = append(dailyDurations[date], duration)
			}
		}
	}

	// Calculate averages
	var trend []dto.AverageDurationTrend
	var totalDuration time.Duration
	var totalSessions int

	for _, date := range dates {
		durations := dailyDurations[date]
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

		// Convert to seconds (integer)
		avgDurationSeconds := int(avgDuration.Seconds())

		trend = append(trend, dto.AverageDurationTrend{
			Date:            date,
			AverageDuration: avgDurationSeconds, // Now returns integer seconds
		})
	}

	// Calculate overall average in seconds
	var overallAvgSeconds int
	if totalSessions > 0 {
		overallAvg := totalDuration / time.Duration(totalSessions)
		overallAvgSeconds = int(overallAvg.Seconds())
	}

	return &dto.AverageSessionDurationResponse{
		SumAverageDuration:   overallAvgSeconds, // Now returns integer seconds
		AverageDurationTrend: trend,
	}, nil
}

func (s *VisitorAnalyticsService) GetVisitorsByDevice(startDate, endDate string) (*dto.VisitorsByDeviceResponse, error) {
	traces, err := s.queryTempoTraces(startDate, endDate)
	if err != nil {
		log.Printf("Warning: Failed to query Tempo traces: %v", err)
		return s.getEmptyDeviceResponse(), nil
	}

	// Track device types
	deviceStats := make(map[string]int)
	totalVisitors := len(traces)

	// Process traces
	for _, trace := range traces {
		deviceType := s.determineDeviceType(trace)
		deviceStats[deviceType]++
	}

	// Create trend data with percentages
	var trend []dto.DeviceTrend
	devices := []string{"Desktop", "Mobile", "Tablet", "Unknown"}

	for _, device := range devices {
		count := deviceStats[device]
		percentage := 0.0
		if totalVisitors > 0 {
			percentage = math.Round((float64(count)/float64(totalVisitors))*100*100) / 100
		}

		trend = append(trend, dto.DeviceTrend{
			Device:        device,
			TotalVisitors: count,
			Percentage:    percentage,
		})
	}

	return &dto.VisitorsByDeviceResponse{
		DeviceTrend: trend,
	}, nil
}

// Helper methods
func (s *VisitorAnalyticsService) queryTempoTraces(startDate, endDate string) ([]Span, error) {
	// Convert dates to Unix timestamps
	startTime, err := time.Parse(utils.DateOnlyFormat, startDate)
	if err != nil {
		return nil, fmt.Errorf("invalid start date: %w", err)
	}

	endTime, err := time.Parse(utils.DateOnlyFormat, endDate)
	if err != nil {
		return nil, fmt.Errorf("invalid end date: %w", err)
	}

	// Add one day to end time to include the entire end date
	endTime = endTime.Add(24 * time.Hour)

	// Use the search endpoint that we know works
	traces, err := s.queryTempoSearchEndpoint(startTime, endTime)
	if err != nil {
		return nil, err
	}

	// log.Printf("DEBUG: Found %d traces from Tempo for period %s to %s", len(traces), startDate, endDate)

	return traces, nil
}

func (s *VisitorAnalyticsService) queryTempoSearchEndpoint(startTime, endTime time.Time) ([]Span, error) {
	// Build query parameters - use the format that worked in curl (no TraceQL)
	params := url.Values{}
	params.Add("start", strconv.FormatInt(startTime.Unix(), 10))
	params.Add("end", strconv.FormatInt(endTime.Unix(), 10))
	params.Add("limit", "10000")

	searchURL := fmt.Sprintf("%s/api/search?%s", s.tempoBaseURL, params.Encode())
	// log.Printf("DEBUG: Querying URL: %s", searchURL)

	// Create HTTP request with basic auth
	req, err := http.NewRequest("GET", searchURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if s.username != "" && s.password != "" {
		req.SetBasicAuth(s.username, s.password)
		// log.Printf("DEBUG: Using basic auth with username: %s", s.username)
	}

	// Add headers
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	// Execute request
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to query Tempo: %w", err)
	}
	defer resp.Body.Close()

	// Read response body for debugging
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// log.Printf("DEBUG: Response status: %d", resp.StatusCode)
	// log.Printf("DEBUG: Response body (first 1000 chars): %s", string(body)[:min(1000, len(body))])

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tempo API returned status %d: %s", resp.StatusCode, string(body))
	}

	// Parse the search response format that we know works
	var searchResponse TempoSearchResponse
	if err := json.Unmarshal(body, &searchResponse); err != nil {
		return nil, fmt.Errorf("failed to parse Tempo search response: %w", err)
	}

	// log.Printf("DEBUG: Successfully parsed search response with %d traces", len(searchResponse.Traces))

	// Extract spans from the search response - need to fetch full trace details
	var allSpans []Span
	for _, traceResult := range searchResponse.Traces {
		// The search response includes limited span data, we need full trace details
		spans, err := s.fetchTraceDetails(traceResult.TraceID)
		if err != nil {
			// log.Printf("DEBUG: Failed to fetch details for trace %s: %v", traceResult.TraceID, err)
			continue
		}
		allSpans = append(allSpans, spans...)

		// if len(spans) > 0 {
		// 	log.Printf("DEBUG: Extracted %d spans from trace %s", len(spans), traceResult.TraceID)
		// }
	}

	// log.Printf("DEBUG: Total spans extracted: %d", len(allSpans))
	return allSpans, nil
}

func (s *VisitorAnalyticsService) fetchTraceDetails(traceID string) ([]Span, error) {
	// Fetch full trace details using the trace ID
	traceURL := fmt.Sprintf("%s/api/traces/%s", s.tempoBaseURL, traceID)
	// log.Printf("DEBUG: Fetching trace details from: %s", traceURL)

	req, err := http.NewRequest("GET", traceURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create trace request: %w", err)
	}

	if s.username != "" && s.password != "" {
		req.SetBasicAuth(s.username, s.password)
	}

	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch trace: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read trace response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("trace API returned status %d: %s", resp.StatusCode, string(body))
	}

	// log.Printf("DEBUG: Trace details response length: %d bytes", len(body))

	// Try to parse as the new "batches" format first
	var batchResponse TempoBatchResponse
	batchErr := json.Unmarshal(body, &batchResponse)
	if batchErr == nil && len(batchResponse.Batches) > 0 {
		// log.Printf("DEBUG: Successfully parsed trace %s as batches format", traceID)
		spans := s.extractSpansFromBatchResponse(batchResponse.Batches)
		// log.Printf("DEBUG: Extracted %d spans with full attributes", len(spans))
		// if len(spans) > 0 {
		// 	log.Printf("DEBUG: First span sample attributes: visitor.id=%s, visitor.is_new=%v",
		// 		s.getAttributeStringValue(spans[0].Attributes, "visitor.id"),
		// 		s.getAttributeBoolValue(spans[0].Attributes, "visitor.is_new"))
		// }
		return spans, nil
	}

	// Try to parse as direct array format (fallback)
	var directResponse TempoDirectResponse
	directErr := json.Unmarshal(body, &directResponse)
	if directErr == nil && len(directResponse) > 0 {
		// log.Printf("DEBUG: Successfully parsed trace %s as direct array format", traceID)
		spans := s.extractSpansFromBatchResponse(directResponse)
		// log.Printf("DEBUG: Extracted %d spans with full attributes", len(spans))
		// if len(spans) > 0 {
		// 	log.Printf("DEBUG: First span sample attributes: visitor.id=%s, visitor.is_new=%v",
		// 		s.getAttributeStringValue(spans[0].Attributes, "visitor.id"),
		// 		s.getAttributeBoolValue(spans[0].Attributes, "visitor.is_new"))
		// }
		return spans, nil
	}

	// Uncomment these logs for debugging trace parsing issues
	// log.Printf("DEBUG: Failed to parse trace %s. Batch error: %v", traceID, batchErr)
	// log.Printf("DEBUG: Failed to parse trace %s. Direct error: %v", traceID, directErr)

	// For debugging, let's save the full response to see what we're dealing with
	// if len(body) > 2000 {
	// 	log.Printf("DEBUG: Full response for trace %s (length=%d): %s", traceID, len(body), string(body))
	// } else {
	// 	log.Printf("DEBUG: Full response for trace %s: %s", traceID, string(body))
	// }

	// Try to parse as generic JSON to see the structure
	// var genericJSON map[string]interface{}
	// if err := json.Unmarshal(body, &genericJSON); err == nil {
	// 	log.Printf("DEBUG: Successfully parsed as generic JSON. Keys: %v", getKeys(genericJSON))
	// 	if batches, ok := genericJSON["batches"].([]interface{}); ok && len(batches) > 0 {
	// 		if batch, ok := batches[0].(map[string]interface{}); ok {
	// 			log.Printf("DEBUG: First batch keys: %v", getKeys(batch))
	// 			if scopeSpans, ok := batch["scopeSpans"].([]interface{}); ok && len(scopeSpans) > 0 {
	// 				if scopeSpan, ok := scopeSpans[0].(map[string]interface{}); ok {
	// 					log.Printf("DEBUG: First scopeSpan keys: %v", getKeys(scopeSpan))
	// 					if spans, ok := scopeSpan["spans"].([]interface{}); ok && len(spans) > 0 {
	// 						if span, ok := spans[0].(map[string]interface{}); ok {
	// 							log.Printf("DEBUG: First span keys: %v", getKeys(span))
	// 							if attributes, ok := span["attributes"].([]interface{}); ok && len(attributes) > 0 {
	// 								log.Printf("DEBUG: First span has %d attributes", len(attributes))
	// 								// Check a few attributes
	// 								for i, attr := range attributes {
	// 									if i >= 3 { // Only show first 3 attributes
	// 										break
	// 									}
	// 									if attrMap, ok := attr.(map[string]interface{}); ok {
	// 										log.Printf("DEBUG: Attribute %d: %v", i, attrMap)
	// 									}
	// 								}
	// 							}
	// 						}
	// 					}
	// 				}
	// 			}
	// 		}
	// 	}
	// }

	return nil, fmt.Errorf("failed to parse trace response for %s: batch_err=%v, direct_err=%v", traceID, batchErr, directErr)
}

// Helper function to get keys from a map (for debugging)
func getKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (s *VisitorAnalyticsService) extractSpansFromBatchResponse(response []ResourceSpan) []Span {
	var spans []Span
	for _, resourceSpan := range response {
		for _, scopeSpan := range resourceSpan.ScopeSpans {
			for _, span := range scopeSpan.Spans {
				// Handle base64 encoded IDs by decoding them
				decodedSpan := s.decodeSpanIDs(span)
				spans = append(spans, decodedSpan)
			}
		}
	}
	return spans
}

// Decode base64 encoded span IDs
func (s *VisitorAnalyticsService) decodeSpanIDs(span Span) Span {
	// Decode base64 encoded traceId if needed
	if span.TraceID != "" {
		if decoded, err := base64.StdEncoding.DecodeString(span.TraceID); err == nil {
			span.TraceID = fmt.Sprintf("%x", decoded)
		}
	}

	// Decode base64 encoded spanId if needed
	if span.SpanID != "" {
		if decoded, err := base64.StdEncoding.DecodeString(span.SpanID); err == nil {
			span.SpanID = fmt.Sprintf("%x", decoded)
		}
	}

	return span
}

// Empty response helpers
func (s *VisitorAnalyticsService) getEmptyNewVsReturningResponse(startDate, endDate string) *dto.NewVsReturningVisitorsResponse {
	dates := s.generateDateRange(startDate, endDate)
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
	dates := s.generateDateRange(startDate, endDate)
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
	dates := s.generateDateRange(startDate, endDate)
	var trend []dto.AverageDurationTrend

	for _, date := range dates {
		trend = append(trend, dto.AverageDurationTrend{
			Date:            date,
			AverageDuration: 0, // Changed from "0s" to 0 (integer)
		})
	}

	return &dto.AverageSessionDurationResponse{
		SumAverageDuration:   0, // Changed from "0s" to 0 (integer)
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
	// Parse nanosecond timestamp
	nanoTime, err := strconv.ParseInt(span.StartTimeUnixNano, 10, 64)
	if err != nil {
		return ""
	}

	// Convert to Asia/Kuala_Lumpur timezone
	location, err := time.LoadLocation("Asia/Kuala_Lumpur")
	if err != nil {
		location = time.UTC // fallback to UTC
	}

	timestamp := time.Unix(0, nanoTime).In(location)
	return timestamp.Format(utils.DateOnlyFormat)
}

func (s *VisitorAnalyticsService) extractHourFromTrace(span Span) int {
	nanoTime, err := strconv.ParseInt(span.StartTimeUnixNano, 10, 64)
	if err != nil {
		return -1
	}

	// Convert to Asia/Kuala_Lumpur timezone
	location, err := time.LoadLocation("Asia/Kuala_Lumpur")
	if err != nil {
		location = time.UTC // fallback to UTC
	}

	timestamp := time.Unix(0, nanoTime).In(location)
	return timestamp.Hour()
}

func (s *VisitorAnalyticsService) extractDayOfWeekFromTrace(span Span) string {
	nanoTime, err := strconv.ParseInt(span.StartTimeUnixNano, 10, 64)
	if err != nil {
		return ""
	}

	// Convert to Asia/Kuala_Lumpur timezone
	location, err := time.LoadLocation("Asia/Kuala_Lumpur")
	if err != nil {
		location = time.UTC // fallback to UTC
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

	// If device_type is explicitly set and not "unknown"
	if deviceType != "" && deviceType != "unknown" {
		return strings.Title(strings.ToLower(deviceType))
	}

	// Fallback to user agent analysis
	userAgentLower := strings.ToLower(userAgent)
	osNameLower := strings.ToLower(osName)

	// Check for mobile indicators
	if strings.Contains(userAgentLower, "mobile") ||
		strings.Contains(userAgentLower, "android") ||
		strings.Contains(osNameLower, "android") ||
		strings.Contains(osNameLower, "ios") {
		return "Mobile"
	}

	// Check for tablet indicators
	if strings.Contains(userAgentLower, "tablet") ||
		strings.Contains(userAgentLower, "ipad") {
		return "Tablet"
	}

	// Check for desktop indicators
	if strings.Contains(osNameLower, "windows") ||
		strings.Contains(osNameLower, "macos") ||
		strings.Contains(osNameLower, "linux") ||
		strings.Contains(userAgentLower, "windows") ||
		strings.Contains(userAgentLower, "macintosh") {
		return "Desktop"
	}

	return "Unknown"
}

func (s *VisitorAnalyticsService) generateDateRange(startDate, endDate string) []string {
	start, _ := time.Parse(utils.DateOnlyFormat, startDate)
	end, _ := time.Parse(utils.DateOnlyFormat, endDate)

	var dates []string
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		dates = append(dates, d.Format(utils.DateOnlyFormat))
	}

	return dates
}
