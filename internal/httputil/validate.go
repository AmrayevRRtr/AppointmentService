package httputil

import (
	"fmt"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"
)

func PathID(r *http.Request, name string) (int64, []FieldError) {
	raw := strings.TrimSpace(r.PathValue(name))
	if raw == "" {
		return 0, []FieldError{{Field: name, Message: "path parameter is required"}}
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, []FieldError{{Field: name, Message: "must be a positive integer"}}
	}
	return id, nil
}

func QueryInt64(r *http.Request, name string, required bool) (int64, []FieldError) {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		if required {
			return 0, []FieldError{{Field: name, Message: "query parameter is required"}}
		}
		return 0, nil
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v <= 0 {
		return 0, []FieldError{{Field: name, Message: "must be a positive integer"}}
	}
	return v, nil
}

func ValidateEmail(email string) []FieldError {
	email = strings.TrimSpace(email)
	if email == "" {
		return []FieldError{{Field: "email", Message: "is required"}}
	}
	if len(email) > 254 {
		return []FieldError{{Field: "email", Message: "is too long"}}
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return []FieldError{{Field: "email", Message: "must be a valid email address"}}
	}
	return nil
}

func ValidatePassword(password string) []FieldError {
	if len(password) < 6 {
		return []FieldError{{Field: "password", Message: "must be at least 6 characters"}}
	}
	if len(password) > 128 {
		return []FieldError{{Field: "password", Message: "must be at most 128 characters"}}
	}
	return nil
}

func ValidateRating(rating int) []FieldError {
	if rating < 1 || rating > 5 {
		return []FieldError{{Field: "rating", Message: "must be between 1 and 5"}}
	}
	return nil
}

func ValidateNonEmptyString(field, value string) []FieldError {
	if strings.TrimSpace(value) == "" {
		return []FieldError{{Field: field, Message: "is required"}}
	}
	return nil
}

// ValidateSlotDate parses YYYY-MM-DD and rejects dates before today (UTC).
func ValidateSlotDate(dateStr string) (time.Time, []FieldError) {
	dateStr = strings.TrimSpace(dateStr)
	if dateStr == "" {
		return time.Time{}, []FieldError{{Field: "date", Message: "is required"}}
	}
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return time.Time{}, []FieldError{{Field: "date", Message: "must be YYYY-MM-DD"}}
	}
	today := time.Now().UTC().Truncate(24 * time.Hour)
	slotDay := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	if slotDay.Before(today) {
		return time.Time{}, []FieldError{{Field: "date", Message: "must not be in the past"}}
	}
	return slotDay, nil
}

type SlotGenerateInput struct {
	EmployeeID      int64
	Date            time.Time
	StartHour       int
	EndHour         int
	DurationMinutes int
}

func ValidateSlotGenerate(employeeID int64, dateStr string, startHour, endHour, duration int) (SlotGenerateInput, []FieldError) {
	var details []FieldError

	if employeeID <= 0 {
		details = append(details, FieldError{Field: "employee_id", Message: "must be a positive integer"})
	}

	date, dateErrs := ValidateSlotDate(dateStr)
	details = append(details, dateErrs...)

	if startHour < 0 || startHour > 23 {
		details = append(details, FieldError{Field: "start_hour", Message: "must be between 0 and 23"})
	}
	if endHour < 1 || endHour > 24 {
		details = append(details, FieldError{Field: "end_hour", Message: "must be between 1 and 24"})
	}
	if startHour > 0 && endHour > 0 && startHour >= endHour {
		details = append(details, FieldError{Field: "end_hour", Message: "must be greater than start_hour"})
	}
	if duration < 5 || duration > 480 {
		details = append(details, FieldError{Field: "duration", Message: "must be between 5 and 480 minutes"})
	}

	if len(details) > 0 {
		return SlotGenerateInput{}, details
	}

	return SlotGenerateInput{
		EmployeeID:      employeeID,
		Date:            date,
		StartHour:       startHour,
		EndHour:         endHour,
		DurationMinutes: duration,
	}, nil
}

func ParseOptionalTimeQuery(field, value string) (*time.Time, []FieldError) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, nil
	}

	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02T15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		t, err := time.Parse(layout, value)
		if err == nil {
			utc := t.UTC()
			return &utc, nil
		}
	}
	return nil, []FieldError{{Field: field, Message: fmt.Sprintf("invalid time format: %q", value)}}
}

func MergeFields(errs ...[]FieldError) []FieldError {
	var out []FieldError
	for _, e := range errs {
		out = append(out, e...)
	}
	return out
}
