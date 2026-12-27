package domain

import (
	"encoding/json/jsontext"
	"time"
)

// Date is a calendar day without a time zone, for example 2026-12-01. Dates
// sort as strings.
//
// Encoding does not check the form. A date that can be unknown is a *Date.
type Date string

// UnmarshalJSONFrom accepts real days in the one form.
func (d *Date) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	text, err := decodeString(dec, "Date")
	if err != nil {
		return err
	}
	if _, err := time.Parse(time.DateOnly, text); err != nil {
		// The error of the time package is left out, because it repeats the text.
		return &ValueError{Type: "Date", Problem: "must be a day of the calendar as YYYY-MM-DD"}
	}
	*d = Date(text)
	return nil
}
