package domain

import (
	"encoding/json/jsontext"
	"reflect"
	"strings"
	"uuid"
)

// An id is a type prefix, an underscore and a UUID version 7, for example
// task_01a2b32f-2d92-7000-8000-000000000002. In simulate mode the marker sim-
// stands in front. The marker is part of the id: with it and without it are
// two ids. Only an IDGenerator makes new ids; text from outside becomes an id
// through a parser or a JSON decoder.
type (
	RepoID       string // a registered repository
	TaskID       string // a task card
	SessionID    string // an agent session
	CheckID      string // a check proof
	EscalationID string // an escalation
	HoldID       string // a hold
	EventID      string // a timeline event
	CommandID    string // a control command
)

const simulatedMarker = "sim-"

// entityID is any of the id types.
type entityID interface {
	~string
	prefix() string // without the underscore
}

func (RepoID) prefix() string       { return "repo" }
func (TaskID) prefix() string       { return "task" }
func (SessionID) prefix() string    { return "ses" }
func (CheckID) prefix() string      { return "chk" }
func (EscalationID) prefix() string { return "esc" }
func (HoldID) prefix() string       { return "hold" }
func (EventID) prefix() string      { return "evt" }
func (CommandID) prefix() string    { return "cmd" }

// The parsers accept an id with the marker and without it, in the one spelling
// that a generator writes. The error is a *ValueError.

func ParseRepoID(s string) (RepoID, error)             { return parseID[RepoID](s) }
func ParseTaskID(s string) (TaskID, error)             { return parseID[TaskID](s) }
func ParseSessionID(s string) (SessionID, error)       { return parseID[SessionID](s) }
func ParseCheckID(s string) (CheckID, error)           { return parseID[CheckID](s) }
func ParseEscalationID(s string) (EscalationID, error) { return parseID[EscalationID](s) }
func ParseHoldID(s string) (HoldID, error)             { return parseID[HoldID](s) }
func ParseEventID(s string) (EventID, error)           { return parseID[EventID](s) }
func ParseCommandID(s string) (CommandID, error)       { return parseID[CommandID](s) }

func (id *RepoID) UnmarshalJSONFrom(dec *jsontext.Decoder) error       { return decodeID(dec, id) }
func (id *TaskID) UnmarshalJSONFrom(dec *jsontext.Decoder) error       { return decodeID(dec, id) }
func (id *SessionID) UnmarshalJSONFrom(dec *jsontext.Decoder) error    { return decodeID(dec, id) }
func (id *CheckID) UnmarshalJSONFrom(dec *jsontext.Decoder) error      { return decodeID(dec, id) }
func (id *EscalationID) UnmarshalJSONFrom(dec *jsontext.Decoder) error { return decodeID(dec, id) }
func (id *HoldID) UnmarshalJSONFrom(dec *jsontext.Decoder) error       { return decodeID(dec, id) }
func (id *EventID) UnmarshalJSONFrom(dec *jsontext.Decoder) error      { return decodeID(dec, id) }
func (id *CommandID) UnmarshalJSONFrom(dec *jsontext.Decoder) error    { return decodeID(dec, id) }

func decodeID[T entityID](dec *jsontext.Decoder, id *T) error {
	text, err := decodeString(dec, idTypeName[T]())
	if err != nil {
		return err
	}
	parsed, err := parseID[T](text)
	if err != nil {
		return err
	}
	*id = parsed
	return nil
}

func parseID[T entityID](s string) (T, error) {
	var none T
	prefix := none.prefix() + "_"
	uuidText, found := strings.CutPrefix(strings.TrimPrefix(s, simulatedMarker), prefix)
	if !found {
		return none, &ValueError{Type: idTypeName[T](), Problem: `must begin with "` + prefix + `" or "` + simulatedMarker + prefix + `"`}
	}
	if !isCanonicalV7(uuidText) {
		return none, &ValueError{Type: idTypeName[T](), Problem: "must end in a version 7 UUID in lower case with hyphens"}
	}
	return T(s), nil
}

// isCanonicalV7 reports whether s is a version 7 UUID as UUID.String prints
// it. uuid.Parse reads other spellings of the same UUID as well, and two
// strings must never name one id.
func isCanonicalV7(s string) bool {
	id, err := uuid.Parse(s)
	return err == nil && id.String() == s && id[6]>>4 == uuidVersion && id[8]>>6 == uuidVariant
}

func idTypeName[T entityID]() string { return reflect.TypeFor[T]().Name() }
