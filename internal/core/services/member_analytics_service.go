// File: j-ticketing/internal/core/services/member_analytics_service.go
package service

import (
	"fmt"
	dto "j-ticketing/internal/core/dto/member_analytics"
	"j-ticketing/internal/db/models"
	"j-ticketing/internal/db/repositories"
	"j-ticketing/pkg/utils"
	"math"
	"time"
)

type MemberAnalyticsService struct {
	customerRepo repositories.CustomerRepository
}

func NewMemberAnalyticsService(
	customerRepo repositories.CustomerRepository,
) *MemberAnalyticsService {
	return &MemberAnalyticsService{
		customerRepo: customerRepo,
	}
}

func (s *MemberAnalyticsService) GetTotalMembers(startDate, endDate string) (*dto.TotalMembersGrowthResponse, error) {
	if err := s.validateDateRange(startDate, endDate); err != nil {
		return nil, err
	}

	// Calculate the previous period dates
	start, _ := time.Parse(utils.DateOnlyFormat, startDate)
	end, _ := time.Parse(utils.DateOnlyFormat, endDate)

	// Calculate the duration of the current period
	duration := end.Sub(start)

	// Calculate previous period dates
	prevEnd := start.AddDate(0, 0, -1)  // Day before current start
	prevStart := prevEnd.Add(-duration) // Same duration back

	prevStartDate := prevStart.Format(utils.DateOnlyFormat)
	prevEndDate := prevEnd.Format(utils.DateOnlyFormat)

	// Get members for current period
	currentPeriodMembers, err := s.getMembersInDateRange(startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get current period members: %w", err)
	}

	// Get members for previous period
	previousPeriodMembers, err := s.getMembersInDateRange(prevStartDate, prevEndDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get previous period members: %w", err)
	}

	// Calculate growth percentage
	var growthPercentage float64
	if len(previousPeriodMembers) > 0 {
		growthPercentage = math.Round(((float64(len(currentPeriodMembers))-float64(len(previousPeriodMembers)))/float64(len(previousPeriodMembers)))*100*100) / 100
	} else if len(currentPeriodMembers) > 0 {
		growthPercentage = 100.0 // 100% growth if previous period had 0 members
	}

	// Generate growth trend (cumulative members over time)
	growthTrend := s.generateMembersGrowthTrend(startDate, endDate)

	return &dto.TotalMembersGrowthResponse{
		CurrentPeriodMembers:  len(currentPeriodMembers),
		PreviousPeriodMembers: len(previousPeriodMembers),
		GrowthPercentage:      growthPercentage,
		GrowthTrend:           growthTrend,
	}, nil
}

func (s *MemberAnalyticsService) GetTotalNewMembers(startDate, endDate string) (*dto.TotalMembersResponse, error) {
	if err := s.validateDateRange(startDate, endDate); err != nil {
		return nil, err
	}

	allMembers, err := s.getAllMembers()
	if err != nil {
		return nil, fmt.Errorf("failed to get all members: %w", err)
	}

	newMembersInPeriod, err := s.getMembersInDateRange(startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get new members in period: %w", err)
	}

	var newMemberPercentage float64
	if len(allMembers) > 0 {
		newMemberPercentage = math.Round((float64(len(newMembersInPeriod))/float64(len(allMembers)))*100*100) / 100
	}

	memberTrend := s.generateMemberTrend(allMembers, startDate, endDate)

	return &dto.TotalMembersResponse{
		NewMemberPercentage: newMemberPercentage,
		SumTotalMembers:     len(allMembers),
		MemberTrend:         memberTrend,
	}, nil
}

func (s *MemberAnalyticsService) GetMembersNetGrowth(startDate, endDate string) (*dto.MembersNetGrowthResponse, error) {
	if err := s.validateDateRange(startDate, endDate); err != nil {
		return nil, err
	}

	newMembersInPeriod, err := s.getMembersInDateRange(startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get new members in period: %w", err)
	}

	sumTotalNewMembers := len(newMembersInPeriod)
	sumTotalChurnedMembers := 0 // As per requirement, stick with 0
	sumTotalNetGrowth := sumTotalNewMembers - sumTotalChurnedMembers

	netGrowthTrend := s.generateNetGrowthTrend(newMembersInPeriod, startDate, endDate)

	return &dto.MembersNetGrowthResponse{
		SumTotalNewMembers:     sumTotalNewMembers,
		SumTotalChurnedMembers: sumTotalChurnedMembers,
		SumTotalNetGrowth:      sumTotalNetGrowth,
		NetGrowthTrend:         netGrowthTrend,
	}, nil
}

func (s *MemberAnalyticsService) GetMembersByAgeGroup(startDate, endDate string) (*dto.MembersByAgeGroupResponse, error) {
	if err := s.validateDateRange(startDate, endDate); err != nil {
		return nil, err
	}

	membersInDateRange, err := s.getMembersInDateRange(startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get members in date range: %w", err)
	}

	ageGroupTrend := s.generateAgeGroupTrend(membersInDateRange)

	return &dto.MembersByAgeGroupResponse{
		MembersByAgeGroupTrend: ageGroupTrend,
	}, nil
}

func (s *MemberAnalyticsService) GetMembersByNationality(startDate, endDate string) (*dto.MembersByNationalityResponse, error) {
	if err := s.validateDateRange(startDate, endDate); err != nil {
		return nil, err
	}

	membersInDateRange, err := s.getMembersInDateRange(startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get members in date range: %w", err)
	}

	nationalityTrend := s.generateNationalityTrend(membersInDateRange)

	return &dto.MembersByNationalityResponse{
		MembersByNationalityTrend: nationalityTrend,
	}, nil
}

// Helper methods

func (s *MemberAnalyticsService) validateDateRange(startDate, endDate string) error {
	start, err := time.Parse(utils.DateOnlyFormat, startDate)
	if err != nil {
		return fmt.Errorf("invalid startDate format. Expected yyyy-MM-dd, got: %s", startDate)
	}

	end, err := time.Parse(utils.DateOnlyFormat, endDate)
	if err != nil {
		return fmt.Errorf("invalid endDate format. Expected yyyy-MM-dd, got: %s", endDate)
	}

	if end.Before(start) {
		return fmt.Errorf("endDate cannot be earlier than startDate")
	}

	return nil
}

func (s *MemberAnalyticsService) getAllMembers() ([]models.Customer, error) {
	customers, err := s.customerRepo.FindAll()
	if err != nil {
		return nil, err
	}

	// Filter customers with password (members)
	var members []models.Customer
	for _, customer := range customers {
		if customer.Password.Valid && customer.Password.String != "" {
			members = append(members, customer)
		}
	}

	return members, nil
}

func (s *MemberAnalyticsService) getMembersInDateRange(startDate, endDate string) ([]models.Customer, error) {
	allMembers, err := s.getAllMembers()
	if err != nil {
		return nil, err
	}

	// Filter members within date range
	var membersInRange []models.Customer
	for _, member := range allMembers {
		if s.isWithinDateRange(member.CreatedAt, startDate, endDate) {
			membersInRange = append(membersInRange, member)
		}
	}

	return membersInRange, nil
}

func (s *MemberAnalyticsService) isWithinDateRange(createdAt time.Time, startDate, endDate string) bool {
	// Convert created date to Malaysia time and extract date only
	malaysiaTime, err := utils.ToMalaysiaTime(createdAt)
	if err != nil {
		return false
	}

	dateOnly := malaysiaTime.Format(utils.DateOnlyFormat)
	return dateOnly >= startDate && dateOnly <= endDate
}

func (s *MemberAnalyticsService) extractDateFromCreatedAt(createdAt time.Time) string {
	malaysiaTime, err := utils.ToMalaysiaTime(createdAt)
	if err != nil {
		return ""
	}
	return malaysiaTime.Format(utils.DateOnlyFormat)
}

func (s *MemberAnalyticsService) generateDateRange(startDate, endDate string) []string {
	start, _ := time.Parse(utils.DateOnlyFormat, startDate)
	end, _ := time.Parse(utils.DateOnlyFormat, endDate)

	var dates []string
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		dates = append(dates, d.Format(utils.DateOnlyFormat))
	}

	return dates
}

func (s *MemberAnalyticsService) generateMemberTrend(allMembers []models.Customer, startDate, endDate string) []dto.MemberTrend {
	// Create daily member count aggregations
	dailyNewMembers := make(map[string]int)

	// Count new members for each day in the period
	for _, member := range allMembers {
		memberDate := s.extractDateFromCreatedAt(member.CreatedAt)
		if memberDate != "" && memberDate >= startDate && memberDate <= endDate {
			dailyNewMembers[memberDate]++
		}
	}

	// Generate date range and create trend data
	dates := s.generateDateRange(startDate, endDate)
	var memberTrend []dto.MemberTrend

	for _, date := range dates {
		memberTrend = append(memberTrend, dto.MemberTrend{
			Date:            date,
			TotalNewMembers: dailyNewMembers[date], // Will be 0 if no members on that date
		})
	}

	return memberTrend
}

func (s *MemberAnalyticsService) generateNetGrowthTrend(newMembers []models.Customer, startDate, endDate string) []dto.NetGrowthTrend {
	// Create daily member count aggregations
	dailyNewMembers := make(map[string]int)

	for _, member := range newMembers {
		date := s.extractDateFromCreatedAt(member.CreatedAt)
		if date != "" {
			dailyNewMembers[date]++
		}
	}

	// Generate date range and create trend data
	dates := s.generateDateRange(startDate, endDate)
	var netGrowthTrend []dto.NetGrowthTrend

	for _, date := range dates {
		totalNewMembers := dailyNewMembers[date]
		totalChurnedMembers := 0
		netGrowth := totalNewMembers - totalChurnedMembers

		netGrowthTrend = append(netGrowthTrend, dto.NetGrowthTrend{
			Date:                date,
			TotalNewMembers:     totalNewMembers,
			TotalChurnedMembers: totalChurnedMembers,
			NetGrowth:           netGrowth,
		})
	}

	return netGrowthTrend
}

func (s *MemberAnalyticsService) generateAgeGroupTrend(allMembers []models.Customer) []dto.AgeGroupTrend {
	ageGroupMembers := make(map[string]*dto.AgeGroupTrend)
	currentYear := time.Now().Year()

	ageGroups := []string{"0-12", "13-17", "18-35", "36-50", "51+"}
	for _, ageGroup := range ageGroups {
		ageGroupMembers[ageGroup] = &dto.AgeGroupTrend{
			AgeGroup:          ageGroup,
			TotalMembers:      0,
			MembersPercentage: 0,
		}
	}

	// Count total members with valid Malaysian IC first
	totalMalaysianICMembers := 0
	for _, member := range allMembers {
		if utils.IsMalaysianIC(member.IdentificationNo) {
			age := utils.ExtractAgeFromMalaysianIC(member.IdentificationNo, currentYear)
			ageGroup := utils.CategorizeAge(age)

			if ageGroup != "Unknown" {
				totalMalaysianICMembers++
			}
		}
	}

	// Aggregate members by age group (only for valid Malaysian ICs)
	for _, member := range allMembers {
		// Only process if it's a valid Malaysian IC
		if utils.IsMalaysianIC(member.IdentificationNo) {
			age := utils.ExtractAgeFromMalaysianIC(member.IdentificationNo, currentYear)
			ageGroup := utils.CategorizeAge(age)

			if ageGroup != "Unknown" {
				if memberData, exists := ageGroupMembers[ageGroup]; exists {
					memberData.TotalMembers++
				}
			}
		}
	}

	// Calculate percentages based on totalMalaysianICMembers and convert to slice
	var ageGroupTrend []dto.AgeGroupTrend
	for _, ageGroup := range ageGroups { // Use the same order as initialization
		memberData := ageGroupMembers[ageGroup]
		if totalMalaysianICMembers > 0 {
			memberData.MembersPercentage = math.Round((float64(memberData.TotalMembers)/float64(totalMalaysianICMembers))*100*100) / 100
		}
		// Include all age groups, even those with 0 members
		ageGroupTrend = append(ageGroupTrend, *memberData)
	}

	return ageGroupTrend
}

func (s *MemberAnalyticsService) generateNationalityTrend(allMembers []models.Customer) []dto.NationalityTrend {
	nationalityMembers := make(map[string]*dto.NationalityTrend)
	totalMembers := len(allMembers)

	nationalities := []string{"Local", "International"}
	for _, nationality := range nationalities {
		nationalityMembers[nationality] = &dto.NationalityTrend{
			Nationality:       nationality,
			TotalMembers:      0,
			MembersPercentage: 0,
		}
	}

	// Aggregate members by nationality
	for _, member := range allMembers {
		nationality := utils.DetermineNationality(member.IdentificationNo)

		if memberData, exists := nationalityMembers[nationality]; exists {
			memberData.TotalMembers++
		}
	}

	// Calculate percentages and convert to slice
	var nationalityTrend []dto.NationalityTrend
	for _, nationality := range nationalities {
		memberData := nationalityMembers[nationality]
		if totalMembers > 0 {
			memberData.MembersPercentage = math.Round((float64(memberData.TotalMembers)/float64(totalMembers))*100*100) / 100
		}
		nationalityTrend = append(nationalityTrend, *memberData)
	}

	return nationalityTrend
}

func (s *MemberAnalyticsService) GetTotalMembersGrowth(startDate, endDate string) (*dto.TotalMembersGrowthResponse, error) {
	if err := s.validateDateRange(startDate, endDate); err != nil {
		return nil, err
	}

	// Calculate the previous period dates
	start, _ := time.Parse(utils.DateOnlyFormat, startDate)
	end, _ := time.Parse(utils.DateOnlyFormat, endDate)

	// Calculate the duration of the current period
	duration := end.Sub(start)

	// Calculate previous period dates
	prevEnd := start.AddDate(0, 0, -1)  // Day before current start
	prevStart := prevEnd.Add(-duration) // Same duration back

	prevStartDate := prevStart.Format(utils.DateOnlyFormat)
	prevEndDate := prevEnd.Format(utils.DateOnlyFormat)

	// Get members for current period
	currentPeriodMembers, err := s.getMembersInDateRange(startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get current period members: %w", err)
	}

	// Get members for previous period
	previousPeriodMembers, err := s.getMembersInDateRange(prevStartDate, prevEndDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get previous period members: %w", err)
	}

	// Calculate growth percentage
	var growthPercentage float64
	if len(previousPeriodMembers) > 0 {
		growthPercentage = math.Round(((float64(len(currentPeriodMembers))-float64(len(previousPeriodMembers)))/float64(len(previousPeriodMembers)))*100*100) / 100
	} else if len(currentPeriodMembers) > 0 {
		growthPercentage = 100.0 // 100% growth if previous period had 0 members
	}

	// Generate growth trend (cumulative members over time)
	growthTrend := s.generateMembersGrowthTrend(startDate, endDate)

	return &dto.TotalMembersGrowthResponse{
		CurrentPeriodMembers:  len(currentPeriodMembers),
		PreviousPeriodMembers: len(previousPeriodMembers),
		GrowthPercentage:      growthPercentage,
		GrowthTrend:           growthTrend,
	}, nil
}

func (s *MemberAnalyticsService) generateMembersGrowthTrend(startDate, endDate string) []dto.MembersGrowthTrend {
	allMembers, err := s.getAllMembers()
	if err != nil {
		return []dto.MembersGrowthTrend{}
	}

	dates := s.generateDateRange(startDate, endDate)
	var growthTrend []dto.MembersGrowthTrend

	for _, date := range dates {
		// Count cumulative members up to this date
		cumulativeMembers := 0
		for _, member := range allMembers {
			memberDate := s.extractDateFromCreatedAt(member.CreatedAt)
			if memberDate != "" && memberDate <= date {
				cumulativeMembers++
			}
		}

		growthTrend = append(growthTrend, dto.MembersGrowthTrend{
			Date:              date,
			CumulativeMembers: cumulativeMembers,
		})
	}

	return growthTrend
}
