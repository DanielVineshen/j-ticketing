// File: j-ticketing/pkg/utils/report_scheduler.go
package utils

import (
	"database/sql"
	"fmt"
	"time"
)

// ReportScheduleInfo contains information about when a report should be sent
type ReportScheduleInfo struct {
	ShouldSend   bool
	NextSendTime *time.Time
	Reason       string
}

// CalculateNextSendTime calculates when a report should next be sent based on its frequency
func CalculateNextSendTime(frequency string, lastSentTime *time.Time, currentTime time.Time) (*time.Time, error) {
	malaysiaTime, err := ToMalaysiaTime(currentTime)
	if err != nil {
		return nil, fmt.Errorf("failed to convert to Malaysia time: %w", err)
	}

	var nextSendTime time.Time

	if lastSentTime == nil {
		// First time sending - calculate based on frequency
		nextSendTime = calculateFirstSendTime(frequency, malaysiaTime)
	} else {
		// Calculate next send time based on last sent time
		lastSentMalaysia, err := ToMalaysiaTime(*lastSentTime)
		if err != nil {
			return nil, fmt.Errorf("failed to convert last sent time to Malaysia time: %w", err)
		}
		nextSendTime = calculateNextSendTimeFromLast(frequency, lastSentMalaysia)
	}

	return &nextSendTime, nil
}

// calculateFirstSendTime calculates when to send a report for the first time
func calculateFirstSendTime(frequency string, currentTime time.Time) time.Time {
	// Set preferred send time to 8 AM Malaysia time
	sendHour := 8

	switch frequency {
	case "daily":
		// Send tomorrow at 8 AM
		tomorrow := currentTime.AddDate(0, 0, 1)
		return time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), sendHour, 0, 0, 0, tomorrow.Location())

	case "weekly":
		// Send next Monday at 8 AM
		daysUntilMonday := (7 - int(currentTime.Weekday()) + 1) % 7
		if daysUntilMonday == 0 {
			daysUntilMonday = 7 // If today is Monday, schedule for next Monday
		}
		nextMonday := currentTime.AddDate(0, 0, daysUntilMonday)
		return time.Date(nextMonday.Year(), nextMonday.Month(), nextMonday.Day(), sendHour, 0, 0, 0, nextMonday.Location())

	case "monthly":
		// Send on the 1st of next month at 8 AM
		nextMonth := currentTime.AddDate(0, 1, 0)
		return time.Date(nextMonth.Year(), nextMonth.Month(), 1, sendHour, 0, 0, 0, nextMonth.Location())

	case "quarterly":
		// Send on the 1st of next quarter at 8 AM
		currentQuarter := getQuarter(currentTime)
		var nextQuarterMonth time.Month
		var nextQuarterYear int

		if currentQuarter == 4 {
			nextQuarterMonth = 1
			nextQuarterYear = currentTime.Year() + 1
		} else {
			nextQuarterMonth = time.Month((currentQuarter)*3 + 1)
			nextQuarterYear = currentTime.Year()
		}

		return time.Date(nextQuarterYear, nextQuarterMonth, 1, sendHour, 0, 0, 0, currentTime.Location())

	case "annual":
		// Send on January 1st of next year at 8 AM
		nextYear := currentTime.Year() + 1
		return time.Date(nextYear, 1, 1, sendHour, 0, 0, 0, currentTime.Location())

	default:
		// Default to tomorrow
		tomorrow := currentTime.AddDate(0, 0, 1)
		return time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), sendHour, 0, 0, 0, tomorrow.Location())
	}
}

// calculateNextSendTimeFromLast calculates the next send time based on the last sent time
func calculateNextSendTimeFromLast(frequency string, lastSentTime time.Time) time.Time {
	sendHour := 8

	switch frequency {
	case "daily":
		// Next day at 8 AM
		nextDay := lastSentTime.AddDate(0, 0, 1)
		return time.Date(nextDay.Year(), nextDay.Month(), nextDay.Day(), sendHour, 0, 0, 0, nextDay.Location())

	case "weekly":
		// Next week (7 days later) at 8 AM
		nextWeek := lastSentTime.AddDate(0, 0, 7)
		return time.Date(nextWeek.Year(), nextWeek.Month(), nextWeek.Day(), sendHour, 0, 0, 0, nextWeek.Location())

	case "monthly":
		// Next month at 8 AM on the same day, or 1st if that day doesn't exist
		nextMonth := lastSentTime.AddDate(0, 1, 0)
		return time.Date(nextMonth.Year(), nextMonth.Month(), nextMonth.Day(), sendHour, 0, 0, 0, nextMonth.Location())

	case "quarterly":
		// Next quarter (3 months later)
		nextQuarter := lastSentTime.AddDate(0, 3, 0)
		return time.Date(nextQuarter.Year(), nextQuarter.Month(), nextQuarter.Day(), sendHour, 0, 0, 0, nextQuarter.Location())

	case "annual":
		// Next year
		nextYear := lastSentTime.AddDate(1, 0, 0)
		return time.Date(nextYear.Year(), nextYear.Month(), nextYear.Day(), sendHour, 0, 0, 0, nextYear.Location())

	default:
		// Default to next day
		nextDay := lastSentTime.AddDate(0, 0, 1)
		return time.Date(nextDay.Year(), nextDay.Month(), nextDay.Day(), sendHour, 0, 0, 0, nextDay.Location())
	}
}

// ShouldSendReportNow determines if a report should be sent right now
func ShouldSendReportNow(frequency string, lastDateSent sql.NullString, currentTime time.Time) (*ReportScheduleInfo, error) {
	malaysiaTime, err := ToMalaysiaTime(currentTime)
	if err != nil {
		return nil, fmt.Errorf("failed to convert to Malaysia time: %w", err)
	}

	info := &ReportScheduleInfo{
		ShouldSend: false,
		Reason:     "Not yet time to send",
	}

	// If never sent before
	if !lastDateSent.Valid {
		shouldSend, reason := shouldSendFirstTime(frequency, malaysiaTime)
		info.ShouldSend = shouldSend
		info.Reason = reason

		if !shouldSend {
			nextTime, err := CalculateNextSendTime(frequency, nil, malaysiaTime)
			if err == nil {
				info.NextSendTime = nextTime
			}
		}
		return info, nil
	}

	// Parse last sent time
	lastSentTime, err := time.Parse(FullDateTimeFormat, lastDateSent.String)
	if err != nil {
		return nil, fmt.Errorf("failed to parse last sent time: %w", err)
	}

	lastSentMalaysia, err := ToMalaysiaTime(lastSentTime)
	if err != nil {
		return nil, fmt.Errorf("failed to convert last sent time to Malaysia time: %w", err)
	}

	// Check if enough time has passed
	shouldSend, reason := hasEnoughTimePassedDetailed(frequency, lastSentMalaysia, malaysiaTime)
	info.ShouldSend = shouldSend
	info.Reason = reason

	// Calculate next send time
	nextTime, err := CalculateNextSendTime(frequency, &lastSentTime, malaysiaTime)
	if err == nil {
		info.NextSendTime = nextTime
	}

	return info, nil
}

// shouldSendFirstTime determines if it's time to send a report for the first time
func shouldSendFirstTime(frequency string, currentTime time.Time) (bool, string) {
	hour := currentTime.Hour()

	switch frequency {
	case "daily":
		if hour >= 8 && hour < 9 {
			return true, "First daily report scheduled for morning hours"
		}
		return false, fmt.Sprintf("Daily reports are sent at 8 AM (current hour: %d)", hour)

	case "weekly":
		if currentTime.Weekday() == time.Monday && hour >= 8 && hour < 9 {
			return true, "First weekly report scheduled for Monday morning"
		}
		return false, fmt.Sprintf("Weekly reports are sent on Monday at 8 AM (current: %s %d:00)", currentTime.Weekday(), hour)

	case "monthly":
		if currentTime.Day() == 1 && hour >= 8 && hour < 9 {
			return true, "First monthly report scheduled for 1st of month"
		}
		return false, fmt.Sprintf("Monthly reports are sent on 1st at 8 AM (current: day %d, hour %d)", currentTime.Day(), hour)

	case "quarterly":
		month := currentTime.Month()
		isQuarterStart := month == 1 || month == 4 || month == 7 || month == 10
		if isQuarterStart && currentTime.Day() == 1 && hour >= 8 && hour < 9 {
			return true, "First quarterly report scheduled for start of quarter"
		}
		return false, fmt.Sprintf("Quarterly reports are sent on 1st of quarter months at 8 AM (current: %s %d, hour %d)", month, currentTime.Day(), hour)

	case "annual":
		if currentTime.Month() == 1 && currentTime.Day() == 1 && hour >= 8 && hour < 9 {
			return true, "First annual report scheduled for January 1st"
		}
		return false, fmt.Sprintf("Annual reports are sent on Jan 1st at 8 AM (current: %s %d, hour %d)", currentTime.Month(), currentTime.Day(), hour)

	default:
		return false, fmt.Sprintf("Unknown frequency: %s", frequency)
	}
}

// hasEnoughTimePassedDetailed provides detailed checking of whether enough time has passed
func hasEnoughTimePassedDetailed(frequency string, lastSent, currentTime time.Time) (bool, string) {
	timeDiff := currentTime.Sub(lastSent)

	switch frequency {
	case "daily":
		if timeDiff < 23*time.Hour {
			return false, fmt.Sprintf("Less than 23 hours since last sent (%.1f hours ago)", timeDiff.Hours())
		}
		if isSameDay(lastSent, currentTime) {
			return false, "Already sent today"
		}
		return true, fmt.Sprintf("Ready to send (%.1f hours since last sent)", timeDiff.Hours())

	case "weekly":
		if timeDiff < 6*24*time.Hour {
			return false, fmt.Sprintf("Less than 6 days since last sent (%.1f days ago)", timeDiff.Hours()/24)
		}
		if currentTime.Weekday() != time.Monday {
			return false, fmt.Sprintf("Weekly reports are sent on Monday (today is %s)", currentTime.Weekday())
		}
		if isSameWeek(lastSent, currentTime) {
			return false, "Already sent this week"
		}
		return true, fmt.Sprintf("Ready to send weekly report (%.1f days since last sent)", timeDiff.Hours()/24)

	case "monthly":
		if timeDiff < 25*24*time.Hour {
			return false, fmt.Sprintf("Less than 25 days since last sent (%.1f days ago)", timeDiff.Hours()/24)
		}
		if isSameMonth(lastSent, currentTime) {
			return false, "Already sent this month"
		}
		return true, fmt.Sprintf("Ready to send monthly report (%.1f days since last sent)", timeDiff.Hours()/24)

	case "quarterly":
		if timeDiff < 80*24*time.Hour {
			return false, fmt.Sprintf("Less than 80 days since last sent (%.1f days ago)", timeDiff.Hours()/24)
		}
		if isSameQuarter(lastSent, currentTime) {
			return false, "Already sent this quarter"
		}
		return true, fmt.Sprintf("Ready to send quarterly report (%.1f days since last sent)", timeDiff.Hours()/24)

	case "annual":
		if timeDiff < 360*24*time.Hour {
			return false, fmt.Sprintf("Less than 360 days since last sent (%.1f days ago)", timeDiff.Hours()/24)
		}
		if lastSent.Year() == currentTime.Year() {
			return false, "Already sent this year"
		}
		return true, fmt.Sprintf("Ready to send annual report (%.1f days since last sent)", timeDiff.Hours()/24)

	default:
		return false, fmt.Sprintf("Unknown frequency: %s", frequency)
	}
}

// Helper functions for time comparisons
func getQuarter(t time.Time) int {
	month := int(t.Month())
	return (month-1)/3 + 1
}

func isSameDay(t1, t2 time.Time) bool {
	return t1.Year() == t2.Year() && t1.Month() == t2.Month() && t1.Day() == t2.Day()
}

func isSameWeek(t1, t2 time.Time) bool {
	year1, week1 := t1.ISOWeek()
	year2, week2 := t2.ISOWeek()
	return year1 == year2 && week1 == week2
}

func isSameMonth(t1, t2 time.Time) bool {
	return t1.Year() == t2.Year() && t1.Month() == t2.Month()
}

func isSameQuarter(t1, t2 time.Time) bool {
	return t1.Year() == t2.Year() && getQuarter(t1) == getQuarter(t2)
}
