package payloads

import "github.com/google/uuid"

// CreateEducationForm ...
type CreateEducationForm struct {
	UserID         uuid.UUID `json:"user_id" binding:"required"`
	Level          string    `json:"level" binding:"required,oneof=PRIMARY LOWER_SECONDARY UPPER_SECONDARY VOCATIONAL DIPLOMA BACHELOR MASTER DOCTORATE OTHER"`
	Institution    string    `json:"institution" binding:"required,max=255" db:"institution_name"`
	Location       *string   `json:"location" binding:"omitempty,max=255" db:"location"`
	Major          *string   `json:"major" binding:"omitempty,max=255"`
	Title          *string   `json:"title" binding:"omitempty,max=20"`
	EntryYear      *string   `json:"entry_year" binding:"omitempty" db:"entry_year"`
	GraduationYear *string   `json:"graduation_year" binding:"omitempty" db:"graduation_year"`
	GPA            *string   `json:"gpa" binding:"omitempty,max=20" db:"grade"`
}

// UpdateEducationForm ...
type UpdateEducationForm struct {
	UserID         *uuid.UUID `json:"user_id" binding:"omitempty"`
	Level          *string    `json:"level" binding:"omitempty,oneof=PRIMARY LOWER_SECONDARY UPPER_SECONDARY VOCATIONAL DIPLOMA BACHELOR MASTER DOCTORATE OTHER"`
	Institution    *string    `json:"institution" binding:"omitempty,max=255" db:"institution_name"`
	Location       *string    `json:"location" binding:"omitempty,max=255" db:"location"`
	Major          *string    `json:"major" binding:"omitempty,max=255"`
	Title          *string    `json:"title" binding:"omitempty,max=20"`
	EntryYear      *string    `json:"entry_year" binding:"omitempty" db:"entry_year"`
	GraduationYear *string    `json:"graduation_year" binding:"omitempty" db:"graduation_year"`
	GPA            *string    `json:"gpa" binding:"omitempty,max=20" db:"grade"`
}
