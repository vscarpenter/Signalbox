// Package domain holds the types of the wire contract, which
// tasks/wire-contract-v1/spec.md defines.
//
// The primitives are ids, timestamps, dates and money. Each has one JSON form,
// and all but dates have one storage form. The other types of the contract are
// enums, which are strings from a fixed list, and structs.
//
// JSON goes through encoding/json/v2 with its default options. The decoder of a
// primitive or of TokenCounts refuses a value that breaks a rule, and null as
// well. The other types have no decoder of their own: an enum keeps any text,
// and null in a member that is no pointer gives its zero value without an error.
// A nullable field is a pointer, which the JSON package sets to nil by itself.
package domain

import (
	"encoding/json/jsontext"
	"strconv"
)

// maxInteger is the largest integer on the wire, 2^53 - 1. A JavaScript number
// holds every integer up to it exactly.
const maxInteger = 1<<53 - 1

// ValueError says that a value from outside breaks the rule of a wire type.
// Inside an error of the JSON package, errors.As finds it.
//
// It does not repeat the value, because a sender can put anything into a
// field, a secret too, and errors reach logs and responses.
type ValueError struct {
	Type    string // the name of the wire type, for example "TaskID"
	Problem string // the rule that the value breaks, for example "must be a string"
}

func (e *ValueError) Error() string { return "invalid " + e.Type + ": " + e.Problem }

// decodeString reads one whole JSON value for the type typeName. It must be a string.
func decodeString(dec *jsontext.Decoder, typeName string) (string, error) {
	value, err := dec.ReadValue()
	if err != nil {
		return "", err
	}
	if value.Kind() != '"' {
		return "", &ValueError{Type: typeName, Problem: "must be a string"}
	}
	text, err := jsontext.AppendUnquote(nil, value)
	return string(text), err
}

// decodeInteger reads a JSON integer from 0 to maxInteger for a value of the
// type typeName.
func decodeInteger(dec *jsontext.Decoder, typeName string) (int64, error) {
	value, err := dec.ReadValue()
	if err != nil {
		return 0, err
	}
	// ParseInt takes nothing but digits and a sign, so it refuses a fraction,
	// an exponent, quotes and every JSON value that is not a number.
	n, err := strconv.ParseInt(string(value), 10, 64)
	if err != nil || n < 0 || n > maxInteger {
		return 0, &ValueError{Type: typeName, Problem: "must be an integer from 0 to 2^53 - 1 without a fraction, an exponent or quotes"}
	}
	return n, nil
}
