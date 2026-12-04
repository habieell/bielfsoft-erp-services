package payloads

import "github.com/google/uuid"

// CreateFamilyForm ...
type CreateFamilyForm struct {
	UserID             uuid.UUID `json:"user_id" binding:"required"`
	Relation           string    `json:"relation" binding:"required,oneof=SPOUSE CHILD PARENT SIBLING OTHER"`
	Name               string    `json:"name" binding:"required,max=100"`
	BirthDate          *string   `json:"birth_date" binding:"omitempty"`
	MaritalDate        *string   `json:"marital_date" binding:"omitempty"`
	Gender             *string   `json:"gender" binding:"omitempty,oneof=M F"`
	Phone              *string   `json:"phone" binding:"omitempty,max=20"`
	LastEducationLevel *string   `json:"last_education_level" binding:"omitempty,oneof=PRIMARY LOWER_SECONDARY UPPER_SECONDARY VOCATIONAL DIPLOMA BACHELOR MASTER DOCTORATE OTHER"`
	LastEducationMajor *string   `json:"last_education_major" binding:"omitempty,max=255"`
	Occupation         *string   `json:"occupation" binding:"omitempty,max=100"`
	Position           *string   `json:"position" binding:"omitempty,max=100"`
	IsDependent        *bool     `json:"is_dependent" binding:"omitempty"`
}

// UpdateFamilyForm ...
type UpdateFamilyForm struct {
	UserID             *uuid.UUID `json:"user_id" binding:"omitempty"`
	Relation           *string    `json:"relation" binding:"omitempty,oneof=SPOUSE CHILD PARENT SIBLING OTHER"`
	Name               *string    `json:"name" binding:"omitempty,max=100"`
	BirthDate          *string    `json:"birth_date" binding:"omitempty"`
	MaritalDate        *string    `json:"marital_date" binding:"omitempty"`
	Gender             *string    `json:"gender" binding:"omitempty,oneof=M F"`
	Phone              *string    `json:"phone" binding:"omitempty,max=20"`
	LastEducationLevel *string    `json:"last_education_level" binding:"omitempty,oneof=PRIMARY LOWER_SECONDARY UPPER_SECONDARY VOCATIONAL DIPLOMA BACHELOR MASTER DOCTORATE OTHER"`
	LastEducationMajor *string    `json:"last_education_major" binding:"omitempty,max=255"`
	Occupation         *string    `json:"occupation" binding:"omitempty,max=100"`
	Position           *string    `json:"position" binding:"omitempty,max=100"`
	IsDependent        *bool      `json:"is_dependent" binding:"omitempty"`
}
