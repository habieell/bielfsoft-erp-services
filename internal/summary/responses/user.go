package responses

type UserSummary struct {
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`

	Users UserSummaryGroup            `json:"users"`
	Roles map[string]UserSummaryGroup `json:"roles"`
}

type UserSummaryGroup struct {
	Total    int64 `json:"total"`
	Active   int64 `json:"active"`
	Inactive int64 `json:"inactive"`
}
