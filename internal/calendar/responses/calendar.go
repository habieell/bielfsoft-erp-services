package responses

import (
	"time"
)

// DayQuery ...
type DayQuery struct {
	Search            string
	Year              *int
	Month             *int
	From              *time.Time
	To                *time.Time
	IsWorkingDay      *bool
	IsHoliday         *bool
	IsNationalHoliday *bool
	IsJointLeave      *bool
	IsWeekend         *bool
	Type              string
	Sort              string
	Order             string
	Page              int
	PerPage           int
}

// YearQuery ...
type YearQuery struct {
	Search  string
	Sort    string
	Order   string
	Page    int
	PerPage int
}

// Day ...
type Day struct {
	Date              time.Time `db:"date" json:"date"`
	Year              int       `db:"year" json:"year"`
	Month             int       `db:"month" json:"month"`
	Day               int       `db:"day" json:"day"`
	DayOfWeek         int       `db:"day_of_week" json:"day_of_week"`
	DayName           string    `json:"day_name"`
	IsWeekend         bool      `db:"is_weekend" json:"is_weekend"`
	IsWorkingDay      bool      `db:"is_working_day" json:"is_working_day"`
	IsHoliday         bool      `db:"is_holiday" json:"is_holiday"`
	IsNationalHoliday bool      `db:"is_national_holiday" json:"is_national_holiday"`
	IsJointLeave      bool      `db:"is_joint_leave" json:"is_joint_leave"`
	Description       string    `db:"description" json:"description"`
	Source            string    `db:"source" json:"source"`
	Ref               string    `db:"ref" json:"ref"`
	CreatedAt         time.Time `db:"created_at" json:"created_at"`
	UpdatedAt         time.Time `db:"updated_at" json:"updated_at"`
}

// YearSummary ...
type YearSummary struct {
	Year             int `db:"year" json:"year"`
	TotalDays        int `db:"total_days" json:"total_days"`
	WorkingDays      int `db:"working_days" json:"working_days"`
	Holidays         int `db:"holidays" json:"holidays"`
	NationalHolidays int `db:"national_holidays" json:"national_holidays"`
	JointLeaves      int `db:"joint_leaves" json:"joint_leaves"`
}
