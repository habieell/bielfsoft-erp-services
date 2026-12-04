package payloads

import "github.com/google/uuid"

// CreateDocumentForm ...
type CreateDocumentForm struct {
	UserID         uuid.UUID `json:"user_id" binding:"required"`
	DocumentType   string    `json:"document_type" binding:"required,oneof=KTP NPWP BPJS_KESEHATAN BPJS_KETENAGAKERJAAN SIM PASSPORT KARTU_KELUARGA IJAZAH_TERAKHIR TRANSKRIP_NILAI OTHER"`
	DocumentNumber string    `json:"document_number" binding:"required,max=100"`
	FileURL        *string   `json:"file_url" binding:"omitempty"`
}

// UpdateDocumentForm ...
type UpdateDocumentForm struct {
	UserID         *uuid.UUID `json:"user_id" binding:"omitempty"`
	DocumentType   *string    `json:"document_type" binding:"omitempty,oneof=KTP NPWP BPJS_KESEHATAN BPJS_KETENAGAKERJAAN SIM PASSPORT KARTU_KELUARGA IJAZAH_TERAKHIR TRANSKRIP_NILAI OTHER"`
	DocumentNumber *string    `json:"document_number" binding:"omitempty,max=100"`
	FileURL        *string    `json:"file_url" binding:"omitempty"`
}
