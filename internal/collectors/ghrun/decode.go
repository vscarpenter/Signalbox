package ghrun

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"slices"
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

// nullable are the members that are null when GitHub knows no such thing: a
// deleted account, a merge that did not happen, a commit without checks, a check
// that has not started or ended.
var nullable = []string{"headRepositoryOwner", "author", "mergedAt", "mergedBy", "closedAt", "statusCheckRollup",
	"conclusion", "startedAt"}

// decodeObject is decode for an object that must have all the members, and none
// of them null unless it is one of nullable. decode alone takes a member that is
// missing or null for a zero value.
func decodeObject(data []byte, value any, members ...string) error {
	var found map[string]jsontext.Value
	if err := decode(data, &found); err != nil {
		return err
	}
	for _, member := range members {
		value, ok := found[member]
		if !ok || isNull(value) && !slices.Contains(nullable, member) {
			return errors.New("the member " + member + " is missing or null")
		}
	}
	return decode(data, value)
}

func isNull(value jsontext.Value) bool { return value.Kind() == jsontext.KindNull }
