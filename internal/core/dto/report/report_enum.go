// File: j-ticketing/internal/core/dto/report/report_enum.go
package report

// DataOption represents a report data option with both value and display label
type DataOption struct {
	Value string `json:"value"` // API value used internally
	Label string `json:"label"` // Human-readable label for frontend
}

// ================================
// ONSITE VISITORS DATA OPTIONS
// ================================

// OnsiteVisitors data options enum
type OnsiteVisitorsDataOption string

const (
	TotalOnsiteVisitors    OnsiteVisitorsDataOption = "total_onsite_visitors"
	NewVsReturningVisitors OnsiteVisitorsDataOption = "new_vs_returning_visitors"
	AveragePeakDayAnalysis OnsiteVisitorsDataOption = "average_peak_day_analysis"
	VisitorsByAttraction   OnsiteVisitorsDataOption = "visitors_by_attraction"
	VisitorsByAgeGroup     OnsiteVisitorsDataOption = "visitors_by_age_group"
	VisitorsByNationality  OnsiteVisitorsDataOption = "visitors_by_nationality"
)

// GetLabel returns the human-readable label for the onsite visitors data option
func (o OnsiteVisitorsDataOption) GetLabel() string {
	switch o {
	case TotalOnsiteVisitors:
		return "Total Onsite Visitors"
	case NewVsReturningVisitors:
		return "New vs Returning Visitors"
	case AveragePeakDayAnalysis:
		return "Average Peak Day Analysis"
	case VisitorsByAttraction:
		return "Visitors by Attraction"
	case VisitorsByAgeGroup:
		return "Visitors by Age Group"
	case VisitorsByNationality:
		return "Visitors by Nationality"
	default:
		return string(o)
	}
}

// ValidOnsiteVisitorsDataOptions returns all valid options for onsite_visitors type (backward compatibility)
func ValidOnsiteVisitorsDataOptions() []string {
	return []string{
		string(TotalOnsiteVisitors),
		string(NewVsReturningVisitors),
		string(AveragePeakDayAnalysis),
		string(VisitorsByAttraction),
		string(VisitorsByAgeGroup),
		string(VisitorsByNationality),
	}
}

// ValidOnsiteVisitorsDataOptionsWithLabels returns all valid options with their labels for frontend
func ValidOnsiteVisitorsDataOptionsWithLabels() []DataOption {
	options := []OnsiteVisitorsDataOption{
		TotalOnsiteVisitors,
		NewVsReturningVisitors,
		AveragePeakDayAnalysis,
		VisitorsByAttraction,
		VisitorsByAgeGroup,
		VisitorsByNationality,
	}

	result := make([]DataOption, len(options))
	for i, option := range options {
		result[i] = DataOption{
			Value: string(option),
			Label: option.GetLabel(),
		}
	}
	return result
}

// ================================
// SALES DATA OPTIONS
// ================================

// Sales data options enum
type SalesDataOption string

const (
	Sales                SalesDataOption = "sales"
	Orders               SalesDataOption = "orders"
	AverageOrderValue    SalesDataOption = "average_order_value"
	TopSalesProduct      SalesDataOption = "top_sales_product"
	SalesByAttraction    SalesDataOption = "sales_by_attraction"
	SalesByProduct       SalesDataOption = "sales_by_product"
	SalesByAgeGroup      SalesDataOption = "sales_by_age_group"
	SalesByPaymentMethod SalesDataOption = "sales_by_payment_method"
	SalesByNationality   SalesDataOption = "sales_by_nationality"
)

// GetLabel returns the human-readable label for the sales data option
func (s SalesDataOption) GetLabel() string {
	switch s {
	case Sales:
		return "Total Sales Revenue"
	case Orders:
		return "Order Statistics"
	case AverageOrderValue:
		return "Average Order Value"
	case TopSalesProduct:
		return "Top Selling Products"
	case SalesByAttraction:
		return "Sales by Attraction"
	case SalesByProduct:
		return "Sales by Product"
	case SalesByAgeGroup:
		return "Sales by Age Group"
	case SalesByPaymentMethod:
		return "Sales by Payment Method"
	case SalesByNationality:
		return "Sales by Nationality"
	default:
		return string(s)
	}
}

// ValidSalesDataOptions returns all valid options for sales type (backward compatibility)
func ValidSalesDataOptions() []string {
	return []string{
		string(Sales),
		string(Orders),
		string(AverageOrderValue),
		string(TopSalesProduct),
		string(SalesByAttraction),
		string(SalesByProduct),
		string(SalesByAgeGroup),
		string(SalesByPaymentMethod),
		string(SalesByNationality),
	}
}

// ValidSalesDataOptionsWithLabels returns all valid options with their labels for frontend
func ValidSalesDataOptionsWithLabels() []DataOption {
	options := []SalesDataOption{
		Sales,
		Orders,
		AverageOrderValue,
		TopSalesProduct,
		SalesByAttraction,
		SalesByProduct,
		SalesByAgeGroup,
		SalesByPaymentMethod,
		SalesByNationality,
	}

	result := make([]DataOption, len(options))
	for i, option := range options {
		result[i] = DataOption{
			Value: string(option),
			Label: option.GetLabel(),
		}
	}
	return result
}

// ================================
// MEMBERS DATA OPTIONS
// ================================

// Members data options enum
type MembersDataOption string

const (
	NewMemberRate        MembersDataOption = "new_member_rate"
	NewMembersVsChurn    MembersDataOption = "new_members_vs_churn"
	TotalMembersGrowth   MembersDataOption = "total_members_growth"
	MembersByAgeGroup    MembersDataOption = "members_by_age_group"
	MembersByNationality MembersDataOption = "members_by_nationality"
)

// GetLabel returns the human-readable label for the members data option
func (m MembersDataOption) GetLabel() string {
	switch m {
	case NewMemberRate:
		return "New Member Registration Rate"
	case NewMembersVsChurn:
		return "New Members vs Churn Rate"
	case TotalMembersGrowth:
		return "Total Members Growth"
	case MembersByAgeGroup:
		return "Members by Age Group"
	case MembersByNationality:
		return "Members by Nationality"
	default:
		return string(m)
	}
}

// ValidMembersDataOptions returns all valid options for members type (backward compatibility)
func ValidMembersDataOptions() []string {
	return []string{
		string(NewMemberRate),
		string(NewMembersVsChurn),
		string(TotalMembersGrowth),
		string(MembersByAgeGroup),
		string(MembersByNationality),
	}
}

// ValidMembersDataOptionsWithLabels returns all valid options with their labels for frontend
func ValidMembersDataOptionsWithLabels() []DataOption {
	options := []MembersDataOption{
		NewMemberRate,
		NewMembersVsChurn,
		TotalMembersGrowth,
		MembersByAgeGroup,
		MembersByNationality,
	}

	result := make([]DataOption, len(options))
	for i, option := range options {
		result[i] = DataOption{
			Value: string(option),
			Label: option.GetLabel(),
		}
	}
	return result
}

// ================================
// ONLINE VISITORS DATA OPTIONS
// ================================

// OnlineVisitors data options enum
type OnlineVisitorsDataOption string

const (
	TotalUniqueVisitors          OnlineVisitorsDataOption = "total_unique_visitors"
	PeakTimeAnalysis             OnlineVisitorsDataOption = "peak_time_analysis"
	PeakDayAnalysis              OnlineVisitorsDataOption = "peak_day_analysis"
	AverageSessionDuration       OnlineVisitorsDataOption = "average_session_duration"
	NewVsReturningOnlineVisitors OnlineVisitorsDataOption = "new_vs_returning_visitors"
	VisitorsByDevice             OnlineVisitorsDataOption = "visitors_by_device"
)

// GetLabel returns the human-readable label for the online visitors data option
func (o OnlineVisitorsDataOption) GetLabel() string {
	switch o {
	case TotalUniqueVisitors:
		return "Total Unique Visitors"
	case PeakTimeAnalysis:
		return "Peak Time Analysis"
	case PeakDayAnalysis:
		return "Peak Day Analysis"
	case AverageSessionDuration:
		return "Average Session Duration"
	case NewVsReturningOnlineVisitors:
		return "New vs Returning Visitors"
	case VisitorsByDevice:
		return "Visitors by Device Type"
	default:
		return string(o)
	}
}

// ValidOnlineVisitorsDataOptions returns all valid options for online_visitors type (backward compatibility)
func ValidOnlineVisitorsDataOptions() []string {
	return []string{
		string(TotalUniqueVisitors),
		string(PeakTimeAnalysis),
		string(PeakDayAnalysis),
		string(AverageSessionDuration),
		string(NewVsReturningOnlineVisitors),
		string(VisitorsByDevice),
	}
}

// ValidOnlineVisitorsDataOptionsWithLabels returns all valid options with their labels for frontend
func ValidOnlineVisitorsDataOptionsWithLabels() []DataOption {
	options := []OnlineVisitorsDataOption{
		TotalUniqueVisitors,
		PeakTimeAnalysis,
		PeakDayAnalysis,
		AverageSessionDuration,
		NewVsReturningOnlineVisitors,
		VisitorsByDevice,
	}

	result := make([]DataOption, len(options))
	for i, option := range options {
		result[i] = DataOption{
			Value: string(option),
			Label: option.GetLabel(),
		}
	}
	return result
}
