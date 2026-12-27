package domain

import (
	"encoding/json/jsontext"
	"time"
)

// timestampLayout is the wire form. It is for a time in UTC, because its Z is
// a plain letter.
const timestampLayout = "2006-01-02T15:04:05.000Z"

// Timestamp is an instant with millisecond precision. On the wire it is RFC
// 3339 in UTC with three fraction digits, for example 2026-12-26T16:29:03.250Z.
// In storage it is an integer, the Unix time in milliseconds.
//
// It does not give its value out as a time.Time, so that no query binds one:
// the SQLite driver would store it in a text form that does not sort.
type Timestamp struct{ unixMilli int64 }

// NewTimestamp returns the instant of t. It cuts off what is finer than a
// millisecond.
func NewTimestamp(t time.Time) Timestamp { return Timestamp{t.UnixMilli()} }

// TimestampFromUnixMilli returns the instant that storage holds as milli.
func TimestampFromUnixMilli(milli int64) Timestamp { return Timestamp{milli} }

// UnixMilli returns the storage form.
func (t Timestamp) UnixMilli() int64 { return t.unixMilli }

// String returns the wire form.
func (t Timestamp) String() string { return t.utc().Format(timestampLayout) }

func (t Timestamp) utc() time.Time { return time.UnixMilli(t.unixMilli).UTC() }

// check returns an error when the wire form, with its four digits for the
// year, cannot hold t.
func (t Timestamp) check() error {
	if year := t.utc().Year(); year < 0 || year > 9999 {
		return &ValueError{Type: "Timestamp", Problem: "must be in a year from 0 to 9999 in UTC"}
	}
	return nil
}

func (t Timestamp) MarshalJSONTo(enc *jsontext.Encoder) error {
	if err := t.check(); err != nil {
		return err
	}
	return enc.WriteToken(jsontext.String(t.String()))
}

// UnmarshalJSONFrom accepts any offset from UTC.
func (t *Timestamp) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	text, err := decodeString(dec, "Timestamp")
	if err != nil {
		return err
	}
	instant, err := time.Parse(time.RFC3339, text)
	if err != nil {
		// The error of the time package is left out, because it repeats the text.
		return &ValueError{Type: "Timestamp", Problem: "must be an RFC 3339 time with a zone"}
	}
	decoded := NewTimestamp(instant)
	if err := decoded.check(); err != nil {
		return err
	}
	*t = decoded
	return nil
}
