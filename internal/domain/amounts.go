package domain

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
)

// MicroUSD is an amount of money in millionths of a US dollar: 1.25 dollars is
// MicroUSD(1250000). Storage and JSON hold the same integer.
//
// Decoding accepts 0 to 2^53 - 1. Encoding does not check the range, which
// only a sum can leave.
type MicroUSD int64

func (m *MicroUSD) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	n, err := decodeInteger(dec, "MicroUSD")
	if err != nil {
		return err
	}
	*m = MicroUSD(n)
	return nil
}

// TokenCounts is the number of tokens in each of the four classes. A source
// that cannot tell cache tokens apart reports 0 for both cache classes.
//
// Decoding needs all four members and accepts 0 to 2^53 - 1 for each.
type TokenCounts struct {
	Input      int64 `json:"input"` // not read from a cache
	Output     int64 `json:"output"`
	CacheRead  int64 `json:"cacheRead"`
	CacheWrite int64 `json:"cacheWrite"`
}

func (c *TokenCounts) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	// KindInvalid means that the text ends or breaks here. The read below then
	// returns the reason.
	if kind := dec.PeekKind(); kind != '{' && kind != jsontext.KindInvalid {
		return &ValueError{Type: "TokenCounts", Problem: "must be an object"}
	}
	// The pointers tell a class that is missing from one that is 0.
	var members struct {
		Input      *tokenCount `json:"input"`
		Output     *tokenCount `json:"output"`
		CacheRead  *tokenCount `json:"cacheRead"`
		CacheWrite *tokenCount `json:"cacheWrite"`
	}
	if err := json.UnmarshalDecode(dec, &members); err != nil {
		return err
	}
	names := []string{"input", "output", "cacheRead", "cacheWrite"}
	for i, count := range []*tokenCount{members.Input, members.Output, members.CacheRead, members.CacheWrite} {
		if count == nil {
			return &ValueError{Type: "TokenCounts", Problem: `must have a number as its member "` + names[i] + `"`}
		}
	}
	*c = TokenCounts{
		Input:      int64(*members.Input),
		Output:     int64(*members.Output),
		CacheRead:  int64(*members.CacheRead),
		CacheWrite: int64(*members.CacheWrite),
	}
	return nil
}

// tokenCount decodes one class.
type tokenCount int64

func (n *tokenCount) UnmarshalJSONFrom(dec *jsontext.Decoder) error {
	count, err := decodeInteger(dec, "TokenCounts")
	*n = tokenCount(count)
	return err
}
