package payloads

import (
	"bytes"
	"time"
)

// Date ...
type Date struct{ time.Time }

// UnmarshalJSON ...
func (d *Date) UnmarshalJSON(b []byte) error {
	b = bytes.Trim(b, `"`)
	if len(b) == 0 {
		d.Time = time.Time{}
		return nil
	}
	if t, err := time.Parse("2006-01-02", string(b)); err == nil {
		d.Time = t.UTC()
		return nil
	}
	if t, err := time.Parse(time.RFC3339, string(b)); err == nil {
		d.Time = t.UTC()
		return nil
	}
	_, err := time.Parse("2006-01-02", string(b))
	return err
}

// Ptr ...
func (d *Date) Ptr() *time.Time {
	if d == nil {
		return nil
	}
	t := d.Time
	return &t
}
