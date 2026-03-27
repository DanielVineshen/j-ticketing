// File: j-ticketing/internal/core/dto/report/report.go
package report

import (
	"time"
)

// DTOs for API requests/responses
type CreateReportRequest struct {
	Title       string   `json:"title" validate:"required"`
	Type        string   `json:"type" validate:"required,oneof=onsite_visitors sales members online_visitors"`
	DataOptions []string `json:"dataOptions" validate:"required,min=1"` // Will be joined with semicolon
	Frequency   string   `json:"frequency" validate:"required,oneof=one_time daily weekly monthly quarterly annual"`
	EmailTo     string   `json:"emailTo" validate:"required,email"`
	Desc        *string  `json:"desc"`
	Format      []string `json:"format" validate:"required,min=1,dive,oneof=excel csv pdf"`
}

type UpdateReportRequest struct {
	ReportId    uint     `json:"reportId" validate:"required"`
	Title       *string  `json:"title"`
	DataOptions []string `json:"dataOptions"`
	Frequency   *string  `json:"frequency" validate:"omitempty,oneof=one_time daily weekly monthly quarterly annual"`
	EmailTo     *string  `json:"emailTo" validate:"omitempty,email"`
	Desc        *string  `json:"desc"`
	Format      []string `json:"format"`
}

type ReportResponse struct {
	ReportId          uint                       `json:"reportId"`
	Title             string                     `json:"title"`
	Type              string                     `json:"type"`
	DataOptions       []string                   `json:"dataOptions"` // Split from semicolon-separated
	Frequency         string                     `json:"frequency"`
	EmailTo           string                     `json:"emailTo"`
	Desc              *string                    `json:"desc"`
	Format            []string                   `json:"format"` // Split from semicolon-separated
	IsDeleted         bool                       `json:"isDeleted"`
	LastDateSeen      *string                    `json:"lastDateSeen"`
	CreatedAt         time.Time                  `json:"createdAt"`
	UpdatedAt         time.Time                  `json:"updatedAt"`
	ReportAttachments []ReportAttachmentResponse `json:"attachments"`
}

type ReportAttachmentResponse struct {
	ReportAttachmentId uint      `json:"reportAttachmentId"`
	Title              string    `json:"title"`
	Type               string    `json:"type"`
	EmailTo            string    `json:"emailTo"`
	AttachmentName     string    `json:"attachmentName"`
	AttachmentPath     string    `json:"attachmentPath"`
	AttachmentSize     int64     `json:"attachmentSize"`
	GeneratedDate      string    `json:"generatedDate"`
	ContentType        string    `json:"contentType"`
	CreatedAt          time.Time `json:"createdAt"`
}

// GenerateReportRequest represents the request to generate a report
type GenerateReportRequest struct {
	ReportId  uint     `json:"reportId" validate:"required"`
	StartDate string   `json:"startDate" validate:"required"` // YYYY-MM-DD format
	EndDate   string   `json:"endDate" validate:"required"`   // YYYY-MM-DD format
	Mode      string   `json:"mode"`                          // only used for testing - set to 'local_download' if testing, else leave as empty
	Format    []string `json:"format"`                        // e.g. ["excel", "csv", "pdf"] or just ["excel"]
}

// ExcelReportData represents the structure for Excel data
type ExcelReportData struct {
	ReportTitle string                 `json:"reportTitle"`
	StartDate   string                 `json:"startDate"`
	EndDate     string                 `json:"endDate"`
	DataSets    []ExcelDataSet         `json:"dataSets"`
	Summary     map[string]interface{} `json:"summary"`
}

type ExcelDataSet struct {
	Title        string                   `json:"title"`
	Type         string                   `json:"type"` // table, chart
	SummaryData  []OrderedKeyValue        `json:"summaryData"`
	TableHeaders []string                 `json:"tableHeaders,omitempty"`
	TableData    []map[string]interface{} `json:"tableData,omitempty"`
	ChartConfig  *ChartConfig             `json:"chartConfig,omitempty"`
}

type ChartConfig struct {
	ChartType  string                   `json:"chartType"` // bar, pie, line
	XAxis      string                   `json:"xAxis"`
	YAxis      string                   `json:"yAxis"`
	Data       []map[string]interface{} `json:"data"`
	Width      int                      `json:"width"`
	Height     int                      `json:"height"`
	SeriesName string                   `json:"seriesName,omitempty"`
}

type SeriesConfig struct {
	Name   string `json:"name"`
	Column string `json:"column"`
}

type OrderedKeyValue struct {
	Key   string      `json:"key"`
	Value interface{} `json:"value"`
}

type DeleteReportRequest struct {
	ReportId uint `json:"reportId" validate:"required"`
}

type DeleteReportAttachmentRequest struct {
	ReportAttachmentId uint `json:"reportAttachmentId" validate:"required"`
}
