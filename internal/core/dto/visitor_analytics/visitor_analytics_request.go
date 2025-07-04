// File: j-ticketing/internal/core/dto/visitor_analytics/visitor_analytics_request.go
package dto

import (
	"j-ticketing/pkg/validation"
)

type VisitorAnalyticsRequest struct {
	StartDate string `json:"startDate" validate:"required,max=255"`
	EndDate   string `json:"endDate" validate:"required,max=255"`
}

func (r *VisitorAnalyticsRequest) Validate() error {
	return validation.ValidateStruct(r)
}
