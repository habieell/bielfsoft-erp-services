package payloads

// CreateAssetFileForm ...
type CreateAssetFileForm struct {
	AssetID     string `form:"asset_id" binding:"required"`
	FileType    string `form:"file_type" binding:"required,oneof=INVOICE WARRANTY HANDOVER_FORM PHOTO OTHER"`
	Description string `form:"description"`
}

// UpdateAssetFileForm ...
type UpdateAssetFileForm struct {
	AssetID     string `form:"asset_id"`
	FileType    string `form:"file_type" binding:"omitempty,oneof=INVOICE WARRANTY HANDOVER_FORM PHOTO OTHER"`
	Description string `form:"description"`
}
