// File: j-ticketing/internal/core/services/excel_service.go
package service

import (
	"fmt"
	dto "j-ticketing/internal/core/dto/report"
	util "j-ticketing/pkg/utils"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// ExcelService handles Excel file generation
type ExcelService struct{}

// NewExcelService creates a new Excel service
func NewExcelService() *ExcelService {
	return &ExcelService{}
}

// GenerateExcelReport generates an Excel file from report data
func (s *ExcelService) GenerateExcelReport(reportData *dto.ExcelReportData, belowTable bool) ([]byte, error) {
	f := excelize.NewFile()

	if err := f.SetDefaultFont("Liberation Sans"); err != nil {
		log.Printf("Warning: Failed to set default font: %v", err)
	}

	defaultFont, err := f.GetDefaultFont()
	log.Printf("Excelize default font: %s", defaultFont)

	defer f.Close()

	// Create overview sheet
	if err := s.createOverviewSheet(f, reportData); err != nil {
		return nil, fmt.Errorf("failed to create overview sheet: %w", err)
	}

	for i, dataSet := range reportData.DataSets {
		// Create a more concise sheet name
		baseName := s.sanitizeSheetName(dataSet.Title)
		sheetName := fmt.Sprintf("Data_%d_%s", i+1, baseName)

		// Double-check length after adding prefix
		if len(sheetName) > 31 {
			// If still too long, use a shorter format
			shortName := s.createShortSheetName(dataSet.Title, i+1)
			sheetName = shortName
		}

		if err := s.createDataSheet(f, sheetName, &dataSet, belowTable); err != nil {
			return nil, fmt.Errorf("failed to create data sheet %s: %w", sheetName, err)
		}
	}

	// Delete the default Sheet1 if it exists and is empty
	if sheetIndex, err := f.GetSheetIndex("Sheet1"); err == nil && sheetIndex >= 0 {
		if err := f.DeleteSheet("Sheet1"); err != nil {
			// Log but don't fail if we can't delete the default sheet
		}
	}

	// Save to buffer
	buffer, err := f.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("failed to write excel to buffer: %w", err)
	}

	return buffer.Bytes(), nil
}

// createOverviewSheet creates the overview/summary sheet
func (s *ExcelService) createOverviewSheet(f *excelize.File, reportData *dto.ExcelReportData) error {
	sheetName := "Overview"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		return err
	}
	f.SetActiveSheet(index)

	//// Set landscape orientation for better table readability
	//landscape := "landscape"
	//err = f.SetPageLayout(sheetName, &excelize.PageLayoutOptions{
	//	Orientation: &landscape,
	//})
	//if err != nil {
	//	return err
	//}
	//
	//err = f.SetPageMargins(sheetName, &excelize.PageLayoutMarginsOptions{
	//	Top:    util.Float64Ptr(0.25),
	//	Bottom: util.Float64Ptr(0.25),
	//	Left:   util.Float64Ptr(0.25),
	//	Right:  util.Float64Ptr(0.25),
	//	Header: util.Float64Ptr(0),
	//	Footer: util.Float64Ptr(0),
	//})
	//if err != nil {
	//	return err
	//}

	// Title and header styling
	titleStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 16, Color: "#1f4e79", Family: "Liberation Sans"},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 12, Color: "#ffffff", Family: "Liberation Sans"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#4472c4"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "#000000", Style: 1},
			{Type: "top", Color: "#000000", Style: 1},
			{Type: "bottom", Color: "#000000", Style: 1},
			{Type: "right", Color: "#000000", Style: 1},
		},
	})

	dataStyle, _ := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: "#000000", Style: 1},
			{Type: "top", Color: "#000000", Style: 1},
			{Type: "bottom", Color: "#000000", Style: 1},
			{Type: "right", Color: "#000000", Style: 1},
		},
	})

	// Set title
	f.SetCellValue(sheetName, "A1", reportData.ReportTitle)
	f.SetCellStyle(sheetName, "A1", "A1", titleStyle)
	f.MergeCell(sheetName, "A1", "B1")

	// Report info
	row := 3
	f.SetCellValue(sheetName, "A"+strconv.Itoa(row), "Report Information")
	f.SetCellStyle(sheetName, "A"+strconv.Itoa(row), "B"+strconv.Itoa(row), headerStyle)
	f.MergeCell(sheetName, "A"+strconv.Itoa(row), "B"+strconv.Itoa(row))

	row++
	f.SetCellValue(sheetName, "A"+strconv.Itoa(row), "Start Date:")
	f.SetCellValue(sheetName, "B"+strconv.Itoa(row), reportData.StartDate)
	f.SetCellStyle(sheetName, "A"+strconv.Itoa(row), "B"+strconv.Itoa(row), dataStyle)

	row++
	f.SetCellValue(sheetName, "A"+strconv.Itoa(row), "End Date:")
	f.SetCellValue(sheetName, "B"+strconv.Itoa(row), reportData.EndDate)
	f.SetCellStyle(sheetName, "A"+strconv.Itoa(row), "B"+strconv.Itoa(row), dataStyle)

	row++
	f.SetCellValue(sheetName, "A"+strconv.Itoa(row), "Generated At:")
	f.SetCellValue(sheetName, "B"+strconv.Itoa(row), time.Now().Format("2006-01-02 15:04:05"))
	f.SetCellStyle(sheetName, "A"+strconv.Itoa(row), "B"+strconv.Itoa(row), dataStyle)

	//// Summary section
	//if len(reportData.Summary) > 0 {
	//	row += 2
	//	f.SetCellValue(sheetName, "A"+strconv.Itoa(row), "Summary")
	//	f.SetCellStyle(sheetName, "A"+strconv.Itoa(row), "B"+strconv.Itoa(row), headerStyle)
	//	f.MergeCell(sheetName, "A"+strconv.Itoa(row), "B"+strconv.Itoa(row))
	//
	//	for key, value := range reportData.Summary {
	//		row++
	//		f.SetCellValue(sheetName, "A"+strconv.Itoa(row), key+":")
	//		f.SetCellValue(sheetName, "B"+strconv.Itoa(row), value)
	//		f.SetCellStyle(sheetName, "A"+strconv.Itoa(row), "B"+strconv.Itoa(row), dataStyle)
	//	}
	//}

	// Data sheets index
	if len(reportData.DataSets) > 0 {
		row += 2
		f.SetCellValue(sheetName, "A"+strconv.Itoa(row), "Data Sheets")
		f.SetCellStyle(sheetName, "A"+strconv.Itoa(row), "B"+strconv.Itoa(row), headerStyle)
		f.MergeCell(sheetName, "A"+strconv.Itoa(row), "B"+strconv.Itoa(row))

		for i, dataSet := range reportData.DataSets {
			row++
			f.SetCellValue(sheetName, "A"+strconv.Itoa(row), fmt.Sprintf("Sheet %d:", i+1))
			f.SetCellValue(sheetName, "B"+strconv.Itoa(row), dataSet.Title)
			f.SetCellStyle(sheetName, "A"+strconv.Itoa(row), "B"+strconv.Itoa(row), dataStyle)
		}
	}

	// Auto-fit columns
	f.SetColWidth(sheetName, "A", "A", 20)
	f.SetColWidth(sheetName, "B", "B", 40)

	return nil
}

// createDataSheet creates a sheet for each dataset
func (s *ExcelService) createDataSheet(f *excelize.File, sheetName string, dataSet *dto.ExcelDataSet, belowTable bool) error {
	_, err := f.NewSheet(sheetName)
	if err != nil {
		return err
	}

	landscape := "landscape"
	pageSize := 9
	err = f.SetPageLayout(sheetName, &excelize.PageLayoutOptions{
		Orientation: &landscape,
		Size:        &pageSize,
	})
	if err != nil {
		return err
	}

	err = f.SetPageMargins(sheetName, &excelize.PageLayoutMarginsOptions{
		Top:    util.Float64Ptr(0.25),
		Bottom: util.Float64Ptr(0.25),
		Left:   util.Float64Ptr(0.25),
		Right:  util.Float64Ptr(0.25),
		Header: util.Float64Ptr(0),
		Footer: util.Float64Ptr(0),
	})
	if err != nil {
		return err
	}

	titleStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 14, Color: "#1f4e79", Family: "Liberation Sans"},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "#ffffff", Family: "Liberation Sans"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#4472c4"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: "#000000", Style: 1},
			{Type: "top", Color: "#000000", Style: 1},
			{Type: "bottom", Color: "#000000", Style: 1},
			{Type: "right", Color: "#000000", Style: 1},
		},
	})

	dataStyle, _ := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: "#000000", Style: 1},
			{Type: "top", Color: "#000000", Style: 1},
			{Type: "bottom", Color: "#000000", Style: 1},
			{Type: "right", Color: "#000000", Style: 1},
		},
	})

	f.SetCellValue(sheetName, "A1", dataSet.Title)
	f.SetCellStyle(sheetName, "A1", "A1", titleStyle)
	f.MergeCell(sheetName, "A1", "C1")

	currentRow := 3

	if len(dataSet.SummaryData) > 0 {
		for _, item := range dataSet.SummaryData {
			if err := f.SetCellValue(sheetName, fmt.Sprintf("A%d", currentRow), item.Key); err != nil {
				return fmt.Errorf("failed to set key in A%d: %w", currentRow, err)
			}
			if err := f.SetCellValue(sheetName, fmt.Sprintf("C%d", currentRow), item.Value); err != nil {
				return fmt.Errorf("failed to set value in C%d: %w", currentRow, err)
			}
			currentRow++
		}
		currentRow += 2
	}

	chartLabelCol := "" // will be set if we write hidden chart data

	if len(dataSet.TableData) > 0 {
		headers := dataSet.TableHeaders
		if len(headers) == 0 {
			for key := range dataSet.TableData[0] {
				headers = append(headers, key)
			}
		}

		row := currentRow

		for i, header := range headers {
			col := s.indexToColumn(i)
			f.SetCellValue(sheetName, col+strconv.Itoa(row), header)
			f.SetCellStyle(sheetName, col+strconv.Itoa(row), col+strconv.Itoa(row), headerStyle)
		}

		for _, rowData := range dataSet.TableData {
			row++
			for i, header := range headers {
				col := s.indexToColumn(i)
				value := rowData[header]
				f.SetCellValue(sheetName, col+strconv.Itoa(row), value)
				f.SetCellStyle(sheetName, col+strconv.Itoa(row), col+strconv.Itoa(row), dataStyle)
			}
		}

		// Write hidden chart data columns (shortened labels + values)
		// These sit 2 columns to the right of the table, hidden from view
		if dataSet.ChartConfig != nil && len(dataSet.ChartConfig.Data) > 0 {
			xKey := dataSet.ChartConfig.XAxis
			yKey := dataSet.ChartConfig.YAxis

			// Hidden columns start 2 after the last table column
			hiddenLabelColIdx := len(headers) + 2
			hiddenValueColIdx := len(headers) + 3
			hiddenLabelCol := s.indexToColumn(hiddenLabelColIdx)
			hiddenValueCol := s.indexToColumn(hiddenValueColIdx)
			chartLabelCol = hiddenLabelCol

			// Write header row for hidden cols (needed for series Name reference)
			f.SetCellValue(sheetName, fmt.Sprintf("%s%d", hiddenLabelCol, currentRow), xKey)
			f.SetCellValue(sheetName, fmt.Sprintf("%s%d", hiddenValueCol, currentRow), yKey)

			// Write data rows
			for i, chartRow := range dataSet.ChartConfig.Data {
				labelCell := fmt.Sprintf("%s%d", hiddenLabelCol, currentRow+1+i)
				valueCell := fmt.Sprintf("%s%d", hiddenValueCol, currentRow+1+i)
				f.SetCellValue(sheetName, labelCell, chartRow[xKey])
				f.SetCellValue(sheetName, valueCell, chartRow[yKey])
			}

			// Hide the columns so they don't show in xlsx view
			f.SetColVisible(sheetName, hiddenLabelCol, false)
			f.SetColVisible(sheetName, hiddenValueCol, false)
		}

		if dataSet.ChartConfig != nil {
			if err := s.addChartToSheet(f, sheetName, dataSet.ChartConfig, len(dataSet.TableData), currentRow, len(dataSet.TableHeaders), belowTable, chartLabelCol); err != nil {
				fmt.Printf("Warning: Failed to add chart to sheet %s: %v\n", sheetName, err)
			}
		}
	}

	// Auto-fit columns (only visible table columns)
	if len(dataSet.TableHeaders) > 0 {
		for i, header := range dataSet.TableHeaders {
			col := s.indexToColumn(i)
			maxLen := len(header)
			for _, row := range dataSet.TableData {
				val := fmt.Sprintf("%v", row[header])
				if len(val) > maxLen {
					maxLen = len(val)
				}
			}
			colWidth := float64(maxLen) + 4
			if colWidth < 12 {
				colWidth = 12
			}
			if colWidth > 50 {
				colWidth = 50
			}
			f.SetColWidth(sheetName, col, col, colWidth)
		}
	}

	return nil
}

// addChartToSheet adds a chart to the specified sheet
func (s *ExcelService) addChartToSheet(f *excelize.File, sheetName string, chartConfig *dto.ChartConfig, dataRows, startRow, tableHeadersLen int, belowTable bool, chartLabelCol string) error {
	var chartType excelize.ChartType
	switch chartConfig.ChartType {
	case "bar":
		chartType = excelize.Col
	case "pie":
		chartType = excelize.Pie
	case "line":
		chartType = excelize.Line
	default:
		chartType = excelize.Col
	}

	var series []excelize.ChartSeries

	// Determine which columns to use for categories and values
	// If chartLabelCol is set, use hidden columns (shortened dates)
	// Otherwise fall back to main table columns A and B
	labelCol := "A"
	valueCol := "B"
	if chartLabelCol != "" {
		labelCol = chartLabelCol
		valueCol = s.indexToColumn(s.columnLetterToIndex(chartLabelCol) + 1)
	}

	if chartConfig.ChartType == "line" && strings.Contains(strings.ToLower(chartConfig.SeriesName), "new vs returning") {
		// Multi-series: New vs Returning — value cols are B and C of hidden range
		returningCol := s.indexToColumn(s.columnLetterToIndex(valueCol) + 1)
		series = []excelize.ChartSeries{
			{
				Name:       "New",
				Categories: fmt.Sprintf("%s!$%s$%d:$%s$%d", sheetName, labelCol, startRow+1, labelCol, startRow+dataRows),
				Values:     fmt.Sprintf("%s!$%s$%d:$%s$%d", sheetName, valueCol, startRow+1, valueCol, startRow+dataRows),
			},
			{
				Name:       "Returning",
				Categories: fmt.Sprintf("%s!$%s$%d:$%s$%d", sheetName, labelCol, startRow+1, labelCol, startRow+dataRows),
				Values:     fmt.Sprintf("%s!$%s$%d:$%s$%d", sheetName, returningCol, startRow+1, returningCol, startRow+dataRows),
			},
		}
	} else {
		series = []excelize.ChartSeries{
			{
				Name:       chartConfig.SeriesName,
				Categories: fmt.Sprintf("%s!$%s$%d:$%s$%d", sheetName, labelCol, startRow+1, labelCol, startRow+dataRows),
				Values:     fmt.Sprintf("%s!$%s$%d:$%s$%d", sheetName, valueCol, startRow+1, valueCol, startRow+dataRows),
			},
		}
	}

	// Calculate dynamic height based on table
	// Table structure: 1 title row + 1 empty row + 1 header row + dataRows
	totalTableRows := 1 + 1 + 1 + dataRows // 3 + dataRows

	//// Excel row height is typically 15 pixels per row
	//// Add some padding for a nice look
	//dynamicHeight := (totalTableRows * 15) + 20 // 20px padding
	//
	//// Set minimum and maximum bounds
	//minHeight := 200
	//maxHeight := 400
	//if dynamicHeight < minHeight {
	//	dynamicHeight = minHeight
	//}
	//if dynamicHeight > maxHeight {
	//	dynamicHeight = maxHeight
	//}
	//
	//// Set default dimensions
	////width := 480            // Excel default width
	//height := dynamicHeight // Use calculated height
	//width := height * 2
	//
	//// Override with ChartConfig values if provided
	//if chartConfig.Width > 0 {
	//	width = chartConfig.Width
	//}
	//if chartConfig.Height > 0 {
	//	height = chartConfig.Height // Manual override takes precedence
	//}

	var width, height int
	if belowTable {
		switch chartConfig.ChartType {
		case "line":
			width = 750
			height = 400
		case "bar":
			if len(chartConfig.Data) > 10 {
				width = 750
				height = 400
			} else {
				width = 350
				height = 220
			}
		case "pie":
			width = 300
			height = 300
		default:
			width = 400
			height = 250
		}
	} else {
		// existing dynamic calculation
		dynamicHeight := (totalTableRows * 15) + 20
		minHeight := 200
		maxHeight := 400
		if dynamicHeight < minHeight {
			dynamicHeight = minHeight
		}
		if dynamicHeight > maxHeight {
			dynamicHeight = maxHeight
		}
		height = dynamicHeight
		width = height * 2
	}

	// Manual override still takes precedence
	if chartConfig.Width > 0 {
		width = chartConfig.Width
	}
	if chartConfig.Height > 0 {
		height = chartConfig.Height
	}

	chart := &excelize.Chart{
		Type:   chartType,
		Series: series,
		XAxis: excelize.ChartAxis{
			Font: excelize.Font{
				Color:  "#000000",
				Family: "Liberation Sans",
				Size:   9,
			},
		},
		YAxis: excelize.ChartAxis{
			Font: excelize.Font{
				Color:  "#000000",
				Family: "Liberation Sans",
				Size:   9,
			},
		},
		PlotArea: excelize.ChartPlotArea{
			ShowCatName:     false,
			ShowLeaderLines: false,
			ShowPercent:     chartConfig.ChartType == "pie",
			ShowSerName:     false,
			ShowVal:         true,
		},
		ShowBlanksAs: "zero",
		Dimension: excelize.ChartDimension{
			Width:  uint(width),
			Height: uint(height), // Dynamic height
		},
	}

	// Only add legend for charts that need it
	if chartConfig.ChartType == "pie" || strings.Contains(strings.ToLower(chartConfig.SeriesName), "new vs returning") {
		chart.Legend = excelize.ChartLegend{
			Position:      "bottom",
			ShowLegendKey: false,
		}
	} else {
		chart.Legend = excelize.ChartLegend{
			Position:      "none",
			ShowLegendKey: false,
		}
	}

	// Place chart based on belowTable flag
	var cell string
	if belowTable {
		chartRow := startRow + 1 + dataRows + 2

		// Insert manual page break before the chart row
		if err := f.InsertPageBreak(sheetName, fmt.Sprintf("A%d", chartRow)); err != nil {
			log.Printf("Warning: Failed to insert page break: %v", err)
		}

		cell = fmt.Sprintf("A%d", chartRow)
	} else {
		chartColumn := s.getColumn("A", tableHeadersLen+1)
		cell = fmt.Sprintf("%s%d", chartColumn, startRow)
	}

	if err := f.AddChart(sheetName, cell, chart); err != nil {
		return err
	}

	return nil
}

// Helper functions
func (s *ExcelService) indexToColumn(index int) string {
	column := ""
	for index >= 0 {
		column = string(rune('A'+index%26)) + column
		index = index/26 - 1
	}
	return column
}

func (s *ExcelService) createShortSheetName(title string, index int) string {
	// Create abbreviations for common report titles
	abbreviations := map[string]string{
		"Total Onsite Visitors":     "Total_Visitors",
		"New vs Returning Visitors": "New_vs_Return",
		"Average Peak Day Analysis": "Peak_Day_Analysis",
		"Visitors by Attraction":    "By_Attraction",
		"Visitors by Age Group":     "By_Age_Group",
		"Visitors by Nationality":   "By_Nationality",
		"New Vs Returning Visitors": "New_vs_Return",
		"Visitors By Attraction":    "By_Attraction",
		"Visitors By Age Group":     "By_Age_Group",
		"Visitors By Nationality":   "By_Nationality",
	}

	// Check if we have a specific abbreviation
	if abbrev, exists := abbreviations[title]; exists {
		sheetName := fmt.Sprintf("D%d_%s", index, abbrev)
		if len(sheetName) <= 31 {
			return sheetName
		}
	}

	// Fallback: create a very short name
	sanitized := s.sanitizeSheetName(title)
	maxTitleLength := 31 - len(fmt.Sprintf("D%d_", index))

	if len(sanitized) > maxTitleLength {
		sanitized = sanitized[:maxTitleLength]
		sanitized = strings.TrimRight(sanitized, "_")
	}

	return fmt.Sprintf("D%d_%s", index, sanitized)
}

func (s *ExcelService) sanitizeSheetName(name string) string {
	// Excel sheet names can't contain certain characters
	invalidChars := []string{"\\", "/", "*", "?", ":", "[", "]"}
	result := name
	for _, invalidChar := range invalidChars {
		result = strings.ReplaceAll(result, invalidChar, "_")
	}

	// Remove common words to shorten the name
	commonWords := []string{" vs ", " and ", " by ", " for ", " the ", " of ", " in ", " on ", " at "}
	for _, word := range commonWords {
		result = strings.ReplaceAll(result, word, "_")
	}

	// Replace multiple spaces/underscores with single underscore
	for strings.Contains(result, "  ") {
		result = strings.ReplaceAll(result, "  ", " ")
	}
	for strings.Contains(result, "__") {
		result = strings.ReplaceAll(result, "__", "_")
	}
	result = strings.ReplaceAll(result, " ", "_")

	// Trim underscores from start and end
	result = strings.Trim(result, "_")

	// Limit length to 31 characters (Excel limit)
	if len(result) > 31 {
		result = result[:31]
		// Remove trailing underscore if present after truncation
		result = strings.TrimRight(result, "_")
	}

	// Ensure we have a valid name (not empty)
	if result == "" {
		result = "Sheet"
	}

	return result
}

func (s *ExcelService) hasChartData(reportData *dto.ExcelReportData) bool {
	for _, dataSet := range reportData.DataSets {
		if dataSet.ChartConfig != nil {
			return true
		}
	}
	return false
}

func (s *ExcelService) indexToColumnLetter(index int) string {
	result := ""
	for index >= 0 {
		result = string(rune('A'+index%26)) + result
		index = index/26 - 1
	}
	return result
}

func (s *ExcelService) addToColumn(baseColumn string, offset int) string {
	// Convert base column to index
	baseIndex := s.columnLetterToIndex(baseColumn)
	// Add offset
	newIndex := baseIndex + offset
	// Convert back to letter
	return s.indexToColumnLetter(newIndex)
}

func (s *ExcelService) columnLetterToIndex(column string) int {
	result := 0
	for _, char := range column {
		result = result*26 + int(char-'A'+1)
	}
	return result - 1
}

func (s *ExcelService) getColumn(startColumn string, offset int) string {
	// Method 1: If you know startColumn is always single letter
	if len(startColumn) == 1 {
		baseIndex := int(startColumn[0] - 'A')
		newIndex := baseIndex + offset
		return string(rune('A' + newIndex))
	}

	// Method 2: For multi-letter columns, use the helper functions
	return s.addToColumn(startColumn, offset)
}

func (s *ReportService) convertExcelToPDF(excelBytes []byte, title string) ([]byte, error) {
	tmpDir := filepath.Join(os.TempDir(), fmt.Sprintf("libreoffice_%s", s.generateRandomString(8)))
	if err := os.MkdirAll(tmpDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir) // profile dir gets cleaned up automatically

	safeTitle := strings.ReplaceAll(title, " ", "_")
	safeTitle = strings.ReplaceAll(safeTitle, "/", "_")
	safeTitle = strings.ReplaceAll(safeTitle, "\\", "_")

	tmpXlsxPath := filepath.Join(tmpDir, fmt.Sprintf("%s.xlsx", safeTitle))
	if err := os.WriteFile(tmpXlsxPath, excelBytes, 0644); err != nil {
		return nil, fmt.Errorf("failed to write temp excel file: %w", err)
	}

	log.Printf("Temp xlsx path: %s", tmpXlsxPath)
	log.Printf("Temp output dir: %s", tmpDir)

	libreOfficePath := os.Getenv("LIBREOFFICE_PATH")
	userProfileDir := "file:///" + filepath.ToSlash(filepath.Join(tmpDir, "libreoffice_profile"))
	if libreOfficePath == "" {
		libreOfficePath = "libreoffice"
		// Give LibreOffice its own isolated profile dir per conversion.
		// This prevents lock file conflicts on concurrent runs and fixes
		// "source file could not be loaded" in containerized environments.
		userProfileDir = fmt.Sprintf("file://%s/libreoffice_profile", tmpDir)
	}
	log.Printf("User profile dir: %s", userProfileDir)

	cmd := exec.Command(libreOfficePath,
		"--headless",
		"--norestore",
		"--nofirststartwizard",
		fmt.Sprintf("-env:UserInstallation=%s", userProfileDir),
		"--convert-to", "pdf:calc_pdf_Export:EmbedStandardFonts=true",
		"--outdir", tmpDir,
		tmpXlsxPath,
	)

	cmd.Env = os.Environ()

	output, err := cmd.CombinedOutput()
	log.Printf("LibreOffice output: %s", string(output))
	if err != nil {
		return nil, fmt.Errorf("LibreOffice conversion failed: %w, output: %s", err, string(output))
	}

	pdfPath := filepath.Join(tmpDir, fmt.Sprintf("%s.pdf", safeTitle))
	pdfBytes, err := os.ReadFile(pdfPath)
	if err != nil {
		files, _ := os.ReadDir(tmpDir)
		fileNames := make([]string, 0, len(files))
		for _, f := range files {
			fileNames = append(fileNames, f.Name())
		}
		return nil, fmt.Errorf("failed to read converted pdf, files in tmpDir: %v, error: %w", fileNames, err)
	}

	log.Printf("Successfully converted excel to PDF: %s", pdfPath)
	return pdfBytes, nil
}

func (s *ReportService) convertExcelToCSV(reportData *dto.ExcelReportData) ([]byte, error) {
	var sb strings.Builder

	// Write report header info
	sb.WriteString(fmt.Sprintf("Report Title,%s\n", reportData.ReportTitle))
	sb.WriteString(fmt.Sprintf("Start Date,%s\n", reportData.StartDate))
	sb.WriteString(fmt.Sprintf("End Date,%s\n", reportData.EndDate))
	sb.WriteString(fmt.Sprintf("Generated At,%s\n", time.Now().Format("2006-01-02 15:04:05")))
	sb.WriteString("\n")

	// Write each dataset
	for _, dataSet := range reportData.DataSets {
		// Dataset title
		sb.WriteString(fmt.Sprintf("%s\n", dataSet.Title))

		// Write summary data if present
		if len(dataSet.SummaryData) > 0 {
			for _, item := range dataSet.SummaryData {
				sb.WriteString(fmt.Sprintf("%s,%v\n", item.Key, item.Value))
			}
			sb.WriteString("\n")
		}

		// Write table headers
		if len(dataSet.TableHeaders) > 0 {
			sb.WriteString(strings.Join(dataSet.TableHeaders, ",") + "\n")
		}

		// Write table rows in correct column order
		for _, row := range dataSet.TableData {
			values := make([]string, len(dataSet.TableHeaders))
			for i, header := range dataSet.TableHeaders {
				val := row[header]
				if val == nil {
					values[i] = ""
				} else {
					// Wrap in quotes if value contains a comma
					strVal := fmt.Sprintf("%v", val)
					if strings.Contains(strVal, ",") {
						strVal = fmt.Sprintf("\"%s\"", strVal)
					}
					values[i] = strVal
				}
			}
			sb.WriteString(strings.Join(values, ",") + "\n")
		}

		sb.WriteString("\n") // spacing between datasets
	}

	return []byte(sb.String()), nil
}
