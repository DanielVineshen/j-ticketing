// File: j-ticketing/internal/core/services/report_service.go
package service

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	dto "j-ticketing/internal/core/dto/report"
	"j-ticketing/internal/db/models"
	"j-ticketing/internal/db/repositories"
	"j-ticketing/pkg/email"
)

type ReportService struct {
	reportRepo              repositories.ReportRepository
	reportAttachmentRepo    repositories.ReportAttachmentRepository
	orderTicketGroupService *OrderTicketGroupService
	memberAnalyticsService  *MemberAnalyticsService
	salesAnalyticsService   *SalesAnalyticsService
	visitorAnalyticsService *VisitorAnalyticsService
	excelService            *ExcelService
	emailService            email.EmailService
}

// NewReportService creates a new report service
func NewReportService(
	reportRepo repositories.ReportRepository,
	reportAttachmentRepo repositories.ReportAttachmentRepository,
	orderTicketGroupService *OrderTicketGroupService,
	memberAnalyticsService *MemberAnalyticsService,
	salesAnalyticsService *SalesAnalyticsService,
	visitorAnalyticsService *VisitorAnalyticsService,
	excelService *ExcelService,
	emailService email.EmailService,
) *ReportService {
	return &ReportService{
		reportRepo:              reportRepo,
		reportAttachmentRepo:    reportAttachmentRepo,
		orderTicketGroupService: orderTicketGroupService,
		memberAnalyticsService:  memberAnalyticsService,
		salesAnalyticsService:   salesAnalyticsService,
		visitorAnalyticsService: visitorAnalyticsService,
		excelService:            excelService,
		emailService:            emailService,
	}
}

// Shorten date for chart display: "2026-02-24" -> "02-24"
func shortDate(date string) string {
	parts := strings.Split(date, "-")
	if len(parts) == 3 {
		return parts[1] + "-" + parts[2]
	}
	return date
}

func (s *ReportService) validateFrequencyForType(reportType, frequency string) error {
	switch reportType {
	case "online_visitors":
		// Online visitors can only be one_time, daily, or weekly due to 7-day data retention
		validFrequencies := []string{"one_time", "daily", "weekly"}
		for _, validFreq := range validFrequencies {
			if frequency == validFreq {
				return nil
			}
		}
		return fmt.Errorf("frequency '%s' is not allowed for online_visitors reports. Only one_time, daily, and weekly are supported due to 7-day data retention", frequency)
	}
	return nil // No restrictions for other types
}

// CreateReport creates a new report configuration
func (s *ReportService) CreateReport(req *dto.CreateReportRequest) (*dto.ReportResponse, error) {
	// Validate data options based on report type
	if err := s.validateDataOptions(req.Type, req.DataOptions); err != nil {
		return nil, err
	}

	if err := s.validateFrequencyForType(req.Type, req.Frequency); err != nil {
		return nil, err
	}

	// Join data options with semicolon
	dataOptionsStr := strings.Join(req.DataOptions, ";")

	// Join formats with semicolon
	formatStr := strings.Join(req.Format, ";")

	report := &models.Report{
		Title:       req.Title,
		Type:        req.Type,
		DataOptions: dataOptionsStr,
		Frequency:   req.Frequency,
		EmailTo:     req.EmailTo,
		Desc:        nullStringFromPtr(req.Desc),
		Format:      formatStr,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.reportRepo.Create(report); err != nil {
		return nil, fmt.Errorf("failed to create report: %w", err)
	}

	return s.convertToReportResponse(report), nil
}

// PreviewReport generates preview data without saving files
func (s *ReportService) PreviewReport(req *dto.GenerateReportRequest) (*dto.ExcelReportData, error) {
	// Get report configuration
	report, err := s.reportRepo.FindByID(req.ReportId)
	if err != nil {
		return nil, fmt.Errorf("failed to find report: %w", err)
	}
	if report == nil {
		return nil, fmt.Errorf("report not found")
	}

	// Parse data options
	dataOptions := strings.Split(report.DataOptions, ";")

	// Generate preview data based on type
	switch report.Type {
	case "onsite_visitors":
		return s.generateOnsiteVisitorsReport(report, dataOptions, req.StartDate, req.EndDate)
	case "members":
		return s.generateMembersReport(report, dataOptions, req.StartDate, req.EndDate)
	case "sales":
		return s.generateSalesReport(report, dataOptions, req.StartDate, req.EndDate)
	case "online_visitors":
		return s.generateOnlineVisitorsReport(report, dataOptions, req.StartDate, req.EndDate)
	default:
		return nil, fmt.Errorf("unsupported report type: %s", report.Type)
	}
}

// Helper methods
func (s *ReportService) validateDataOptions(reportType string, dataOptions []string) error {
	var validOptions []string

	switch reportType {
	case "onsite_visitors":
		validOptions = dto.ValidOnsiteVisitorsDataOptions()
	case "members":
		validOptions = dto.ValidMembersDataOptions()
	case "sales":
		validOptions = dto.ValidSalesDataOptions()
	case "online_visitors":
		validOptions = dto.ValidOnlineVisitorsDataOptions()
	default:
		return fmt.Errorf("unsupported report type: %s", reportType)
	}

	// Check if all provided options are valid
	for _, option := range dataOptions {
		valid := false
		for _, validOption := range validOptions {
			if option == validOption {
				valid = true
				break
			}
		}
		if !valid {
			return fmt.Errorf("invalid data option '%s' for report type '%s'", option, reportType)
		}
	}

	return nil
}

func (s *ReportService) validateFormats(formats []string) error {
	for _, format := range formats {
		if format != "excel" && format != "csv" && format != "pdf" {
			return fmt.Errorf("invalid format option for report")
		}
	}

	return nil
}

// GenerateReport generates a report based on configuration and date range
func (s *ReportService) GenerateReport(req *dto.GenerateReportRequest) ([]*models.ReportAttachment, error) {
	// Get report configuration
	report, err := s.reportRepo.FindByID(req.ReportId)
	if err != nil {
		return nil, fmt.Errorf("failed to find report: %w", err)
	}
	if report == nil {
		return nil, fmt.Errorf("report not found")
	}

	// Parse data options
	dataOptions := strings.Split(report.DataOptions, ";")

	formats := strings.Split(report.Format, ";")

	// Generate report data based on type
	var reportData *dto.ExcelReportData
	switch report.Type {
	case "onsite_visitors":
		reportData, err = s.generateOnsiteVisitorsReport(report, dataOptions, req.StartDate, req.EndDate)
	case "members":
		reportData, err = s.generateMembersReport(report, dataOptions, req.StartDate, req.EndDate)
	case "sales":
		reportData, err = s.generateSalesReport(report, dataOptions, req.StartDate, req.EndDate)
	case "online_visitors":
		reportData, err = s.generateOnlineVisitorsReport(report, dataOptions, req.StartDate, req.EndDate)
	default:
		return nil, fmt.Errorf("unsupported report type: %s", report.Type)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to generate report data: %w", err)
	}

	// Generate Excel file first (always needed, even for PDF conversion)
	excelFile, err := s.excelService.GenerateExcelReport(reportData, false)
	if err != nil {
		return nil, fmt.Errorf("failed to generate excel file: %w", err)
	}

	var attachments []*models.ReportAttachment

	for _, format := range formats {
		var fileBytes []byte

		switch format {
		case "excel":
			fileBytes = excelFile

		case "csv":
			csvBytes, err := s.convertExcelToCSV(reportData)
			if err != nil {
				return nil, fmt.Errorf("failed to convert to csv: %w", err)
			}
			fileBytes = csvBytes

		case "pdf":
			// Generate excel with chart below for better PDF layout
			excelForPDF, err := s.excelService.GenerateExcelReport(reportData, true) // chart below table
			if err != nil {
				return nil, fmt.Errorf("failed to generate excel for pdf: %w", err)
			}
			pdfBytes, err := s.convertExcelToPDF(excelForPDF, report.Title)
			if err != nil {
				return nil, fmt.Errorf("failed to convert to pdf: %w", err)
			}
			fileBytes = pdfBytes

		default:
			return nil, fmt.Errorf("unsupported format: %s", format)
		}

		attachment, err := s.saveReportAttachment(report, fileBytes, req.StartDate, req.EndDate, req.Mode, format)
		if err != nil {
			return nil, fmt.Errorf("failed to save %s attachment: %w", format, err)
		}

		attachments = append(attachments, attachment)
	}

	return attachments, nil
}

// generateSalesReport generates data for sales report
func (s *ReportService) generateSalesReport(report *models.Report, dataOptions []string, startDate, endDate string) (*dto.ExcelReportData, error) {
	reportData := &dto.ExcelReportData{
		ReportTitle: report.Title,
		StartDate:   startDate,
		EndDate:     endDate,
		DataSets:    []dto.ExcelDataSet{},
		Summary:     make(map[string]interface{}),
	}

	for _, option := range dataOptions {
		switch strings.TrimSpace(option) {
		case string(dto.Sales):
			if err := s.addTotalRevenueData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		case string(dto.Orders):
			if err := s.addTotalOrdersData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		case string(dto.AverageOrderValue):
			if err := s.addAvgOrderValueData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		case string(dto.TopSalesProduct):
			if err := s.addTopSalesProductData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		case string(dto.SalesByAttraction):
			if err := s.addSalesByAttractionData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		case string(dto.SalesByProduct):
			if err := s.addSalesByProductData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		case string(dto.SalesByAgeGroup):
			if err := s.addSalesByAgeGroupData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		case string(dto.SalesByPaymentMethod):
			if err := s.addSalesByPaymentMethodData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		case string(dto.SalesByNationality):
			if err := s.addSalesByNationalityData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		}
	}

	return reportData, nil
}

// Sales Analytics Report Methods
func (s *ReportService) addTotalRevenueData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.salesAnalyticsService.GetTotalRevenue(startDate, endDate)
	if err != nil {
		return err
	}

	summaryData := []dto.OrderedKeyValue{
		{Key: "Date Range", Value: fmt.Sprintf("%s - %s", startDate, endDate)},
		{Key: "Total Revenue", Value: fmt.Sprintf("RM %.2f", data.SumTotalRevenue)},
	}

	tableHeaders := []string{"Date", "Revenue"}

	// Daily data table
	dailyTableData := make([]map[string]interface{}, 0, len(data.RevenueTrend))
	chartData := make([]map[string]interface{}, 0, len(data.RevenueTrend))

	for _, daily := range data.RevenueTrend {
		dailyTableData = append(dailyTableData, map[string]interface{}{
			"Date":    daily.Date,
			"Revenue": daily.TotalRevenue,
		})

		chartData = append(chartData, map[string]interface{}{
			"Date":    shortDate(daily.Date),
			"Revenue": daily.TotalRevenue,
		})
	}

	dataSet := dto.ExcelDataSet{
		Title:        "Total Revenue Analysis",
		Type:         "table",
		SummaryData:  summaryData,
		TableHeaders: tableHeaders,
		TableData:    dailyTableData,
		ChartConfig: &dto.ChartConfig{
			ChartType:  "line",
			XAxis:      "Date",
			YAxis:      "Revenue",
			Data:       chartData,
			SeriesName: "Daily Revenue",
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)
	reportData.Summary["totalRevenue"] = data.SumTotalRevenue

	return nil
}

func (s *ReportService) addTotalOrdersData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.salesAnalyticsService.GetTotalOrders(startDate, endDate)
	if err != nil {
		return err
	}

	summaryData := []dto.OrderedKeyValue{
		{Key: "Date Range", Value: fmt.Sprintf("%s - %s", startDate, endDate)},
		{Key: "Total Orders", Value: data.SumTotalOrders},
	}

	tableHeaders := []string{"Date", "Orders"}

	// Daily data table
	dailyTableData := make([]map[string]interface{}, 0, len(data.OrderTrend))
	chartData := make([]map[string]interface{}, 0, len(data.OrderTrend))

	for _, daily := range data.OrderTrend {
		dailyTableData = append(dailyTableData, map[string]interface{}{
			"Date":   daily.Date,
			"Orders": daily.TotalOrders,
		})

		chartData = append(chartData, map[string]interface{}{
			"Date":   shortDate(daily.Date),
			"Orders": daily.TotalOrders,
		})
	}

	dataSet := dto.ExcelDataSet{
		Title:        "Total Orders Analysis",
		Type:         "table",
		SummaryData:  summaryData,
		TableHeaders: tableHeaders,
		TableData:    dailyTableData,
		ChartConfig: &dto.ChartConfig{
			ChartType:  "bar",
			XAxis:      "Date",
			YAxis:      "Orders",
			Data:       chartData,
			SeriesName: "Daily Orders",
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)
	reportData.Summary["totalOrders"] = data.SumTotalOrders

	return nil
}

func (s *ReportService) addAvgOrderValueData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.salesAnalyticsService.GetAvgOrderValue(startDate, endDate)
	if err != nil {
		return err
	}

	summaryData := []dto.OrderedKeyValue{
		{Key: "Date Range", Value: fmt.Sprintf("%s - %s", startDate, endDate)},
		{Key: "Average Order Value", Value: fmt.Sprintf("RM %.2f", data.TotalAvgOrderValue)},
	}

	tableHeaders := []string{"Date", "Average Order Value"}

	// Daily data table
	dailyTableData := make([]map[string]interface{}, 0, len(data.AvgOrderValueTrend))
	chartData := make([]map[string]interface{}, 0, len(data.AvgOrderValueTrend))

	for _, daily := range data.AvgOrderValueTrend {
		dailyTableData = append(dailyTableData, map[string]interface{}{
			"Date":                daily.Date,
			"Average Order Value": daily.AvgOrderValue,
		})

		chartData = append(chartData, map[string]interface{}{
			"Date":  shortDate(daily.Date),
			"Value": daily.AvgOrderValue,
		})
	}

	dataSet := dto.ExcelDataSet{
		Title:        "Average Order Value Analysis",
		Type:         "table",
		SummaryData:  summaryData,
		TableHeaders: tableHeaders,
		TableData:    dailyTableData,
		ChartConfig: &dto.ChartConfig{
			ChartType:  "line",
			XAxis:      "Date",
			YAxis:      "Value",
			Data:       chartData,
			SeriesName: "Average Order Value",
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)
	reportData.Summary["avgOrderValue"] = data.TotalAvgOrderValue

	return nil
}

func (s *ReportService) addTopSalesProductData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.salesAnalyticsService.GetTopSalesProduct(startDate, endDate)
	if err != nil {
		return err
	}

	summaryData := []dto.OrderedKeyValue{
		{Key: "Date Range", Value: fmt.Sprintf("%s - %s", startDate, endDate)},
		{Key: "Top Product", Value: data.TopSaleProduct.TicketGroupName},
		{Key: "Top Product Orders", Value: data.TopSaleProduct.SumTotalOrders},
	}

	tableHeaders := []string{"Product Name", "Total Quantity", "Total Revenue", "Total Orders"}

	// Product data table
	tableData := make([]map[string]interface{}, 0, len(data.TopSaleProductTrend))
	chartData := make([]map[string]interface{}, 0)

	for _, product := range data.TopSaleProductTrend {
		tableData = append(tableData, map[string]interface{}{
			"Product Name":   product.TicketGroupName,
			"Total Quantity": product.TotalQuantity,
			"Total Revenue":  product.TotalRevenue,
			"Total Orders":   product.TotalOrders,
		})

		// Only include in chart if there are sales
		//if product.TotalQuantity > 0 {
		//	chartData = append(chartData, map[string]interface{}{
		//		"Product":  product.TicketGroupName,
		//		"Quantity": product.TotalQuantity,
		//	})
		//}
	}

	dataSet := dto.ExcelDataSet{
		Title:        "Top Sales Product Analysis",
		Type:         "table",
		SummaryData:  summaryData,
		TableHeaders: tableHeaders,
		TableData:    tableData,
		ChartConfig: &dto.ChartConfig{
			ChartType: "bar",
			XAxis:     "Product",
			YAxis:     "Quantity",
			Data:      chartData,
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)
	reportData.Summary["topProduct"] = data.TopSaleProduct.TicketGroupName

	return nil
}

func (s *ReportService) addSalesByAttractionData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.salesAnalyticsService.GetSalesByTicketGroup(startDate, endDate)
	if err != nil {
		return err
	}

	tableHeaders := []string{"Attraction", "Total Revenue", "Total Orders", "Sales Percentage"}

	// Convert to table data
	tableData := make([]map[string]interface{}, 0, len(data.TicketGroupTrend))
	chartData := make([]map[string]interface{}, 0)

	for _, attraction := range data.TicketGroupTrend {
		tableData = append(tableData, map[string]interface{}{
			"Attraction":       attraction.TicketGroupName,
			"Total Revenue":    attraction.TotalRevenue,
			"Total Orders":     attraction.TotalOrders,
			"Sales Percentage": fmt.Sprintf("%.2f%%", attraction.SalesPercentage),
		})

		// Only include in chart if there are sales
		//if attraction.TotalOrders > 0 {
		//	chartData = append(chartData, map[string]interface{}{
		//		"Attraction": attraction.TicketGroupName,
		//		"Orders":     attraction.TotalOrders,
		//	})
		//}
	}

	dataSet := dto.ExcelDataSet{
		Title:        "Sales by Attraction",
		Type:         "table",
		TableHeaders: tableHeaders,
		TableData:    tableData,
		ChartConfig: &dto.ChartConfig{
			ChartType: "pie",
			XAxis:     "Attraction",
			YAxis:     "Orders",
			Data:      chartData,
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)
	return nil
}

func (s *ReportService) addSalesByProductData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.salesAnalyticsService.GetSalesByTicketVariant(startDate, endDate)
	if err != nil {
		return err
	}

	tableHeaders := []string{"Ticket", "Total Orders", "Total Revenue", "Sales Percentage"}

	// Convert to table data
	tableData := make([]map[string]interface{}, 0, len(data.TicketVariantTrend))
	chartData := make([]map[string]interface{}, 0)

	for _, attraction := range data.TicketVariantTrend {
		tableData = append(tableData, map[string]interface{}{
			"Ticket":           fmt.Sprintf("%s - %s", attraction.TicketGroup, attraction.TicketVariantName),
			"Total Orders":     attraction.TotalQuantity,
			"Total Revenue":    attraction.TotalRevenue,
			"Sales Percentage": fmt.Sprintf("%.2f%%", attraction.SalesPercentage),
		})

		// Only include in chart if there are sales
		//if attraction.TotalQuantity > 0 {
		//	chartData = append(chartData, map[string]interface{}{
		//		"Ticket": fmt.Sprintf("%s - %s", attraction.TicketGroup, attraction.TicketVariantName),
		//		"Orders": attraction.TotalQuantity,
		//	})
		//}
	}

	if len(tableData) == 0 {
		tableData = append(tableData, map[string]interface{}{
			"Ticket":           "",
			"Total Orders":     "",
			"Total Revenue":    "",
			"Sales Percentage": "",
		})
	}

	//if len(chartData) == 0 {
	//	chartData = append(chartData, map[string]interface{}{
	//		"Ticket": "No Data",
	//		"Orders": 0,
	//	})
	//}

	dataSet := dto.ExcelDataSet{
		Title:        "Sales by Product",
		Type:         "table",
		TableHeaders: tableHeaders,
		TableData:    tableData,
		ChartConfig: &dto.ChartConfig{
			ChartType: "pie",
			XAxis:     "Ticket",
			YAxis:     "Orders",
			Data:      chartData,
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)
	return nil
}

func (s *ReportService) addSalesByAgeGroupData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.salesAnalyticsService.GetSalesByAgeGroup(startDate, endDate)
	if err != nil {
		return err
	}

	tableHeaders := []string{"Age Group", "Total Revenue", "Total Orders", "Sales Percentage"}

	// Convert to table data
	tableData := make([]map[string]interface{}, 0, len(data.SalesByAgeGroupTrend))
	chartData := make([]map[string]interface{}, 0)

	for _, ageGroup := range data.SalesByAgeGroupTrend {
		tableData = append(tableData, map[string]interface{}{
			"Age Group":        ageGroup.AgeGroup,
			"Total Revenue":    ageGroup.TotalRevenue,
			"Total Orders":     ageGroup.TotalOrders,
			"Sales Percentage": fmt.Sprintf("%.2f%%", ageGroup.SalesPercentage),
		})

		// Only include in chart if there are sales
		//if ageGroup.TotalOrders > 0 {
		//	chartData = append(chartData, map[string]interface{}{
		//		"AgeGroup": ageGroup.AgeGroup,
		//		"Revenue":  ageGroup.TotalRevenue,
		//	})
		//}
	}

	dataSet := dto.ExcelDataSet{
		Title:        "Sales by Age Group",
		Type:         "table",
		TableHeaders: tableHeaders,
		TableData:    tableData,
		ChartConfig: &dto.ChartConfig{
			ChartType: "bar",
			XAxis:     "AgeGroup",
			YAxis:     "Revenue",
			Data:      chartData,
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)
	return nil
}

func (s *ReportService) addSalesByPaymentMethodData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.salesAnalyticsService.GetSalesByPaymentMethod(startDate, endDate)
	if err != nil {
		return err
	}

	tableHeaders := []string{"Payment Method", "Total Revenue", "Total Orders", "Sales Percentage"}

	// Convert to table data
	tableData := make([]map[string]interface{}, 0, len(data.PaymentMethodTrend))
	chartData := make([]map[string]interface{}, 0)

	for _, paymentMethod := range data.PaymentMethodTrend {
		tableData = append(tableData, map[string]interface{}{
			"Payment Method":   paymentMethod.PaymentMethod,
			"Total Revenue":    paymentMethod.TotalRevenue,
			"Total Orders":     paymentMethod.TotalOrders,
			"Sales Percentage": fmt.Sprintf("%.2f%%", paymentMethod.SalesPercentage),
		})

		chartData = append(chartData, map[string]interface{}{
			"PaymentMethod": paymentMethod.PaymentMethod,
			"Orders":        paymentMethod.TotalOrders,
		})
	}

	if len(tableData) == 0 {
		tableData = append(tableData, map[string]interface{}{
			"Ticket":           "",
			"Total Orders":     "",
			"Total Revenue":    "",
			"Sales Percentage": "",
		})
	}

	//if len(chartData) == 0 {
	//	chartData = append(chartData, map[string]interface{}{
	//		"PaymentMethod": "No Data",
	//		"Orders":        0,
	//	})
	//}

	dataSet := dto.ExcelDataSet{
		Title:        "Sales by Payment Method",
		Type:         "table",
		TableHeaders: tableHeaders,
		TableData:    tableData,
		ChartConfig: &dto.ChartConfig{
			ChartType: "pie",
			XAxis:     "PaymentMethod",
			YAxis:     "Orders",
			Data:      chartData,
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)
	return nil
}

func (s *ReportService) addSalesByNationalityData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.salesAnalyticsService.GetSalesByNationality(startDate, endDate)
	if err != nil {
		return err
	}

	tableHeaders := []string{"Nationality", "Total Revenue", "Total Orders", "Sales Percentage"}

	// Convert to table data
	tableData := make([]map[string]interface{}, 0, len(data.SalesByNationalityTrend))
	chartData := make([]map[string]interface{}, 0)

	// Calculate summary data
	var localRevenue, internationalRevenue float64
	var localOrders, internationalOrders int
	var localPercentage, internationalPercentage float64

	for _, nationality := range data.SalesByNationalityTrend {
		tableData = append(tableData, map[string]interface{}{
			"Nationality":      nationality.Nationality,
			"Total Revenue":    nationality.TotalRevenue,
			"Total Orders":     nationality.TotalOrders,
			"Sales Percentage": fmt.Sprintf("%.2f%%", nationality.SalesPercentage),
		})

		chartData = append(chartData, map[string]interface{}{
			"Nationality": nationality.Nationality,
			"Orders":      nationality.TotalOrders,
		})

		if nationality.Nationality == "Local" {
			localRevenue = nationality.TotalRevenue
			localOrders = nationality.TotalOrders
			localPercentage = nationality.SalesPercentage
		} else if nationality.Nationality == "International" {
			internationalRevenue = nationality.TotalRevenue
			internationalOrders = nationality.TotalOrders
			internationalPercentage = nationality.SalesPercentage
		}
	}

	dataSet := dto.ExcelDataSet{
		Title:        "Sales by Nationality",
		Type:         "table",
		TableHeaders: tableHeaders,
		TableData:    tableData,
		ChartConfig: &dto.ChartConfig{
			ChartType: "pie",
			XAxis:     "Nationality",
			YAxis:     "Orders",
			Data:      chartData,
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)

	reportData.Summary["salesByNationality"] = fmt.Sprintf("Local: RM %.2f (%d orders, %.1f%%), International: RM %.2f (%d orders, %.1f%%)",
		localRevenue, localOrders, localPercentage,
		internationalRevenue, internationalOrders, internationalPercentage)

	return nil
}

// generateMembersReport generates data for members report
func (s *ReportService) generateMembersReport(report *models.Report, dataOptions []string, startDate, endDate string) (*dto.ExcelReportData, error) {
	reportData := &dto.ExcelReportData{
		ReportTitle: report.Title,
		StartDate:   startDate,
		EndDate:     endDate,
		DataSets:    []dto.ExcelDataSet{},
		Summary:     make(map[string]interface{}),
	}

	for _, option := range dataOptions {
		switch strings.TrimSpace(option) {
		case string(dto.NewMemberRate):
			if err := s.addNewMemberRateData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		case string(dto.NewMembersVsChurn):
			if err := s.addNewMembersVsChurnData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		case string(dto.TotalMembersGrowth):
			if err := s.addTotalMembersGrowthData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		case string(dto.MembersByAgeGroup):
			if err := s.addMembersByAgeGroupData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		case string(dto.MembersByNationality):
			if err := s.addMembersByNationalityData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		}
	}

	return reportData, nil
}

// Member Analytics Report Methods
func (s *ReportService) addNewMemberRateData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	// CHANGE: Call GetTotalNewMembers instead of GetTotalMembers
	data, err := s.memberAnalyticsService.GetTotalNewMembers(startDate, endDate)
	if err != nil {
		return err
	}

	summaryData := []dto.OrderedKeyValue{
		{Key: "Date Range", Value: fmt.Sprintf("%s - %s", startDate, endDate)},
		{Key: "New Member Percentage", Value: fmt.Sprintf("%.2f%%", data.NewMemberPercentage)},
		{Key: "Total Members (All Time)", Value: data.SumTotalMembers},
	}

	tableHeaders := []string{"Date", "New Members", "Day"}

	// Daily data table
	dailyTableData := make([]map[string]interface{}, 0, len(data.MemberTrend))
	chartData := make([]map[string]interface{}, 0, len(data.MemberTrend))

	for _, daily := range data.MemberTrend {
		// Parse date to get day of week
		parsedDate, _ := time.Parse("2006-01-02", daily.Date)
		dayOfWeek := parsedDate.Weekday().String()

		dailyTableData = append(dailyTableData, map[string]interface{}{
			"Date":        daily.Date,
			"New Members": daily.TotalNewMembers,
			"Day":         dayOfWeek,
		})

		chartData = append(chartData, map[string]interface{}{
			"Date":    shortDate(daily.Date),
			"Members": daily.TotalNewMembers,
		})
	}

	dataSet := dto.ExcelDataSet{
		Title:        "New Member Rate Analysis",
		Type:         "table",
		SummaryData:  summaryData,
		TableHeaders: tableHeaders,
		TableData:    dailyTableData,
		ChartConfig: &dto.ChartConfig{
			ChartType:  "bar",
			XAxis:      "Date",
			YAxis:      "Members",
			Data:       chartData,
			SeriesName: "Daily New Members",
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)
	reportData.Summary["newMemberPercentage"] = data.NewMemberPercentage
	reportData.Summary["totalMembers"] = data.SumTotalMembers

	return nil
}

func (s *ReportService) addNewMembersVsChurnData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.memberAnalyticsService.GetMembersNetGrowth(startDate, endDate)
	if err != nil {
		return err
	}

	summaryData := []dto.OrderedKeyValue{
		{Key: "Date Range", Value: fmt.Sprintf("%s - %s", startDate, endDate)},
		{Key: "Total New Members", Value: data.SumTotalNewMembers},
		{Key: "Total Churned Members", Value: data.SumTotalChurnedMembers},
		{Key: "Net Growth", Value: data.SumTotalNetGrowth},
	}

	tableHeaders := []string{"Date", "New Members", "Churned Members", "Net Growth"}

	tableData := make([]map[string]interface{}, 0, len(data.NetGrowthTrend))
	chartData := make([]map[string]interface{}, 0, len(data.NetGrowthTrend))

	for _, daily := range data.NetGrowthTrend {
		tableData = append(tableData, map[string]interface{}{
			"Date":            daily.Date,
			"New Members":     daily.TotalNewMembers,
			"Churned Members": daily.TotalChurnedMembers,
			"Net Growth":      daily.NetGrowth,
		})

		chartData = append(chartData, map[string]interface{}{
			"Date":            shortDate(daily.Date),
			"New Members":     daily.TotalNewMembers,
			"Churned Members": daily.TotalChurnedMembers,
			"Net Growth":      daily.NetGrowth,
		})
	}

	dataSet := dto.ExcelDataSet{
		Title:        "New Members vs Churn Analysis",
		Type:         "table",
		SummaryData:  summaryData,
		TableHeaders: tableHeaders,
		TableData:    tableData,
		ChartConfig: &dto.ChartConfig{
			ChartType:  "line",
			XAxis:      "Date",
			YAxis:      "Members",
			Data:       chartData,
			SeriesName: "Members Growth vs Churn",
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)
	reportData.Summary["netGrowth"] = data.SumTotalNetGrowth

	return nil
}

func (s *ReportService) addTotalMembersGrowthData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.memberAnalyticsService.GetTotalMembers(startDate, endDate)
	if err != nil {
		return err
	}

	summaryData := []dto.OrderedKeyValue{
		{Key: "Date Range", Value: fmt.Sprintf("%s - %s", startDate, endDate)},
		{Key: "Current Period Members", Value: data.CurrentPeriodMembers},
		{Key: "Previous Period Members", Value: data.PreviousPeriodMembers},
		{Key: "Growth Percentage", Value: fmt.Sprintf("%.2f%%", data.GrowthPercentage)},
	}

	tableHeaders := []string{"Date", "Cumulative Members"}

	tableData := make([]map[string]interface{}, 0, len(data.GrowthTrend))
	chartData := make([]map[string]interface{}, 0, len(data.GrowthTrend))

	for _, daily := range data.GrowthTrend {
		tableData = append(tableData, map[string]interface{}{
			"Date":               daily.Date,
			"Cumulative Members": daily.CumulativeMembers,
		})

		chartData = append(chartData, map[string]interface{}{
			"Date":    shortDate(daily.Date),
			"Members": daily.CumulativeMembers,
		})
	}

	dataSet := dto.ExcelDataSet{
		Title:        "Total Members Growth Analysis",
		Type:         "table",
		SummaryData:  summaryData,
		TableHeaders: tableHeaders,
		TableData:    tableData,
		ChartConfig: &dto.ChartConfig{
			ChartType:  "line",
			XAxis:      "Date",
			YAxis:      "Members",
			Data:       chartData,
			SeriesName: "Cumulative Members Growth",
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)
	reportData.Summary["growthPercentage"] = data.GrowthPercentage

	return nil
}

func (s *ReportService) addMembersByAgeGroupData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.memberAnalyticsService.GetMembersByAgeGroup(startDate, endDate)
	if err != nil {
		return err
	}

	tableHeaders := []string{"Age Group", "Total Members", "Percentage"}

	tableData := make([]map[string]interface{}, 0, len(data.MembersByAgeGroupTrend))
	chartData := make([]map[string]interface{}, 0)

	for _, ageGroup := range data.MembersByAgeGroupTrend {
		tableData = append(tableData, map[string]interface{}{
			"Age Group":     ageGroup.AgeGroup,
			"Total Members": ageGroup.TotalMembers,
			"Percentage":    fmt.Sprintf("%.2f%%", ageGroup.MembersPercentage),
		})

		// Only include in chart if there are members
		//if ageGroup.TotalMembers > 0 {
		//	chartData = append(chartData, map[string]interface{}{
		//		"AgeGroup": ageGroup.AgeGroup,
		//		"Members":  ageGroup.TotalMembers,
		//	})
		//}
	}

	dataSet := dto.ExcelDataSet{
		Title:        "Members by Age Group",
		Type:         "table",
		TableHeaders: tableHeaders,
		TableData:    tableData,
		ChartConfig: &dto.ChartConfig{
			ChartType: "pie",
			XAxis:     "AgeGroup",
			YAxis:     "Members",
			Data:      chartData,
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)

	// Calculate total for summary
	totalMembers := 0
	for _, ageGroup := range data.MembersByAgeGroupTrend {
		totalMembers += ageGroup.TotalMembers
	}
	reportData.Summary["membersByAgeGroup"] = fmt.Sprintf("Total: %d members across %d age groups", totalMembers, len(data.MembersByAgeGroupTrend))

	return nil
}

func (s *ReportService) addMembersByNationalityData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.memberAnalyticsService.GetMembersByNationality(startDate, endDate)
	if err != nil {
		return err
	}

	tableHeaders := []string{"Nationality", "Total Members", "Percentage"}

	tableData := make([]map[string]interface{}, 0, len(data.MembersByNationalityTrend))
	chartData := make([]map[string]interface{}, 0)

	for _, nationality := range data.MembersByNationalityTrend {
		tableData = append(tableData, map[string]interface{}{
			"Nationality":   nationality.Nationality,
			"Total Members": nationality.TotalMembers,
			"Percentage":    fmt.Sprintf("%.2f%%", nationality.MembersPercentage),
		})

		// Only include in chart if there are members
		//if nationality.TotalMembers > 0 {
		//	chartData = append(chartData, map[string]interface{}{
		//		"Nationality": nationality.Nationality,
		//		"Members":     nationality.TotalMembers,
		//	})
		//}
	}

	dataSet := dto.ExcelDataSet{
		Title:        "Members by Nationality",
		Type:         "table",
		TableHeaders: tableHeaders,
		TableData:    tableData,
		ChartConfig: &dto.ChartConfig{
			ChartType: "bar",
			XAxis:     "Nationality",
			YAxis:     "Members",
			Data:      chartData,
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)

	// Calculate breakdown for summary
	var localMembers, internationalMembers int
	var localPercentage, internationalPercentage float64

	for _, nationality := range data.MembersByNationalityTrend {
		if nationality.Nationality == "Local" {
			localMembers = nationality.TotalMembers
			localPercentage = nationality.MembersPercentage
		} else if nationality.Nationality == "International" {
			internationalMembers = nationality.TotalMembers
			internationalPercentage = nationality.MembersPercentage
		}
	}

	reportData.Summary["membersByNationality"] = fmt.Sprintf("Local: %d (%.1f%%), International: %d (%.1f%%)",
		localMembers, localPercentage,
		internationalMembers, internationalPercentage)

	return nil
}

// generateOnsiteVisitorsReport generates data for onsite visitors report
func (s *ReportService) generateOnsiteVisitorsReport(report *models.Report, dataOptions []string, startDate, endDate string) (*dto.ExcelReportData, error) {
	reportData := &dto.ExcelReportData{
		ReportTitle: report.Title,
		StartDate:   startDate,
		EndDate:     endDate,
		DataSets:    []dto.ExcelDataSet{},
		Summary:     make(map[string]interface{}),
	}

	for _, option := range dataOptions {
		switch strings.TrimSpace(option) {
		case string(dto.TotalOnsiteVisitors):
			if err := s.addTotalOnsiteVisitorsData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		case string(dto.NewVsReturningVisitors):
			if err := s.addNewVsReturningVisitorsData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		case string(dto.AveragePeakDayAnalysis):
			if err := s.addAveragePeakDayAnalysisData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		case string(dto.VisitorsByAttraction):
			if err := s.addVisitorsByAttractionData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		case string(dto.VisitorsByAgeGroup):
			if err := s.addVisitorsByAgeGroupData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		case string(dto.VisitorsByNationality):
			if err := s.addVisitorsByNationalityData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		}
	}

	return reportData, nil
}

func (s *ReportService) addTotalOnsiteVisitorsData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	// Get data from service - returns *OrderDateRangeResponse
	data, err := s.orderTicketGroupService.GetTotalOnsiteVisitorsWithinRange(startDate, endDate)
	if err != nil {
		return err
	}

	summaryData := []dto.OrderedKeyValue{
		{Key: "Date Range", Value: fmt.Sprintf("%s - %s", startDate, endDate)},
		{Key: "Current Total Records", Value: data.CurrentTotalRecords},
		{Key: "Past Total Records", Value: data.PastTotalRecords},
		{Key: "Diff From Past Period (%)", Value: data.DiffFromPastPeriod},
	}

	tableHeaders := []string{"Date", "Count", "Day"}

	// Daily data table
	dailyTableData := make([]map[string]interface{}, 0, len(data.DailyData))
	for _, daily := range data.DailyData {
		// Parse date to get day of week for better readability
		parsedDate, _ := time.Parse("2006-01-02", daily.Date)
		dayOfWeek := parsedDate.Weekday().String()

		dailyTableData = append(dailyTableData, map[string]interface{}{
			"Date":  daily.Date,
			"Count": daily.Count,
			"Day":   dayOfWeek,
		})
	}

	// Chart data - ensure it uses the exact field names you want
	chartData := make([]map[string]interface{}, 0, len(data.DailyData))
	for _, daily := range data.DailyData {
		chartData = append(chartData, map[string]interface{}{
			"Date":  shortDate(daily.Date), // X-axis
			"Count": daily.Count,           // Y-axis
		})
	}

	dailyDataSet := dto.ExcelDataSet{
		Title:        "Daily Visitor Data",
		Type:         "table",
		SummaryData:  summaryData,
		TableHeaders: tableHeaders,
		TableData:    dailyTableData,
		ChartConfig: &dto.ChartConfig{
			ChartType:  "bar",
			XAxis:      "Date",  // Must match the key in chartData
			YAxis:      "Count", // Must match the key in chartData
			Data:       chartData,
			SeriesName: "Daily Visitors",
		},
	}

	// Add dataset to report
	reportData.DataSets = append(reportData.DataSets, dailyDataSet)

	// Add basic summary for report metadata
	reportData.Summary["totalVisitors"] = data.CurrentTotalRecords
	reportData.Summary["startDate"] = data.StartDate
	reportData.Summary["endDate"] = data.EndDate

	return nil
}

func (s *ReportService) addNewVsReturningVisitorsData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.orderTicketGroupService.GetNewVsReturningOnsiteVisitors(startDate, endDate)
	if err != nil {
		return err
	}

	summaryData := []dto.OrderedKeyValue{
		{Key: "Date Range", Value: fmt.Sprintf("%s - %s", startDate, endDate)},
		{Key: "New Total Records", Value: data.CurrentNewTotalRecords},
		{Key: "Returning Total Records", Value: data.CurrentReturningTotalRecords},
		{Key: "Diff From Past Period (%)", Value: data.DiffNewFromPastPeriod},
	}

	tableHeaders := []string{"Date", "New Visitors", "Returning Visitors", "Total Visitors"}

	// Create table data with all three columns
	tableData := make([]map[string]interface{}, 0)
	chartData := make([]map[string]interface{}, 0)

	// Process daily data to show trends over time
	for _, daily := range data.DailyData { // Assuming you have daily breakdown
		tableData = append(tableData, map[string]interface{}{
			"Date":               daily.Date,
			"New Visitors":       daily.NewCount,
			"Returning Visitors": daily.ReturningCount,
			"Total Visitors":     daily.NewCount + daily.ReturningCount,
		})

		// Chart data needs both series
		chartData = append(chartData, map[string]interface{}{
			"Date":               shortDate(daily.Date),
			"New Visitors":       daily.NewCount,
			"Returning Visitors": daily.ReturningCount,
		})
	}

	dataSet := dto.ExcelDataSet{
		Title:        "New vs Returning Visitors Trends",
		Type:         "table",
		SummaryData:  summaryData,
		TableData:    tableData,
		TableHeaders: tableHeaders,
		ChartConfig: &dto.ChartConfig{
			ChartType:  "line",
			XAxis:      "Date",
			YAxis:      "Visitors",
			Data:       chartData,
			SeriesName: "New vs Returning Visitors",
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)
	return nil
}

func (s *ReportService) addAveragePeakDayAnalysisData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.orderTicketGroupService.GetAveragePeakDayAnalysis(startDate, endDate)
	if err != nil {
		return err
	}

	summaryData := []dto.OrderedKeyValue{
		{Key: "Date Range", Value: fmt.Sprintf("%s - %s", startDate, endDate)},
		{Key: "Peak Day", Value: data.PeakDay},
		{Key: "Peak Visitors", Value: data.PeakDayCount},
	}

	tableHeaders := []string{"Day of Week", "Total Count", "Average"}

	// Convert weekly data to table
	tableData := make([]map[string]interface{}, 0)
	chartData := make([]map[string]interface{}, 0)

	for _, weekData := range data.WeeklyData {
		tableData = append(tableData, map[string]interface{}{
			"Day of Week": weekData.DayOfWeek,
			"Total Count": weekData.Count,
			"Average":     weekData.Average,
		})

		chartData = append(chartData, map[string]interface{}{
			"Day":   weekData.DayOfWeek,
			"Count": weekData.Count,
		})
	}

	dataSet := dto.ExcelDataSet{
		Title:        "Peak Day Analysis",
		Type:         "table",
		SummaryData:  summaryData,
		TableData:    tableData,
		TableHeaders: tableHeaders,
		ChartConfig: &dto.ChartConfig{
			ChartType: "bar",
			XAxis:     "Day",
			YAxis:     "Count",
			Data:      chartData,
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)
	reportData.Summary["peakDay"] = data.PeakDay
	reportData.Summary["peakDayCount"] = data.PeakDayCount
	return nil
}

func (s *ReportService) addVisitorsByAttractionData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.orderTicketGroupService.GetVisitorsByAttraction(startDate, endDate)
	if err != nil {
		return err
	}

	tableHeaders := []string{"Attraction", "Total Visitors", "Percentage"}

	// Convert to table data
	tableData := make([]map[string]interface{}, 0)
	chartData := make([]map[string]interface{}, 0)

	for _, attraction := range data.AttractionData {
		tableData = append(tableData, map[string]interface{}{
			"Attraction":     attraction.TicketGroupName,
			"Total Visitors": attraction.TotalVisitors,
			"Percentage":     fmt.Sprintf("%.2f%%", attraction.Percentage),
		})

		// Only include in chart if there are visitors
		//if attraction.TotalVisitors > 0 {
		//	chartData = append(chartData, map[string]interface{}{
		//		"Attraction": attraction.TicketGroupName,
		//		"Visitors":   attraction.TotalVisitors,
		//	})
		//}
	}

	dataSet := dto.ExcelDataSet{
		Title:        "Visitors by Attraction",
		Type:         "table",
		TableData:    tableData,
		TableHeaders: tableHeaders,
		ChartConfig: &dto.ChartConfig{
			ChartType: "pie",
			XAxis:     "Attraction",
			YAxis:     "Visitors",
			Data:      chartData,
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)
	return nil
}

func (s *ReportService) addVisitorsByAgeGroupData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.orderTicketGroupService.GetVisitorsByAgeGroup(startDate, endDate)
	if err != nil {
		return err
	}

	tableHeaders := []string{"Age Group", "Total Visitors", "Percentage"}

	// Convert VisitorsByAgeGroupResponse to table data
	tableData := make([]map[string]interface{}, 0)
	chartData := make([]map[string]interface{}, 0)

	// Process the actual VisitorsByAgeGroupResponse structure
	for _, ageGroupData := range data.AgeGroupData {
		tableData = append(tableData, map[string]interface{}{
			"Age Group":      ageGroupData.AgeGroup,
			"Total Visitors": ageGroupData.TotalVisitors,
			"Percentage":     fmt.Sprintf("%.2f%%", ageGroupData.Percentage),
		})

		// Only include in chart if there are visitors
		//if ageGroupData.TotalVisitors > 0 {
		//	chartData = append(chartData, map[string]interface{}{
		//		"AgeGroup": ageGroupData.AgeGroup,
		//		"Visitors": ageGroupData.TotalVisitors,
		//	})
		//}
	}

	dataSet := dto.ExcelDataSet{
		Title:        "Visitors by Age Group",
		Type:         "table",
		TableData:    tableData,
		TableHeaders: tableHeaders,
		ChartConfig: &dto.ChartConfig{
			ChartType: "pie",
			XAxis:     "AgeGroup",
			YAxis:     "Visitors",
			Data:      chartData,
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)
	reportData.Summary["ageGroupBreakdown"] = fmt.Sprintf("Total: %d visitors across %d age groups", data.TotalVisitors, len(data.AgeGroupData))
	return nil
}

func (s *ReportService) addVisitorsByNationalityData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.orderTicketGroupService.GetVisitorsByNationality(startDate, endDate)
	if err != nil {
		return err
	}

	tableHeaders := []string{"Nationality", "Total Visitors", "Percentage"}

	// Convert VisitorsByNationalityResponse to table data
	tableData := make([]map[string]interface{}, 0)
	chartData := make([]map[string]interface{}, 0)

	// Process the actual VisitorsByNationalityResponse structure
	for _, nationalityData := range data.NationalityData {
		tableData = append(tableData, map[string]interface{}{
			"Nationality":    nationalityData.Nationality,
			"Total Visitors": nationalityData.TotalVisitors,
			"Percentage":     fmt.Sprintf("%.2f%%", nationalityData.Percentage),
		})

		// Only include in chart if there are visitors
		//if nationalityData.TotalVisitors > 0 {
		//	chartData = append(chartData, map[string]interface{}{
		//		"Nationality": nationalityData.Nationality,
		//		"Visitors":    nationalityData.TotalVisitors,
		//	})
		//}
	}

	dataSet := dto.ExcelDataSet{
		Title:        "Visitors by Nationality",
		Type:         "table",
		TableData:    tableData,
		TableHeaders: tableHeaders,
		ChartConfig: &dto.ChartConfig{
			ChartType: "bar",
			XAxis:     "Nationality",
			YAxis:     "Visitors",
			Data:      chartData,
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)

	// Calculate local vs international breakdown for summary
	var localVisitors, internationalVisitors int
	var localPercentage, internationalPercentage float64

	for _, nationalityData := range data.NationalityData {
		if nationalityData.Nationality == "Local" {
			localVisitors = nationalityData.TotalVisitors
			localPercentage = nationalityData.Percentage
		} else if nationalityData.Nationality == "International" {
			internationalVisitors = nationalityData.TotalVisitors
			internationalPercentage = nationalityData.Percentage
		}
	}

	reportData.Summary["nationalityBreakdown"] = fmt.Sprintf("Local: %d (%.1f%%), International: %d (%.1f%%)",
		localVisitors, localPercentage,
		internationalVisitors, internationalPercentage)

	return nil
}

// generateOnlineVisitorsReport generates data for online visitors report
func (s *ReportService) generateOnlineVisitorsReport(report *models.Report, dataOptions []string, startDate, endDate string) (*dto.ExcelReportData, error) {
	reportData := &dto.ExcelReportData{
		ReportTitle: report.Title,
		StartDate:   startDate,
		EndDate:     endDate,
		DataSets:    []dto.ExcelDataSet{},
		Summary:     make(map[string]interface{}),
	}

	for _, option := range dataOptions {
		switch strings.TrimSpace(option) {
		case string(dto.TotalUniqueVisitors):
			if err := s.addTotalUniqueVisitorsData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		case string(dto.PeakTimeAnalysis):
			if err := s.addPeakTimeAnalysisData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		case string(dto.AverageSessionDuration):
			if err := s.addAverageSessionDurationData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		case string(dto.NewVsReturningOnlineVisitors):
			if err := s.addNewVsReturningOnlineVisitorsData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		case string(dto.VisitorsByDevice):
			if err := s.addVisitorsByDeviceData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		case string(dto.PeakDayAnalysis):
			if err := s.addPeakDayAnalysisData(reportData, startDate, endDate); err != nil {
				return nil, err
			}
		}
	}

	return reportData, nil
}

// Online Visitors Analytics Report Methods
func (s *ReportService) addTotalUniqueVisitorsData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.visitorAnalyticsService.GetTotalUniqueVisitors(startDate, endDate)
	if err != nil {
		return err
	}

	summaryData := []dto.OrderedKeyValue{
		{Key: "Date Range", Value: fmt.Sprintf("%s - %s", startDate, endDate)},
		{Key: "Total Unique Visitors", Value: data.SumTotalUniqueVisitors},
	}

	tableHeaders := []string{"Date", "Unique Visitors"}

	// Daily data table
	dailyTableData := make([]map[string]interface{}, 0, len(data.UniqueVisitorsTrend))
	chartData := make([]map[string]interface{}, 0, len(data.UniqueVisitorsTrend))

	for _, daily := range data.UniqueVisitorsTrend {
		dailyTableData = append(dailyTableData, map[string]interface{}{
			"Date":            daily.Date,
			"Unique Visitors": daily.UniqueVisitors,
		})

		chartData = append(chartData, map[string]interface{}{
			"Date":     shortDate(daily.Date),
			"Visitors": daily.UniqueVisitors,
		})
	}

	dataSet := dto.ExcelDataSet{
		Title:        "Total Unique Visitors Analysis",
		Type:         "table",
		SummaryData:  summaryData,
		TableHeaders: tableHeaders,
		TableData:    dailyTableData,
		ChartConfig: &dto.ChartConfig{
			ChartType:  "line",
			XAxis:      "Date",
			YAxis:      "Visitors",
			Data:       chartData,
			SeriesName: "Daily Unique Visitors",
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)
	reportData.Summary["totalUniqueVisitors"] = data.SumTotalUniqueVisitors

	return nil
}

func (s *ReportService) addPeakTimeAnalysisData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.visitorAnalyticsService.GetPeakTimeAnalysis(startDate, endDate)
	if err != nil {
		return err
	}

	summaryData := []dto.OrderedKeyValue{
		{Key: "Date Range", Value: fmt.Sprintf("%s - %s", startDate, endDate)},
		{Key: "Peak Time", Value: data.PeakTime},
	}

	tableHeaders := []string{"Time", "Total Visitors"}

	// Hourly data table
	tableData := make([]map[string]interface{}, 0, len(data.PeakTimeTrend))
	chartData := make([]map[string]interface{}, 0, len(data.PeakTimeTrend))

	for _, hourly := range data.PeakTimeTrend {
		tableData = append(tableData, map[string]interface{}{
			"Time":           hourly.Time,
			"Total Visitors": hourly.TotalVisitors,
		})

		chartData = append(chartData, map[string]interface{}{
			"Time":     hourly.Time,
			"Visitors": hourly.TotalVisitors,
		})
	}

	dataSet := dto.ExcelDataSet{
		Title:        "Peak Time Analysis",
		Type:         "table",
		SummaryData:  summaryData,
		TableHeaders: tableHeaders,
		TableData:    tableData,
		ChartConfig: &dto.ChartConfig{
			ChartType:  "bar",
			XAxis:      "Time",
			YAxis:      "Visitors",
			Data:       chartData,
			SeriesName: "Hourly Visitors",
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)
	reportData.Summary["peakTime"] = data.PeakTime

	return nil
}

func (s *ReportService) addPeakDayAnalysisData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.visitorAnalyticsService.GetPeakDayAnalysis(startDate, endDate)
	if err != nil {
		return err
	}

	summaryData := []dto.OrderedKeyValue{
		{Key: "Date Range", Value: fmt.Sprintf("%s - %s", startDate, endDate)},
		{Key: "Peak Day", Value: data.PeakDay},
	}

	tableHeaders := []string{"Day of Week", "Total Visitors"}

	// Daily data table
	tableData := make([]map[string]interface{}, 0, len(data.PeakDayTrend))
	chartData := make([]map[string]interface{}, 0, len(data.PeakDayTrend))

	for _, daily := range data.PeakDayTrend {
		tableData = append(tableData, map[string]interface{}{
			"Day of Week":    daily.Time, // Using Time field which contains day names
			"Total Visitors": daily.TotalVisitors,
		})

		chartData = append(chartData, map[string]interface{}{
			"Day":      daily.Time,
			"Visitors": daily.TotalVisitors,
		})
	}

	dataSet := dto.ExcelDataSet{
		Title:        "Peak Day Analysis",
		Type:         "table",
		SummaryData:  summaryData,
		TableHeaders: tableHeaders,
		TableData:    tableData,
		ChartConfig: &dto.ChartConfig{
			ChartType:  "bar",
			XAxis:      "Day",
			YAxis:      "Visitors",
			Data:       chartData,
			SeriesName: "Daily Visitors",
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)
	reportData.Summary["peakDay"] = data.PeakDay

	return nil
}

func (s *ReportService) addAverageSessionDurationData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.visitorAnalyticsService.GetAverageSessionDuration(startDate, endDate)
	if err != nil {
		return err
	}

	summaryData := []dto.OrderedKeyValue{
		{Key: "Date Range", Value: fmt.Sprintf("%s - %s", startDate, endDate)},
		{Key: "Overall Average Duration", Value: data.SumAverageDuration},
	}

	tableHeaders := []string{"Date", "Average Duration"}

	// Daily data table
	tableData := make([]map[string]interface{}, 0, len(data.AverageDurationTrend))
	chartData := make([]map[string]interface{}, 0, len(data.AverageDurationTrend))

	for _, daily := range data.AverageDurationTrend {
		tableData = append(tableData, map[string]interface{}{
			"Date":             daily.Date,
			"Average Duration": daily.AverageDuration,
		})

		chartData = append(chartData, map[string]interface{}{
			"Date":     shortDate(daily.Date),
			"Duration": daily.AverageDuration,
		})
	}

	dataSet := dto.ExcelDataSet{
		Title:        "Average Session Duration Analysis",
		Type:         "table",
		SummaryData:  summaryData,
		TableHeaders: tableHeaders,
		TableData:    tableData,
		ChartConfig: &dto.ChartConfig{
			ChartType:  "line",
			XAxis:      "Date",
			YAxis:      "Duration",
			Data:       chartData,
			SeriesName: "Daily Average Duration",
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)
	reportData.Summary["averageDuration"] = data.SumAverageDuration

	return nil
}

func (s *ReportService) addNewVsReturningOnlineVisitorsData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.visitorAnalyticsService.GetNewVsReturningVisitors(startDate, endDate)
	if err != nil {
		return err
	}

	summaryData := []dto.OrderedKeyValue{
		{Key: "Date Range", Value: fmt.Sprintf("%s - %s", startDate, endDate)},
	}

	tableHeaders := []string{"Date", "New Visitors", "Returning Visitors", "Total Visitors"}

	// Daily data table
	tableData := make([]map[string]interface{}, 0, len(data.NewVsReturningTrend))
	chartData := make([]map[string]interface{}, 0, len(data.NewVsReturningTrend))

	for _, daily := range data.NewVsReturningTrend {
		tableData = append(tableData, map[string]interface{}{
			"Date":               daily.Date,
			"New Visitors":       daily.NewVisitors,
			"Returning Visitors": daily.ReturningVisitors,
			"Total Visitors":     daily.TotalVisitors,
		})

		chartData = append(chartData, map[string]interface{}{
			"Date":               shortDate(daily.Date),
			"New Visitors":       daily.NewVisitors,
			"Returning Visitors": daily.ReturningVisitors,
		})
	}

	dataSet := dto.ExcelDataSet{
		Title:        "New vs Returning Online Visitors",
		Type:         "table",
		SummaryData:  summaryData,
		TableHeaders: tableHeaders,
		TableData:    tableData,
		ChartConfig: &dto.ChartConfig{
			ChartType:  "line",
			XAxis:      "Date",
			YAxis:      "Visitors",
			Data:       chartData,
			SeriesName: "New vs Returning Visitors",
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)

	return nil
}

func (s *ReportService) addVisitorsByDeviceData(reportData *dto.ExcelReportData, startDate, endDate string) error {
	data, err := s.visitorAnalyticsService.GetVisitorsByDevice(startDate, endDate)
	if err != nil {
		return err
	}

	tableHeaders := []string{"Device Type", "Total Visitors", "Percentage"}

	// Convert to table data
	tableData := make([]map[string]interface{}, 0, len(data.DeviceTrend))
	chartData := make([]map[string]interface{}, 0)

	for _, device := range data.DeviceTrend {
		tableData = append(tableData, map[string]interface{}{
			"Device Type":    device.Device,
			"Total Visitors": device.TotalVisitors,
			"Percentage":     fmt.Sprintf("%.2f%%", device.Percentage),
		})

		// Only include in chart if there are visitors
		//if device.TotalVisitors > 0 {
		//	chartData = append(chartData, map[string]interface{}{
		//		"Device":   device.Device,
		//		"Visitors": device.TotalVisitors,
		//	})
		//}
	}

	dataSet := dto.ExcelDataSet{
		Title:        "Visitors by Device Type",
		Type:         "table",
		TableHeaders: tableHeaders,
		TableData:    tableData,
		ChartConfig: &dto.ChartConfig{
			ChartType: "pie",
			XAxis:     "Device",
			YAxis:     "Visitors",
			Data:      chartData,
		},
	}

	reportData.DataSets = append(reportData.DataSets, dataSet)

	// Calculate summary breakdown
	var desktopVisitors, mobileVisitors, tabletVisitors, unknownVisitors int
	var desktopPercentage, mobilePercentage, tabletPercentage, unknownPercentage float64

	for _, device := range data.DeviceTrend {
		switch device.Device {
		case "Desktop":
			desktopVisitors = device.TotalVisitors
			desktopPercentage = device.Percentage
		case "Mobile":
			mobileVisitors = device.TotalVisitors
			mobilePercentage = device.Percentage
		case "Tablet":
			tabletVisitors = device.TotalVisitors
			tabletPercentage = device.Percentage
		case "Unknown":
			unknownVisitors = device.TotalVisitors
			unknownPercentage = device.Percentage
		}
	}

	reportData.Summary["visitorsByDevice"] = fmt.Sprintf("Desktop: %d (%.1f%%), Mobile: %d (%.1f%%), Tablet: %d (%.1f%%), Unknown: %d (%.1f%%)",
		desktopVisitors, desktopPercentage,
		mobileVisitors, mobilePercentage,
		tabletVisitors, tabletPercentage,
		unknownVisitors, unknownPercentage)

	return nil
}

func (s *ReportService) saveReportAttachment(report *models.Report, excelFile []byte, startDate, endDate string, mode string, format string) (*models.ReportAttachment, error) {
	// Generate unique filename
	timestamp := time.Now().Format("20060102_150405")
	randomStr := s.generateRandomString(8)

	// Map format to content type and extension
	var contentType, ext string
	switch format {
	case "csv":
		contentType = "text/csv"
		ext = "csv"
	case "pdf":
		contentType = "application/pdf"
		ext = "pdf"
	default:
		contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
		ext = "excel"
	}

	filename := fmt.Sprintf("%s_%s_%s_to_%s_%s.%s",
		strings.ReplaceAll(report.Title, " ", "_"),
		timestamp,
		startDate,
		endDate,
		randomStr,
		ext,
	)

	// Get storage path
	storagePath := os.Getenv("REPORT_STORAGE_PATH")
	if storagePath == "" {
		return nil, fmt.Errorf("REPORT_STORAGE_PATH environment variable not set")
	}

	// Create storage directory if it doesn't exist
	if err := os.MkdirAll(storagePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %v", err)
	}

	// Save file
	filePath := filepath.Join(storagePath, filename)
	if err := os.WriteFile(filePath, excelFile, 0644); err != nil {
		return nil, fmt.Errorf("failed to save excel file: %w", err)
	}

	isEmailSent := false
	if mode == "local_download" {
		isEmailSent = true
	}

	// Create attachment record
	attachment := &models.ReportAttachment{
		ReportId:        report.ReportId,
		Title:           report.Title,
		Type:            report.Type,
		EmailTo:         report.EmailTo,
		AttachmentName:  filename,
		AttachmentPath:  filePath,
		AttachmentSize:  int64(len(excelFile)),
		ContentType:     contentType,
		UniqueExtension: filename,
		IsEmailSent:     isEmailSent,
		GeneratedDate:   time.Now().Format("2006-01-02"),
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	if err := s.reportAttachmentRepo.Create(attachment); err != nil {
		// Clean up file on database error
		os.Remove(filePath)
		return nil, fmt.Errorf("failed to create attachment record: %w", err)
	}

	return attachment, nil
}

func (s *ReportService) generateRandomString(length int) string {
	bytes := make([]byte, length/2)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)[:length]
}

// GetReport retrieves a single report by ID
func (s *ReportService) GetReport(reportId uint) (*dto.ReportResponse, error) {
	report, err := s.reportRepo.FindByID(reportId)
	if err != nil {
		return nil, err
	}
	if report == nil {
		return nil, nil
	}
	return s.convertToReportResponse(report), nil
}

// GetAllReports retrieves all active reports
func (s *ReportService) GetAllReports() ([]dto.ReportResponse, error) {
	reports, err := s.reportRepo.FindActiveReports()
	if err != nil {
		return nil, err
	}

	responses := make([]dto.ReportResponse, len(reports))
	for i, report := range reports {
		responses[i] = *s.convertToReportResponse(&report)
	}
	return responses, nil
}

// GetReportsByType retrieves reports by type
func (s *ReportService) GetReportsByType(reportType string) ([]dto.ReportResponse, error) {
	reports, err := s.reportRepo.FindByType(reportType)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.ReportResponse, len(reports))
	for i, report := range reports {
		responses[i] = *s.convertToReportResponse(&report)
	}
	return responses, nil
}

// GetReportsByFrequency retrieves reports by frequency
func (s *ReportService) GetReportsByFrequency(frequency string) ([]dto.ReportResponse, error) {
	reports, err := s.reportRepo.FindByFrequency(frequency)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.ReportResponse, len(reports))
	for i, report := range reports {
		responses[i] = *s.convertToReportResponse(&report)
	}
	return responses, nil
}

// UpdateReport updates an existing report
func (s *ReportService) UpdateReport(req *dto.UpdateReportRequest) (*dto.ReportResponse, error) {
	report, err := s.reportRepo.FindByID(req.ReportId)
	if err != nil {
		return nil, err
	}
	if report == nil {
		return nil, fmt.Errorf("report not found")
	}

	// Update fields if provided
	if req.Title != nil {
		report.Title = *req.Title
	}
	if req.DataOptions != nil {
		// Validate data options
		if err := s.validateDataOptions(report.Type, req.DataOptions); err != nil {
			return nil, err
		}
		report.DataOptions = strings.Join(req.DataOptions, ";")
	}
	if req.Frequency != nil {
		report.Frequency = *req.Frequency
	}
	if req.EmailTo != nil {
		report.EmailTo = *req.EmailTo
	}
	if req.Desc != nil {
		report.Desc = nullStringFromPtr(req.Desc)
	}
	if req.Format != nil {
		// Validate format
		if err := s.validateFormats(req.Format); err != nil {
			return nil, err
		}
		report.Format = strings.Join(req.Format, ";")
	}

	report.UpdatedAt = time.Now()

	if err := s.reportRepo.Update(report); err != nil {
		return nil, fmt.Errorf("failed to update report: %w", err)
	}

	return s.convertToReportResponse(report), nil
}

// DeleteReport soft deletes a report
func (s *ReportService) DeleteReport(reportId uint) error {
	return s.reportRepo.SoftDelete(reportId)
}

// GetReportAttachment retrieves a single attachment
func (s *ReportService) GetReportAttachment(attachmentId uint) (*models.ReportAttachment, error) {
	return s.reportAttachmentRepo.FindByID(attachmentId)
}

// GetReportAttachments retrieves all attachments for a report
func (s *ReportService) GetReportAttachments(reportId uint) ([]dto.ReportAttachmentResponse, error) {
	attachments, err := s.reportAttachmentRepo.FindByReportID(reportId)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.ReportAttachmentResponse, len(attachments))
	for i, att := range attachments {
		responses[i] = dto.ReportAttachmentResponse{
			ReportAttachmentId: att.ReportAttachmentId,
			Title:              att.Title,
			Type:               att.Type,
			EmailTo:            att.EmailTo,
			AttachmentName:     att.AttachmentName,
			AttachmentPath:     att.AttachmentPath,
			AttachmentSize:     att.AttachmentSize,
			ContentType:        att.ContentType,
			GeneratedDate:      att.GeneratedDate,
			CreatedAt:          att.CreatedAt,
		}
	}
	return responses, nil
}

// GetReportAttachments retrieves all attachments for all reports
func (s *ReportService) GetAllReportAttachments() ([]dto.ReportAttachmentResponse, error) {
	attachments, err := s.reportAttachmentRepo.FindAll()
	if err != nil {
		return nil, err
	}

	responses := make([]dto.ReportAttachmentResponse, len(attachments))
	for i, att := range attachments {
		responses[i] = dto.ReportAttachmentResponse{
			ReportAttachmentId: att.ReportAttachmentId,
			Title:              att.Title,
			Type:               att.Type,
			EmailTo:            att.EmailTo,
			AttachmentName:     att.AttachmentName,
			AttachmentPath:     att.AttachmentPath,
			AttachmentSize:     att.AttachmentSize,
			ContentType:        att.ContentType,
			GeneratedDate:      att.GeneratedDate,
			CreatedAt:          att.CreatedAt,
		}
	}
	return responses, nil
}

// DeleteReportAttachment hard deletes a report attachment and removes the physical file
func (s *ReportService) DeleteReportAttachment(reportAttachmentId uint) error {
	// First, get the attachment to retrieve the file path
	attachment, err := s.reportAttachmentRepo.FindByID(reportAttachmentId)
	if err != nil {
		return fmt.Errorf("failed to find attachment: %w", err)
	}
	if attachment == nil {
		return fmt.Errorf("attachment not found")
	}

	// Delete the physical file from storage
	if attachment.AttachmentPath != "" {
		// Check if file exists before attempting to delete
		if _, err := os.Stat(attachment.AttachmentPath); err == nil {
			// File exists, delete it
			if err := os.Remove(attachment.AttachmentPath); err != nil {
				log.Printf("Warning: Failed to delete physical file %s: %v", attachment.AttachmentPath, err)
				// Don't return error here - we still want to delete the database record
			} else {
				log.Printf("Successfully deleted physical file: %s", attachment.AttachmentPath)
			}
		} else if os.IsNotExist(err) {
			log.Printf("Physical file already doesn't exist: %s", attachment.AttachmentPath)
			// File doesn't exist, which is fine for our purposes
		} else {
			log.Printf("Warning: Error checking file existence %s: %v", attachment.AttachmentPath, err)
			// Continue with database deletion even if we can't check file status
		}
	}

	// Delete the database record
	err = s.reportAttachmentRepo.Delete(reportAttachmentId)
	if err != nil {
		return fmt.Errorf("failed to delete attachment record: %w", err)
	}

	log.Printf("Successfully deleted report attachment %d and its physical file", reportAttachmentId)
	return nil
}

func (s *ReportService) convertToReportResponse(report *models.Report) *dto.ReportResponse {
	dataOptions := strings.Split(report.DataOptions, ";")
	format := strings.Split(report.Format, ";")

	attachments := make([]dto.ReportAttachmentResponse, len(report.ReportAttachments))
	for i, att := range report.ReportAttachments {
		attachments[i] = dto.ReportAttachmentResponse{
			ReportAttachmentId: att.ReportAttachmentId,
			Title:              att.Title,
			Type:               att.Type,
			EmailTo:            att.EmailTo,
			AttachmentName:     att.AttachmentName,
			AttachmentPath:     att.AttachmentPath,
			AttachmentSize:     att.AttachmentSize,
			ContentType:        att.ContentType,
			GeneratedDate:      att.GeneratedDate,
			CreatedAt:          att.CreatedAt,
		}
	}

	return &dto.ReportResponse{
		ReportId:          report.ReportId,
		Title:             report.Title,
		Type:              report.Type,
		DataOptions:       dataOptions,
		Frequency:         report.Frequency,
		EmailTo:           report.EmailTo,
		Desc:              nullStringToPtr(report.Desc),
		Format:            format,
		IsDeleted:         report.IsDeleted,
		LastDateSeen:      nullStringToPtr(report.LastDateSent),
		CreatedAt:         report.CreatedAt,
		UpdatedAt:         report.UpdatedAt,
		ReportAttachments: attachments,
	}
}
