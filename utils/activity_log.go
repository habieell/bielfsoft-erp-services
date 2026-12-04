package utils

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"example.com/jkerp/erp/backend/db"
)

// ActivityAction ...
type ActivityAction string

// ActivityCategory ...
type ActivityCategory string

// ActivityChangeDetail ...
type ActivityChangeDetail struct {
	Before interface{} `json:"before,omitempty"`
	After  interface{} `json:"after,omitempty"`
}

const (
	ActivityActionLogin    ActivityAction = "LOGIN"
	ActivityActionLogout   ActivityAction = "LOGOUT"
	ActivityActionCreate   ActivityAction = "CREATE"
	ActivityActionUpdate   ActivityAction = "UPDATE"
	ActivityActionDelete   ActivityAction = "DELETE"
	ActivityActionSubmit   ActivityAction = "SUBMIT"
	ActivityActionApprove  ActivityAction = "APPROVE"
	ActivityActionReject   ActivityAction = "REJECT"
	ActivityActionCancel   ActivityAction = "CANCEL"
	ActivityActionCheckIn  ActivityAction = "CHECKIN"
	ActivityActionCheckOut ActivityAction = "CHECKOUT"

	ActivityCategoryAuth         ActivityCategory = "AUTH"
	ActivityCategoryAttendance   ActivityCategory = "ATTENDANCE"
	ActivityCategoryLeave        ActivityCategory = "LEAVE"
	ActivityCategoryPermit       ActivityCategory = "PERMIT"
	ActivityCategoryBusinessTrip ActivityCategory = "BUSINESS_TRIP"
	ActivityCategoryPayroll      ActivityCategory = "PAYROLL"
	ActivityCategoryAsset        ActivityCategory = "ASSET"
	ActivityCategoryUser         ActivityCategory = "USER"
	ActivityCategoryCompany      ActivityCategory = "COMPANY"
	ActivityCategoryContract     ActivityCategory = "CONTRACT"
	ActivityCategoryOther        ActivityCategory = "OTHER"
	ActivityCategoryCalendar     ActivityCategory = "CALENDAR"
)

// ActivityLogInput ...
type ActivityLogInput struct {
	UserID       uuid.UUID
	CompanyID    *uuid.UUID
	OfficeID     *uuid.UUID
	DepartmentID *uuid.UUID
	PositionID   *uuid.UUID

	Action   ActivityAction
	Category ActivityCategory

	EntitySchema string
	EntityTable  string
	EntityID     *uuid.UUID
	EntityCode   string

	Description string
	Detail      interface{}
}

// NewChangeDetail ...
func NewChangeDetail(before, after interface{}) ActivityChangeDetail {
	return ActivityChangeDetail{
		Before: before,
		After:  after,
	}
}

// LogActivity ...
func LogActivity(c *gin.Context, in ActivityLogInput) error {
	ctx := c.Request.Context()
	return LogActivityWithContext(ctx, c, in)
}

// LogActivityWithContext ...
func LogActivityWithContext(ctx context.Context, c *gin.Context, in ActivityLogInput) error {
	userID := in.UserID
	if userID == uuid.Nil {
		if uid, ok := GetUserID(c); ok && uid != uuid.Nil {
			userID = uid
		}
	}
	if userID == uuid.Nil {
		return nil
	}

	if (in.CompanyID == nil || in.OfficeID == nil || in.DepartmentID == nil || in.PositionID == nil) && userID != uuid.Nil {
		var cid, oid, did, pid *uuid.UUID

		err := db.GetDB().Db.QueryRowContext(
			ctx,
			`
			SELECT company_id, office_id, department_id, position_id
			FROM sc_contract.contracts
			WHERE user_id = $1
			  AND status = 'ACTIVE'
			ORDER BY start_date DESC, created_at DESC
			LIMIT 1
			`,
			userID,
		).Scan(&cid, &oid, &did, &pid)

		if err == nil {
			if in.CompanyID == nil && cid != nil {
				in.CompanyID = cid
			}
			if in.OfficeID == nil && oid != nil {
				in.OfficeID = oid
			}
			if in.DepartmentID == nil && did != nil {
				in.DepartmentID = did
			}
			if in.PositionID == nil && pid != nil {
				in.PositionID = pid
			}
		}
	}

	method := ""
	if c.Request != nil {
		method = c.Request.Method
	}
	routePath := c.FullPath()
	if routePath == "" && c.Request != nil && c.Request.URL != nil {
		routePath = c.Request.URL.Path
	}

	ip := c.ClientIP()
	userAgent := ""
	if c.Request != nil {
		userAgent = c.Request.UserAgent()
	}

	var detailJSON interface{}
	if in.Detail != nil {
		b, err := json.Marshal(in.Detail)
		if err != nil {
			return err
		}
		detailJSON = string(b)
	}

	_, err := db.GetDB().Db.ExecContext(
		ctx,
		`
		INSERT INTO sc_log.activity_logs (
			user_id,
			company_id,
			office_id,
			department_id,
			position_id,
			action,
			category,
			http_method,
			route_path,
			entity_schema,
			entity_table,
			entity_id,
			entity_code,
			description,
			detail,
			ip_address,
			user_agent
		) VALUES (
			$1,
			$2,
			$3,
			$4,
			$5,
			$6::sc_log.log_action,
			$7::sc_log.log_category,
			$8,
			$9,
			$10,
			$11,
			$12,
			$13,
			$14,
			$15,
			$16,
			$17
		)
		`,
		userID,
		in.CompanyID,
		in.OfficeID,
		in.DepartmentID,
		in.PositionID,
		string(in.Action),
		string(in.Category),
		method,
		routePath,
		nullIfEmpty(in.EntitySchema),
		nullIfEmpty(in.EntityTable),
		in.EntityID,
		nullIfEmpty(in.EntityCode),
		strings.TrimSpace(in.Description),
		detailJSON,
		nullIfEmpty(ip),
		nullIfEmpty(userAgent),
	)
	return err
}

// LogScCompanyActivity ...
func LogScCompanyActivity(c *gin.Context, entity string, action ActivityAction, companyID uuid.UUID, companyName string, description string, detail interface{}) error {
	return LogActivity(c, ActivityLogInput{
		Action:       action,
		Category:     ActivityCategoryCompany,
		EntitySchema: "sc_company",
		EntityTable:  entity,
		EntityID:     &companyID,
		EntityCode:   companyName,
		Description:  description,
		Detail:       detail,
		CompanyID:    &companyID,
	})
}

// LogScContractActivity ...
func LogScContractActivity(c *gin.Context, entity string, action ActivityAction, entityID uuid.UUID, entityCode string, description string, detail interface{}, companyID *uuid.UUID) error {
	return LogActivity(c, ActivityLogInput{
		Action:       action,
		Category:     ActivityCategoryContract,
		EntitySchema: "sc_contract",
		EntityTable:  entity,
		EntityID:     &entityID,
		EntityCode:   entityCode,
		Description:  description,
		Detail:       detail,
		CompanyID:    companyID,
	})
}

// LogScCalendarActivity ...
func LogScCalendarActivity(c *gin.Context, entity string, action ActivityAction, entityCode string, description string, detail interface{}) error {
	return LogActivity(c, ActivityLogInput{
		Action:       action,
		Category:     ActivityCategoryCalendar,
		EntitySchema: "sc_calendar",
		EntityTable:  entity,
		EntityCode:   entityCode,
		Description:  description,
		Detail:       detail,
	})
}

// LogScAttendanceActivity ...
func LogScAttendanceActivity(c *gin.Context, category ActivityCategory, entity string, action ActivityAction, entityID *uuid.UUID, entityCode string, description string, detail interface{}) error {
	return LogActivity(c, ActivityLogInput{
		Action:       action,
		Category:     category,
		EntitySchema: "sc_attendance",
		EntityTable:  entity,
		EntityID:     entityID,
		EntityCode:   entityCode,
		Description:  description,
		Detail:       detail,
	})
}

// LogScAuthActivity ...
func LogScAuthActivity(c *gin.Context, entity string, action ActivityAction, entityID *uuid.UUID, entityCode string, description string, detail interface{}) error {
	in := ActivityLogInput{
		Action:       action,
		Category:     ActivityCategoryAuth,
		EntitySchema: "sc_auth",
		EntityTable:  entity,
		EntityID:     entityID,
		EntityCode:   entityCode,
		Description:  description,
		Detail:       detail,
	}

	if entityID != nil {
		in.UserID = *entityID
	}

	return LogActivity(c, in)
}

// LogScAssetsActivity ...
func LogScAssetsActivity(c *gin.Context, entity string, action ActivityAction, entityID uuid.UUID, entityCode string, description string, detail interface{}, companyID *uuid.UUID, officeID *uuid.UUID) error {
	return LogActivity(c, ActivityLogInput{
		Action:       action,
		Category:     ActivityCategoryAsset,
		EntitySchema: "sc_assets",
		EntityTable:  entity,
		EntityID:     &entityID,
		EntityCode:   entityCode,
		Description:  description,
		Detail:       detail,
		CompanyID:    companyID,
		OfficeID:     officeID,
	})
}

func nullIfEmpty(s string) interface{} {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}
