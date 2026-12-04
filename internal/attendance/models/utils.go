package models

import (
	"sort"
	"time"
)

// normalizeDates ...
func normalizeDates(dates []time.Time) []time.Time {
	m := map[string]time.Time{}
	for _, d := range dates {
		dd := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
		m[dd.Format("2006-01-02")] = dd
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]time.Time, 0, len(keys))
	for _, k := range keys {
		out = append(out, m[k])
	}
	return out
}
