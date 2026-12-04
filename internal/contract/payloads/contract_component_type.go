package payloads

// CreateComponentTypeForm ...
type CreateComponentTypeForm struct {
	Code          string   `json:"code" binding:"required,max=64"`
	Name          string   `json:"name" binding:"required,max=255"`
	GroupCode     *string  `json:"group_code" binding:"omitempty,max=64"`
	DisplayGroup  *string  `json:"display_group" binding:"omitempty,max=64"`
	DisplayOrder  *int     `json:"display_order" binding:"omitempty"`
	CalcBasis     string   `json:"calc_basis" binding:"required,oneof=MONTHLY DAILY ONCE"`
	IsAddition    *bool    `json:"is_addition" binding:"omitempty"`
	Taxable       *bool    `json:"taxable" binding:"omitempty"`
	IsActive      *bool    `json:"is_active" binding:"omitempty"`
	DefaultAmount *float64 `json:"default_amount" binding:"omitempty,gte=0"`
	CurrencyCode  *string  `json:"currency_code" binding:"omitempty,len=3"`
	Note          *string  `json:"note" binding:"omitempty"`
}

// UpdateComponentTypeForm ...
type UpdateComponentTypeForm struct {
	Code          *string  `json:"code" binding:"omitempty,max=64"`
	Name          *string  `json:"name" binding:"omitempty,max=255"`
	GroupCode     *string  `json:"group_code" binding:"omitempty,max=64"`
	DisplayGroup  *string  `json:"display_group" binding:"omitempty,max=64"`
	DisplayOrder  *int     `json:"display_order" binding:"omitempty"`
	CalcBasis     *string  `json:"calc_basis" binding:"omitempty,oneof=MONTHLY DAILY ONCE"`
	IsAddition    *bool    `json:"is_addition" binding:"omitempty"`
	Taxable       *bool    `json:"taxable" binding:"omitempty"`
	IsActive      *bool    `json:"is_active" binding:"omitempty"`
	DefaultAmount *float64 `json:"default_amount" binding:"omitempty,gte=0"`
	CurrencyCode  *string  `json:"currency_code" binding:"omitempty,len=3"`
	Note          *string  `json:"note" binding:"omitempty"`
}
