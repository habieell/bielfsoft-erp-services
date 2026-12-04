package models

import (
	"context"
	"strings"
	"time"

	"example.com/jkerp/erp/backend/db"
	"example.com/jkerp/erp/backend/internal/summary/responses"
	"example.com/jkerp/erp/backend/utils"
)

type UserSummaryModel struct{ Cache utils.Cache }

func NewUserSummaryModel(cache utils.Cache) *UserSummaryModel {
	return &UserSummaryModel{Cache: cache}
}

const UserSummaryPrefix = "summary_user"

func (m UserSummaryModel) GetSummary(ctx context.Context, start, end time.Time) (responses.UserSummary, error) {
	key := utils.ListKey(
		UserSummaryPrefix,
		start.Format("2006-01-02"),
		end.Format("2006-01-02"),
	)

	var cached responses.UserSummary
	if ok, _ := m.Cache.GetJSON(ctx, key, &cached); ok {
		return cached, nil
	}

	var usersActive, usersInactive int64
	err := db.GetDB().Db.QueryRowContext(ctx, `
SELECT
  COUNT(1) FILTER (WHERE a.is_active = TRUE)  AS active,
  COUNT(1) FILTER (WHERE a.is_active = FALSE) AS inactive
FROM sc_user.users u
JOIN sc_auth.auth a ON a.id = u.auth_id
`).Scan(&usersActive, &usersInactive)
	if err != nil {
		return responses.UserSummary{}, err
	}
	usersTotal := usersActive + usersInactive

	roles := map[string]responses.UserSummaryGroup{
		"admin":    {Total: 0, Active: 0, Inactive: 0},
		"hr":       {Total: 0, Active: 0, Inactive: 0},
		"finance":  {Total: 0, Active: 0, Inactive: 0},
		"employee": {Total: 0, Active: 0, Inactive: 0},
	}

	rows, err := db.GetDB().Db.QueryContext(ctx, `
SELECT LOWER(a.role::text) AS role, a.is_active, COUNT(1) AS total
FROM sc_auth.auth a
GROUP BY LOWER(a.role::text), a.is_active
`)
	if err != nil {
		return responses.UserSummary{}, err
	}
	defer func() { _ = rows.Close() }()

	for rows.Next() {
		var role string
		var isActive bool
		var total int64
		if err := rows.Scan(&role, &isActive, &total); err != nil {
			return responses.UserSummary{}, err
		}

		role = strings.ToLower(strings.TrimSpace(role))
		if role == "" {
			continue
		}

		g, ok := roles[role]
		if !ok {
			g = responses.UserSummaryGroup{Total: 0, Active: 0, Inactive: 0}
		}

		g.Total += total
		if isActive {
			g.Active += total
		} else {
			g.Inactive += total
		}

		roles[role] = g
	}
	if err := rows.Err(); err != nil {
		return responses.UserSummary{}, err
	}

	out := responses.UserSummary{
		StartDate: start.Format("2006-01-02"),
		EndDate:   end.Format("2006-01-02"),
		Users: responses.UserSummaryGroup{
			Total:    usersTotal,
			Active:   usersActive,
			Inactive: usersInactive,
		},
		Roles: roles,
	}

	_ = m.Cache.SetJSON(ctx, key, out, utils.WithJitter(30*time.Second, 10))
	return out, nil
}
