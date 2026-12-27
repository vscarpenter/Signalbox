package ghrun

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
)

// decode reads data, which has to be one whole JSON value, into value. A member
// that is there twice is an error. The message of the decoder is dropped,
// because it can quote what gh printed.
func decode(data []byte, value any) error {
	if err := json.Unmarshal(data, value); err != nil {
		return errors.New("this is not the JSON that was asked for")
	}
	return nil
}

// decodeObject is decode for an object that must have all the members, and none
// of them null. decode alone takes a member that is missing or null for a zero
// value.
func decodeObject(data []byte, value any, members ...string) error {
	var found map[string]jsontext.Value
	if err := decode(data, &found); err != nil {
		return err
	}
	for _, member := range members {
		value, ok := found[member]
		if !ok || isNull(value) {
			return errors.New("the member " + member + " is missing or null")
		}
	}
	return decode(data, value)
}

func isNull(value jsontext.Value) bool { return value.Kind() == jsontext.KindNull }
