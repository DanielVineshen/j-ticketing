// File: j-ticketing/internal/core/services/clickhouse_service.go
package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"strconv"
	"time"

	dto "j-ticketing/internal/core/dto/visitor_analytics"
	"j-ticketing/pkg/config"
)

type ClickHouseService struct {
	url      string
	username string
	password string
	client   *http.Client
}

func NewClickHouseService(cfg *config.Config) *ClickHouseService {
	return &ClickHouseService{
		url:      cfg.ClickHouse.URL,
		username: cfg.ClickHouse.Username,
		password: cfg.ClickHouse.Password,
		client:   &http.Client{},
	}
}

// ---- Insert ----------------------------------------------------------------

type analyticsEvent struct {
	Timestamp  string `json:"timestamp"`
	Event      string `json:"event"`
	UserID     string `json:"user_id"`
	SessionID  string `json:"session_id"`
	DeviceType string `json:"device_type"`
	Properties string `json:"properties,omitempty"`
}

func (s *ClickHouseService) InsertEvent(timestamp, event, userID, sessionID, deviceType string, properties map[string]interface{}) error {
	row := analyticsEvent{
		Timestamp:  timestamp,
		Event:      event,
		UserID:     userID,
		SessionID:  sessionID,
		DeviceType: deviceType,
	}

	if len(properties) > 0 {
		propBytes, err := json.Marshal(properties)
		if err != nil {
			return fmt.Errorf("failed to marshal properties: %w", err)
		}
		row.Properties = string(propBytes)
	}

	rowBytes, err := json.Marshal(row)
	if err != nil {
		return fmt.Errorf("failed to marshal event row: %w", err)
	}

	query := "INSERT INTO analytics.events FORMAT JSONEachRow\n" + string(rowBytes)

	if err := s.execute(query); err != nil {
		return err
	}

	log.Printf("[ClickHouse] Inserted event: timestamp=%s event=%s user_id=%s session_id=%s device_type=%s properties=%s",
		timestamp, event, userID, sessionID, deviceType, row.Properties)

	return nil
}

// ---- Query: Unique Visitors ------------------------------------------------

// clickhouseResponse matches the FORMAT JSON envelope returned by ClickHouse.
type clickhouseResponse struct {
	Data []map[string]string `json:"data"`
}

// QueryUniqueVisitors runs the uniq(user_id) per-day query and returns
// a TotalUniqueVisitorsResponse with the same shape as the existing Tempo path.
func (s *ClickHouseService) QueryUniqueVisitors(startDate, endDate string) (*dto.TotalUniqueVisitorsResponse, error) {
	// startDate / endDate are "YYYY-MM-DD"; convert to ClickHouse datetime strings.
	startDateTime := startDate + " 00:00:00"
	endDateTime := endDate + " 23:59:59"

	query := fmt.Sprintf(`
SELECT
    toDate(timestamp) AS day,
    uniq(user_id) AS users
FROM analytics.events
WHERE timestamp >= toDateTime('%s')
  AND timestamp <= toDateTime('%s')
GROUP BY day
ORDER BY day
FORMAT JSON
`, startDateTime, endDateTime)

	body, err := s.query(query)
	if err != nil {
		return nil, err
	}

	var chResp clickhouseResponse
	if err := json.Unmarshal(body, &chResp); err != nil {
		return nil, fmt.Errorf("failed to parse clickhouse response: %w", err)
	}

	// Build per-day trend and accumulate total.
	var trend []dto.UniqueVisitorsTrend
	sumTotal := 0

	for _, row := range chResp.Data {
		count, _ := strconv.Atoi(row["users"])
		trend = append(trend, dto.UniqueVisitorsTrend{
			Date:           row["day"],
			UniqueVisitors: count,
		})
		sumTotal += count
	}

	return &dto.TotalUniqueVisitorsResponse{
		SumTotalUniqueVisitors: sumTotal,
		UniqueVisitorsTrend:    trend,
	}, nil
}

// ---- Query: Peak Day Analysis ----------------------------------------------

// QueryPeakDayAnalysis returns average sessions per day-of-week over the date
// range. All 7 days are always present (ClickHouse handles zero-fill via LEFT JOIN).
// PeakDay is the day with the highest totalVisitors.
func (s *ClickHouseService) QueryPeakDayAnalysis(startDate, endDate string) (*dto.PeakDayAnalysisResponse, error) {
	startDT := startDate + " 00:00:00"
	endDT := endDate + " 23:59:59"

	query := fmt.Sprintf(`
WITH
days AS (
    SELECT arrayJoin([
        'Monday',
        'Tuesday',
        'Wednesday',
        'Thursday',
        'Friday',
        'Saturday',
        'Sunday'
    ]) AS day_name
),
daily_data AS (
    SELECT
        toDayOfWeek(day_bucket) AS weekday_num,
        ['Monday','Tuesday','Wednesday','Thursday','Friday','Saturday','Sunday'][toDayOfWeek(day_bucket)] AS day_name,
        round(avg(daily_sessions), 2) AS totalVisitors
    FROM (
        SELECT
            toDate(timestamp) AS day_bucket,
            uniq(session_id) AS daily_sessions
        FROM analytics.events
        WHERE timestamp >= toDateTime('%s')
          AND timestamp <= toDateTime('%s')
        GROUP BY day_bucket
    )
    GROUP BY weekday_num, day_name
)
SELECT
    days.day_name AS time,
    ifNull(daily_data.totalVisitors, 0) AS totalVisitors
FROM days
LEFT JOIN daily_data
ON days.day_name = daily_data.day_name
ORDER BY indexOf([
    'Monday',
    'Tuesday',
    'Wednesday',
    'Thursday',
    'Friday',
    'Saturday',
    'Sunday'
], days.day_name)
FORMAT JSON
`, startDT, endDT)

	body, err := s.query(query)
	if err != nil {
		return nil, err
	}

	var chResp struct {
		Data []struct {
			Time          string  `json:"time"`
			TotalVisitors float64 `json:"totalVisitors"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &chResp); err != nil {
		return nil, fmt.Errorf("failed to parse clickhouse response: %w", err)
	}

	peakDay := "Monday"
	peakCount := -1
	var trend []dto.PeakDayTrend

	for _, row := range chResp.Data {
		count := int(math.Round(row.TotalVisitors))
		trend = append(trend, dto.PeakDayTrend{
			Time:          row.Time,
			TotalVisitors: count,
		})
		if count > peakCount {
			peakCount = count
			peakDay = row.Time
		}
	}

	return &dto.PeakDayAnalysisResponse{
		PeakDay:      peakDay,
		PeakDayTrend: trend,
	}, nil
}

// ---- Query: Peak Time Analysis ---------------------------------------------

// QueryPeakTimeAnalysis returns average sessions per hour-of-day over the date
// range. All 24 hours are always present (zero-filled). PeakTime is the hour
// with the highest totalVisitors.
func (s *ClickHouseService) QueryPeakTimeAnalysis(startDate, endDate string) (*dto.PeakTimeAnalysisResponse, error) {
	startDT := startDate + " 00:00:00"
	endDT := endDate + " 23:59:59"

	query := fmt.Sprintf(`
SELECT
    formatDateTime(hour_bucket, '%%H:00') AS time,
    round(avg(hourly_sessions), 2) AS totalVisitors
FROM (
    SELECT
        toStartOfHour(timestamp) AS hour_bucket,
        uniq(session_id) AS hourly_sessions
    FROM analytics.events
    WHERE timestamp >= toDateTime('%s')
      AND timestamp <= toDateTime('%s')
    GROUP BY hour_bucket
)
GROUP BY toHour(hour_bucket), time
ORDER BY toHour(hour_bucket)
FORMAT JSON
`, startDT, endDT)

	body, err := s.query(query)
	if err != nil {
		return nil, err
	}

	var chResp struct {
		Data []struct {
			Time          string  `json:"time"`
			TotalVisitors float64 `json:"totalVisitors"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &chResp); err != nil {
		return nil, fmt.Errorf("failed to parse clickhouse response: %w", err)
	}

	// Index by hour string.
	byHour := make(map[string]int, len(chResp.Data))
	for _, row := range chResp.Data {
		byHour[row.Time] = int(math.Round(row.TotalVisitors))
	}

	// Build full 24-hour trend and find peak.
	peakTime := "00:00"
	peakCount := 0
	var trend []dto.PeakTimeTrend

	for i := 0; i < 24; i++ {
		timeStr := fmt.Sprintf("%02d:00", i)
		count := byHour[timeStr]
		trend = append(trend, dto.PeakTimeTrend{
			Time:          timeStr,
			TotalVisitors: count,
		})
		if count > peakCount {
			peakCount = count
			peakTime = timeStr
		}
	}

	return &dto.PeakTimeAnalysisResponse{
		PeakTime:      peakTime,
		PeakTimeTrend: trend,
	}, nil
}

// ---- Query: Average Session Duration ---------------------------------------

// QueryAverageSessionDuration returns per-day average session duration in seconds,
// zero-filled for dates with no data. SumAverageDuration is the average across all days.
func (s *ClickHouseService) QueryAverageSessionDuration(startDate, endDate string) (*dto.AverageSessionDurationResponse, error) {
	startDT := startDate + " 00:00:00"
	endDT := endDate + " 23:59:59"

	query := fmt.Sprintf(`
SELECT
    day,
    avg(session_seconds) AS avg_session_seconds
FROM (
    SELECT
        toDate(timestamp) AS day,
        session_id,
        dateDiff(
            'second',
            min(timestamp),
            max(timestamp)
        ) AS session_seconds
    FROM analytics.events
    WHERE timestamp >= toDateTime('%s')
      AND timestamp <= toDateTime('%s')
    GROUP BY
        day,
        session_id
)
GROUP BY day
ORDER BY day
FORMAT JSON
`, startDT, endDT)

	body, err := s.query(query)
	if err != nil {
		return nil, err
	}

	// avg_session_seconds is Float64, so use a flexible raw message for parsing.
	var chResp struct {
		Data []struct {
			Day               string  `json:"day"`
			AvgSessionSeconds float64 `json:"avg_session_seconds"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &chResp); err != nil {
		return nil, fmt.Errorf("failed to parse clickhouse response: %w", err)
	}

	// Index by date for zero-fill pass.
	avgByDate := make(map[string]int, len(chResp.Data))
	for _, row := range chResp.Data {
		avgByDate[row.Day] = int(math.Round(row.AvgSessionSeconds))
	}

	// Build trend covering every date in the range.
	start, _ := time.Parse("2006-01-02", startDate)
	end, _ := time.Parse("2006-01-02", endDate)

	var trend []dto.AverageDurationTrend
	var totalSeconds, activeDays int

	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		dateStr := d.Format("2006-01-02")
		avg := avgByDate[dateStr]
		trend = append(trend, dto.AverageDurationTrend{
			Date:            dateStr,
			AverageDuration: avg,
		})
		if avg > 0 {
			totalSeconds += avg
			activeDays++
		}
	}

	sumAvg := 0
	if activeDays > 0 {
		sumAvg = int(math.Round(float64(totalSeconds) / float64(activeDays)))
	}

	return &dto.AverageSessionDurationResponse{
		SumAverageDuration:   sumAvg,
		AverageDurationTrend: trend,
	}, nil
}

// ---- Query: New vs Returning Visitors --------------------------------------

// QueryNewVsReturningVisitors runs two ClickHouse queries in parallel:
//  1. New users per day (first ever seen within the range)
//  2. Returning users per day (seen before the current day)
//
// Results are merged into a NewVsReturningVisitorsResponse, with every date
// in [startDate, endDate] present (zero-filled for missing days).
func (s *ClickHouseService) QueryNewVsReturningVisitors(startDate, endDate string) (*dto.NewVsReturningVisitorsResponse, error) {
	startDT := startDate + " 00:00:00"
	endDT := endDate + " 23:59:59"

	newQuery := fmt.Sprintf(`
SELECT
    toDate(first_seen) AS day,
    count() AS new_users
FROM (
    SELECT
        user_id,
        min(timestamp) AS first_seen
    FROM analytics.events
    GROUP BY user_id
)
WHERE first_seen >= toDateTime('%s')
  AND first_seen <= toDateTime('%s')
GROUP BY day
ORDER BY day
FORMAT JSON
`, startDT, endDT)

	returningQuery := fmt.Sprintf(`
SELECT
    toDate(e.timestamp) AS day,
    uniq(e.user_id) AS returning_users
FROM analytics.events e
INNER JOIN (
    SELECT
        user_id,
        min(timestamp) AS first_seen
    FROM analytics.events
    GROUP BY user_id
) f
ON e.user_id = f.user_id
WHERE e.timestamp >= toDateTime('%s')
  AND e.timestamp <= toDateTime('%s')
  AND f.first_seen < toDate(e.timestamp)
GROUP BY day
ORDER BY day
FORMAT JSON
`, startDT, endDT)

	// Run both queries concurrently.
	type queryResult struct {
		body []byte
		err  error
	}

	newCh := make(chan queryResult, 1)
	retCh := make(chan queryResult, 1)

	go func() {
		b, err := s.query(newQuery)
		newCh <- queryResult{b, err}
	}()
	go func() {
		b, err := s.query(returningQuery)
		retCh <- queryResult{b, err}
	}()

	newResult := <-newCh
	retResult := <-retCh

	if newResult.err != nil {
		return nil, fmt.Errorf("new users query failed: %w", newResult.err)
	}
	if retResult.err != nil {
		return nil, fmt.Errorf("returning users query failed: %w", retResult.err)
	}

	// Parse new users.
	var newResp clickhouseResponse
	if err := json.Unmarshal(newResult.body, &newResp); err != nil {
		return nil, fmt.Errorf("failed to parse new users response: %w", err)
	}

	// Parse returning users.
	var retResp clickhouseResponse
	if err := json.Unmarshal(retResult.body, &retResp); err != nil {
		return nil, fmt.Errorf("failed to parse returning users response: %w", err)
	}

	// Index by date.
	newByDate := make(map[string]int, len(newResp.Data))
	for _, row := range newResp.Data {
		count, _ := strconv.Atoi(row["new_users"])
		newByDate[row["day"]] += count
	}

	retByDate := make(map[string]int, len(retResp.Data))
	for _, row := range retResp.Data {
		count, _ := strconv.Atoi(row["returning_users"])
		retByDate[row["day"]] += count
	}

	// Build trend covering every date in the range.
	start, _ := time.Parse("2006-01-02", startDate)
	end, _ := time.Parse("2006-01-02", endDate)

	var trend []dto.NewVsReturningTrend
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		dateStr := d.Format("2006-01-02")
		newCount := newByDate[dateStr]
		retCount := retByDate[dateStr]
		trend = append(trend, dto.NewVsReturningTrend{
			Date:              dateStr,
			NewVisitors:       newCount,
			ReturningVisitors: retCount,
			TotalVisitors:     newCount + retCount,
		})
	}

	return &dto.NewVsReturningVisitorsResponse{NewVsReturningTrend: trend}, nil
}

// ---- Query: Visitors By Device ---------------------------------------------

// QueryVisitorsByDevice runs the uniq(user_id) per device_type query filtered
// by date range and returns a VisitorsByDeviceResponse with percentage calculated.
func (s *ClickHouseService) QueryVisitorsByDevice(startDate, endDate string) (*dto.VisitorsByDeviceResponse, error) {
	startDateTime := startDate + " 00:00:00"
	endDateTime := endDate + " 23:59:59"

	query := fmt.Sprintf(`
SELECT
    device_type,
    uniq(user_id) AS users
FROM analytics.events
WHERE timestamp >= toDateTime('%s')
  AND timestamp <= toDateTime('%s')
GROUP BY device_type
ORDER BY users DESC
FORMAT JSON
`, startDateTime, endDateTime)

	body, err := s.query(query)
	if err != nil {
		return nil, err
	}

	var chResp clickhouseResponse
	if err := json.Unmarshal(body, &chResp); err != nil {
		return nil, fmt.Errorf("failed to parse clickhouse response: %w", err)
	}

	// Parse rows and compute total for percentage calculation.
	type deviceRow struct {
		device string
		count  int
	}

	knownDevices := map[string]bool{"Desktop": true, "Mobile": true, "Tablet": true, "Unknown": true}
	deviceOrder := []string{"Desktop", "Mobile", "Tablet", "Unknown"}
	deviceCounts := map[string]int{"Desktop": 0, "Mobile": 0, "Tablet": 0, "Unknown": 0}

	totalVisitors := 0
	for _, row := range chResp.Data {
		count, _ := strconv.Atoi(row["users"])
		device := row["device_type"]
		if !knownDevices[device] {
			device = "Unknown"
		}
		deviceCounts[device] += count
		totalVisitors += count
	}

	var trend []dto.DeviceTrend
	for _, device := range deviceOrder {
		count := deviceCounts[device]
		if count == 0 {
			continue
		}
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

	return &dto.VisitorsByDeviceResponse{DeviceTrend: trend}, nil
}

// ---- Shared HTTP helpers ---------------------------------------------------

func (s *ClickHouseService) execute(query string) error {
	_, err := s.query(query)
	return err
}

func (s *ClickHouseService) query(query string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodPost, s.url, bytes.NewBufferString(query))
	if err != nil {
		return nil, fmt.Errorf("failed to create clickhouse request: %w", err)
	}

	req.SetBasicAuth(s.username, s.password)
	req.Header.Set("Content-Type", "text/plain")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("clickhouse request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read clickhouse response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("clickhouse returned status %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}
