// File: j-ticketing/internal/core/services/clickhouse_service.go
package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"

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
