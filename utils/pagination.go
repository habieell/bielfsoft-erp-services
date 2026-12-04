package utils

// PageParams ...
type PageParams struct {
	Page    int
	PerPage int
	Sort    string
	Order   string
}

// PageMeta ...
type PageMeta struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
	HasNext    bool  `json:"has_next"`
	HasPrev    bool  `json:"has_prev"`
}

// NormalizePage ...
func NormalizePage(p, pp int) (int, int) {
	if p < 1 {
		p = 1
	}
	if pp <= 0 {
		pp = 20
	}
	if pp > 200 {
		pp = 200
	}
	return p, pp
}

// Paginate ...
func Paginate(total int64, p PageParams) (limit, offset int, meta PageMeta) {
	if p.Page <= 0 || p.PerPage <= 0 {
		perPage := int(total)
		if perPage <= 0 {
			perPage = 1
		}
		limit = perPage
		offset = 0
		meta = PageMeta{
			Page:       1,
			PerPage:    perPage,
			Total:      total,
			TotalPages: 1,
			HasNext:    false,
			HasPrev:    false,
		}
		return
	}

	page, perPage := NormalizePage(p.Page, p.PerPage)
	limit = perPage
	offset = (page - 1) * perPage
	totalPages := int((total + int64(perPage) - 1) / int64(perPage))
	if totalPages == 0 {
		totalPages = 1
	}
	meta = PageMeta{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
		HasNext:    page < totalPages,
		HasPrev:    page > 1,
	}
	return
}
