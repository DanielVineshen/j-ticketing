// File: j-ticketing/internal/core/dto/post_analytics/post_analytics_request.go
package dto

import (
	"j-ticketing/pkg/errors"
)

type PostAnalyticsRequest struct {
	Timestamp  string                 `json:"timestamp"`
	Event      string                 `json:"event"`
	UserID     string                 `json:"user_id"`
	SessionID  string                 `json:"session_id"`
	DeviceType string                 `json:"device_type"`
	Properties map[string]interface{} `json:"properties"`
}

func (r *PostAnalyticsRequest) Validate() error {
	validationErr := errors.NewValidationError("Validation failed")

	if r.Timestamp == "" {
		validationErr.AddFieldError("timestamp", "timestamp is required")
	}
	if r.Event == "" {
		validationErr.AddFieldError("event", "event is required")
	}
	if r.UserID == "" {
		validationErr.AddFieldError("user_id", "user_id is required")
	}
	if r.SessionID == "" {
		validationErr.AddFieldError("session_id", "session_id is required")
	}
	if r.DeviceType == "" {
		validationErr.AddFieldError("device_type", "device_type is required")
	}

	if len(validationErr.FieldErrors) > 0 {
		return validationErr
	}

	return nil
}
