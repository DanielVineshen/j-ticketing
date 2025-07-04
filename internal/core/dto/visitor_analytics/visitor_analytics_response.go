// File: j-ticketing/internal/core/dto/visitor_analytics/visitor_analytics_response.go
package dto

// NewVsReturningVisitorsResponse represents new vs returning visitors
type NewVsReturningVisitorsResponse struct {
	NewVsReturningTrend []NewVsReturningTrend `json:"newVsReturningTrend"`
}

type NewVsReturningTrend struct {
	Date              string `json:"date"`
	NewVisitors       int    `json:"newVisitors"`
	ReturningVisitors int    `json:"returningVisitors"`
	TotalVisitors     int    `json:"totalVisitors"`
}

// TotalUniqueVisitorsResponse represents total unique visitors
type TotalUniqueVisitorsResponse struct {
	SumTotalUniqueVisitors int                   `json:"sumTotalUniqueVisitors"`
	UniqueVisitorsTrend    []UniqueVisitorsTrend `json:"uniqueVisitorsTrend"`
}

type UniqueVisitorsTrend struct {
	Date           string `json:"date"`
	UniqueVisitors int    `json:"uniqueVisitors"`
}

// PeakTimeAnalysisResponse represents peak time analysis
type PeakTimeAnalysisResponse struct {
	PeakTime      string          `json:"peakTime"`
	PeakTimeTrend []PeakTimeTrend `json:"peakTimeTrend"`
}

type PeakTimeTrend struct {
	Time          string `json:"time"`
	TotalVisitors int    `json:"totalVisitors"`
}

// PeakDayAnalysisResponse represents peak day analysis
type PeakDayAnalysisResponse struct {
	PeakDay      string         `json:"peakDay"`
	PeakDayTrend []PeakDayTrend `json:"peakDayTrend"`
}

type PeakDayTrend struct {
	Time          string `json:"time"`
	TotalVisitors int    `json:"totalVisitors"`
}

// AverageSessionDurationResponse represents average session duration
type AverageSessionDurationResponse struct {
	SumAverageDuration   int                    `json:"sumAverageDuration"`
	AverageDurationTrend []AverageDurationTrend `json:"averageDurationTrend"`
}

type AverageDurationTrend struct {
	Date            string `json:"date"`
	AverageDuration int    `json:"averageDuration"`
}

// VisitorsByDeviceResponse represents visitors by device
type VisitorsByDeviceResponse struct {
	DeviceTrend []DeviceTrend `json:"deviceTrend"`
}

type DeviceTrend struct {
	Device        string  `json:"device"`
	TotalVisitors int     `json:"totalVisitors"`
	Percentage    float64 `json:"percentage"`
}
