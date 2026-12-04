package responses

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ActivityLogQuery ...
type ActivityLogQuery struct {
	ID           *uuid.UUID
	UserID       *uuid.UUID
	CompanyID    *uuid.UUID
	OfficeID     *uuid.UUID
	DepartmentID *uuid.UUID
	PositionID   *uuid.UUID
	Category     string
	Action       string
	Search       string
	StartAt      *time.Time
	EndAt        *time.Time
	Sort         string
	Order        string
	Page         int
	PerPage      int
}

// ActivityLog ...
type ActivityLog struct {
	ID              uuid.UUID       `db:"id" json:"-"`
	UserID          uuid.UUID       `db:"user_id" json:"-"`
	CompanyID       *uuid.UUID      `db:"company_id" json:"-"`
	OfficeID        *uuid.UUID      `db:"office_id" json:"-"`
	DepartmentID    *uuid.UUID      `db:"department_id" json:"-"`
	PositionID      *uuid.UUID      `db:"position_id" json:"-"`
	Action          string          `db:"action" json:"-"`
	Category        string          `db:"category" json:"-"`
	HTTPMethod      string          `db:"http_method" json:"-"`
	RoutePath       string          `db:"route_path" json:"-"`
	EntitySchema    *string         `db:"entity_schema" json:"-"`
	EntityTable     *string         `db:"entity_table" json:"-"`
	EntityID        *uuid.UUID      `db:"entity_id" json:"-"`
	EntityCode      *string         `db:"entity_code" json:"-"`
	Description     string          `db:"description" json:"-"`
	Detail          json.RawMessage `db:"detail" json:"-"`
	IPAddress       *string         `db:"ip_address" json:"-"`
	UserAgent       *string         `db:"user_agent" json:"-"`
	CreatedAt       time.Time       `db:"created_at" json:"-"`
	UserFirstName   *string         `db:"user_first_name" json:"-"`
	UserLastName    *string         `db:"user_last_name" json:"-"`
	UserNickname    *string         `db:"user_nickname" json:"-"`
	CompanyEffID    *uuid.UUID      `db:"company_eff_id" json:"-"`
	CompanyName     *string         `db:"company_name" json:"-"`
	OfficeEffID     *uuid.UUID      `db:"office_eff_id" json:"-"`
	OfficeName      *string         `db:"office_name" json:"-"`
	DepartmentEffID *uuid.UUID      `db:"department_eff_id" json:"-"`
	DepartmentName  *string         `db:"department_name" json:"-"`
	PositionEffID   *uuid.UUID      `db:"position_eff_id" json:"-"`
	PositionName    *string         `db:"position_name" json:"-"`
}

// ActivityLogUser ...
type ActivityLogUser struct {
	ID   uuid.UUID `json:"id"`
	Name *string   `json:"name"`
}

// ActivityLogOrgRef ...
type ActivityLogOrgRef struct {
	ID   *uuid.UUID `json:"id"`
	Name *string    `json:"name"`
}

// ActivityLogEntity ...
type ActivityLogEntity struct {
	Schema *string    `json:"schema"`
	Table  *string    `json:"table"`
	ID     *uuid.UUID `json:"id"`
	Code   *string    `json:"code"`
}

// ActivityLogResponse ...
type ActivityLogResponse struct {
	ID          uuid.UUID         `json:"id"`
	User        ActivityLogUser   `json:"user"`
	Company     ActivityLogOrgRef `json:"company"`
	Office      ActivityLogOrgRef `json:"office"`
	Department  ActivityLogOrgRef `json:"department"`
	Position    ActivityLogOrgRef `json:"position"`
	Action      string            `json:"action"`
	Category    string            `json:"category"`
	HTTPMethod  string            `json:"http_method"`
	RoutePath   string            `json:"route_path"`
	Entity      ActivityLogEntity `json:"entity"`
	Description string            `json:"description"`
	Detail      json.RawMessage   `json:"detail"`
	IPAddress   *string           `json:"ip_address"`
	UserAgent   *string           `json:"user_agent"`
	CreatedAt   time.Time         `json:"created_at"`
}

func buildUserDisplayName(first, last, nickname *string) *string {
	if nickname != nil {
		n := strings.TrimSpace(*nickname)
		if n != "" {
			return &n
		}
	}

	parts := []string{}

	if first != nil {
		f := strings.TrimSpace(*first)
		if f != "" {
			parts = append(parts, f)
		}
	}

	if last != nil {
		l := strings.TrimSpace(*last)
		if l != "" {
			parts = append(parts, l)
		}
	}

	if len(parts) == 0 {
		return nil
	}

	name := strings.Join(parts, " ")
	return &name
}

// BuildActivityLogResponse ...
func BuildActivityLogResponse(item ActivityLog) ActivityLogResponse {
	userName := buildUserDisplayName(item.UserFirstName, item.UserLastName, item.UserNickname)

	resp := ActivityLogResponse{
		ID: item.ID,
		User: ActivityLogUser{
			ID:   item.UserID,
			Name: userName,
		},
		Company: ActivityLogOrgRef{
			ID:   item.CompanyEffID,
			Name: item.CompanyName,
		},
		Office: ActivityLogOrgRef{
			ID:   item.OfficeEffID,
			Name: item.OfficeName,
		},
		Department: ActivityLogOrgRef{
			ID:   item.DepartmentEffID,
			Name: item.DepartmentName,
		},
		Position: ActivityLogOrgRef{
			ID:   item.PositionEffID,
			Name: item.PositionName,
		},
		Action:     item.Action,
		Category:   item.Category,
		HTTPMethod: item.HTTPMethod,
		RoutePath:  item.RoutePath,
		Entity: ActivityLogEntity{
			Schema: item.EntitySchema,
			Table:  item.EntityTable,
			ID:     item.EntityID,
			Code:   item.EntityCode,
		},
		Description: item.Description,
		Detail:      item.Detail,
		IPAddress:   item.IPAddress,
		UserAgent:   item.UserAgent,
		CreatedAt:   item.CreatedAt,
	}

	return resp
}

// BuildActivityLogResponses ...
func BuildActivityLogResponses(items []ActivityLog) []ActivityLogResponse {
	out := make([]ActivityLogResponse, 0, len(items))
	for _, it := range items {
		out = append(out, BuildActivityLogResponse(it))
	}
	return out
}
