package payloads

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Date ...
type Date struct {
	time.Time
}

// UnmarshalJSON ...
func (d *Date) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		d.Time = time.Time{}
		return nil
	}

	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}

	s = strings.TrimSpace(s)
	if s == "" {
		d.Time = time.Time{}
		return nil
	}

	layouts := []string{
		"2006-01-02",
		time.RFC3339Nano,
		time.RFC3339,
	}

	var t time.Time
	var err error
	for _, layout := range layouts {
		t, err = time.Parse(layout, s)
		if err == nil {
			d.Time = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
			return nil
		}
	}

	return errors.New("invalid_date")
}

// MarshalJSON ...
func (d Date) MarshalJSON() ([]byte, error) {
	if d.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(d.Format("2006-01-02"))
}

// DatesToTimes ...
func DatesToTimes(in []Date) []time.Time {
	out := make([]time.Time, 0, len(in))
	for _, x := range in {
		if !x.IsZero() {
			out = append(out, x.Time)
		}
	}
	return out
}

// CompensationEventDateItem ...
type CompensationEventDateItem struct {
	ID             *uuid.UUID `json:"id"`
	EventDate      Date       `json:"event_date" binding:"required"`
	EventBasis     string     `json:"event_basis" binding:"required,oneof=DAY HOUR"`
	EventStartTime *string    `json:"event_start_time"`
	EventEndTime   *string    `json:"event_end_time"`
	Note           *string    `json:"note"`
}

// CompensationEventApprovalDateItem ...
type CompensationEventApprovalDateItem struct {
	ID                *uuid.UUID `json:"id"`
	EventDate         Date       `json:"event_date" binding:"required"`
	EventBasis        string     `json:"event_basis" binding:"required,oneof=DAY HOUR"`
	EventStartTime    *string    `json:"event_start_time"`
	EventEndTime      *string    `json:"event_end_time"`
	Note              *string    `json:"note"`
	CompensationDates []Date     `json:"compensation_dates"`
	CompensationNote  *string    `json:"compensation_note"`
}

// CompensationEmployeeMemberItem ...
type CompensationEmployeeMemberItem struct {
	ID      *uuid.UUID                  `json:"id"`
	UserID  uuid.UUID                   `json:"user_id" binding:"required"`
	JobText *string                     `json:"job_text"`
	Dates   []CompensationEventDateItem `json:"dates" binding:"required,min=1"`
}

// CompensationDecisionMemberItem ...
type CompensationDecisionMemberItem struct {
	ID      *uuid.UUID                          `json:"id"`
	UserID  uuid.UUID                           `json:"user_id" binding:"required"`
	JobText *string                             `json:"job_text"`
	Dates   []CompensationEventApprovalDateItem `json:"dates" binding:"required,min=1"`
}
