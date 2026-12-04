package utils

import (
	"errors"
	"fmt"

	"github.com/lib/pq"
)

type UniqueError struct {
	Table  string
	Column string
}

func (e UniqueError) Error() string { return fmt.Sprintf("unique_violation:%s.%s", e.Table, e.Column) }

var ErrUnique = errors.New("unique_violation")

// AsUnique ...
func AsUnique(err error) (UniqueError, bool) {
	var pqe *pq.Error
	if errors.As(err, &pqe) && string(pqe.Code) == "23505" {
		col := pqe.Constraint
		return UniqueError{Table: pqe.Table, Column: col}, true
	}
	var ue UniqueError
	if errors.As(err, &ue) {
		return ue, true
	}
	return UniqueError{}, false
}

// WrapUnique ...
func WrapUnique(table, column string) error {
	return UniqueError{Table: table, Column: column}
}
