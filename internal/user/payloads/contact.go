package payloads

import "github.com/google/uuid"

// CreateContactForm ...
type CreateContactForm struct {
	UserID            uuid.UUID `json:"user_id" binding:"required"`
	PrimaryMail       *string   `json:"primary_mail" binding:"omitempty,email,max=255"`
	SecondaryMail     *string   `json:"secondary_mail" binding:"omitempty,email,max=255"`
	PrimaryPhone      *string   `json:"primary_phone" binding:"omitempty,max=20"`
	SecondaryPhone    *string   `json:"secondary_phone" binding:"omitempty,max=20"`
	HomePhone         *string   `json:"home_phone" binding:"omitempty,max=20"`
	EmergencyContact1 *string   `json:"emergency_contact_1" binding:"omitempty,max=20"`
	EmergencyContact2 *string   `json:"emergency_contact_2" binding:"omitempty,max=20"`
	EmergencyContact3 *string   `json:"emergency_contact_3" binding:"omitempty,max=20"`
}

// UpdateContactForm ...
type UpdateContactForm struct {
	UserID            *uuid.UUID `json:"user_id" binding:"omitempty"`
	PrimaryMail       *string    `json:"primary_mail" binding:"omitempty,email,max=255"`
	SecondaryMail     *string    `json:"secondary_mail" binding:"omitempty,email,max=255"`
	PrimaryPhone      *string    `json:"primary_phone" binding:"omitempty,max=20"`
	SecondaryPhone    *string    `json:"secondary_phone" binding:"omitempty,max=20"`
	HomePhone         *string    `json:"home_phone" binding:"omitempty,max=20"`
	EmergencyContact1 *string    `json:"emergency_contact_1" binding:"omitempty,max=20"`
	EmergencyContact2 *string    `json:"emergency_contact_2" binding:"omitempty,max=20"`
	EmergencyContact3 *string    `json:"emergency_contact_3" binding:"omitempty,max=20"`
}
