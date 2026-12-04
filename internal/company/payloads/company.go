package payloads

import "github.com/google/uuid"

// CreateCompanyForm ...
type CreateCompanyForm struct {
	Name           string     `json:"name" binding:"required,min=2,max=255"`
	Description    *string    `json:"description" binding:"omitempty,max=2000"`
	LogoURL        *string    `json:"logo_url" binding:"omitempty,url"`
	FoundationYear *int       `json:"foundation_year" binding:"omitempty,min=1800,max=3000"`
	WebsiteURL     *string    `json:"website_url" binding:"omitempty,url"`
	Industry       string     `json:"industry" binding:"required,min=2,max=100"`
	Status         *string    `json:"status" binding:"omitempty,oneof=active inactive suspended archived"`
	OwnerID        *uuid.UUID `json:"owner_id" binding:"omitempty"`
}

// UpdateCompanyForm ...
type UpdateCompanyForm struct {
	Name           *string    `json:"name" binding:"omitempty,min=2,max=255"`
	Description    *string    `json:"description" binding:"omitempty,max=2000"`
	LogoURL        *string    `json:"logo_url" binding:"omitempty,url"`
	FoundationYear *int       `json:"foundation_year" binding:"omitempty,min=1800,max=3000"`
	WebsiteURL     *string    `json:"website_url" binding:"omitempty,url"`
	Industry       *string    `json:"industry" binding:"omitempty,min=2,max=100"`
	Status         *string    `json:"status" binding:"omitempty,oneof=active inactive suspended archived"`
	OwnerID        *uuid.UUID `json:"owner_id" binding:"omitempty"`
}
