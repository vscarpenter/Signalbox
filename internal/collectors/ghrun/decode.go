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

// decodeObject is decode for an object that must have all the members, though
// they can be null. decode alone cannot tell the two apart.
func decodeObject(data []byte, value any, members ...string) error {
	var found map[string]jsontext.Value
	if err := decode(data, &found); err != nil {
		return err
	}
	for _, member := range members {
		if _, ok := found[member]; !ok {
			return errors.New("the member " + member + " is missing")
		}
	}
	return decode(data, value)
}
