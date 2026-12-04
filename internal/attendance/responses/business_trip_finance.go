package responses

import (
	"time"

	"github.com/google/uuid"
)

// BusinessTripFinanceQuery ...
type BusinessTripFinanceQuery struct {
	Search   string     `json:"-"`
	Status   string     `json:"-"`
	FromDate *time.Time `json:"-"`
	ToDate   *time.Time `json:"-"`
	Sort     string     `json:"-"`
	Order    string     `json:"-"`
	Page     int        `json:"-"`
	PerPage  int        `json:"-"`
}

// BusinessTripFinancePaymentQueueQuery ...
type BusinessTripFinancePaymentQueueQuery struct {
	FinanceID uuid.UUID
	Search    string
	FromDate  *time.Time
	ToDate    *time.Time
	Sort      string
	Order     string
	Page      int
	PerPage   int
}
