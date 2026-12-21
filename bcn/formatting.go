package bcn

import (
	"encoding"
	"fmt"
	"strings"
	"time"
)

// Flag reads BCN's yes/no words: "derogado" and "no derogado", "si" and "no", and so on.
type Flag bool

func (f *Flag) UnmarshalText(b []byte) error {
	switch s := strings.TrimSpace(string(b)); {
	case s == "":
		*f = false
	case s == "no" || strings.HasPrefix(s, "no "):
		*f = false
	default:
		*f = true
	}
	return nil
}

// Date reads every date format BCN sends: "2026-11-27", "27-NOV-2026" (Spanish month
// codes, the search and committee norms services), "27-11-2026" (the summaries service) and RFC 3339 (the bill alterations service).
// An empty value leaves the zero time. It does not embed time.Time: that would bring
// its UnmarshalJSON along, which wins over UnmarshalText and rejects plain dates.
type Date struct{ t time.Time }

var (
	_ encoding.TextUnmarshaler = (*Date)(nil)
	_ encoding.TextMarshaler   = Date{}
)

var spanishMonths = strings.NewReplacer(
	"ENE", "Jan", "FEB", "Feb", "MAR", "Mar", "ABR", "Apr", "MAY", "May", "JUN", "Jun",
	"JUL", "Jul", "AGO", "Aug", "SEP", "Sep", "SET", "Sep", "OCT", "Oct", "NOV", "Nov", "DIC", "Dec",
)

var dateLayouts = []string{time.DateOnly, "02-Jan-2006", "02-01-2006", time.RFC3339}

func (d *Date) UnmarshalText(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "" {
		*d = Date{}
		return nil
	}
	s = spanishMonths.Replace(strings.ToUpper(s))
	for _, layout := range dateLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			d.t = t
			return nil
		}
	}
	return fmt.Errorf("bcn: unknown date format %q", b)
}

// MarshalText always writes "2006-01-02", or "" for the zero date.
func (d Date) MarshalText() ([]byte, error) {
	if d.t.IsZero() {
		return []byte{}, nil
	}
	return []byte(d.t.Format(time.DateOnly)), nil
}

func (d Date) Time() time.Time             { return d.t }
func (d Date) IsZero() bool                { return d.t.IsZero() }
func (d Date) Format(layout string) string { return d.t.Format(layout) }
