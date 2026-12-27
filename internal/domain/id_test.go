package domain

import (
	"strings"
	"testing"
)

// The UUID of the examples in the wire spec, and its id of a repository.
const (
	exampleUUID   = "01a2b32f-2d92-7000-8000-000000000001"
	exampleRepoID = "repo_" + exampleUUID
)

// idType is one id type with its functions on plain strings, so that one
// table covers all of them.
type idType struct {
	name   string
	prefix string
	next   func(*IDGenerator) string
	parse  func(string) (string, error)
	decode func(t *testing.T, jsonText string) (string, error)
}

func idTypeOf[T ~string](name, prefix string, next func(*IDGenerator) T, parse func(string) (T, error)) idType {
	return idType{
		name:   name,
		prefix: prefix,
		next:   func(g *IDGenerator) string { return string(next(g)) },
		parse: func(s string) (string, error) {
			id, err := parse(s)
			return string(id), err
		},
		decode: func(t *testing.T, jsonText string) (string, error) {
			t.Helper()
			id, err := decodeOver(T("before"), jsonText)
			if err != nil && id != "before" {
				t.Errorf("%s: the target is %q after an error, want it unchanged", jsonText, id)
			}
			return string(id), err
		},
	}
}

var idTypes = []idType{
	idTypeOf("RepoID", "repo", (*IDGenerator).NewRepoID, ParseRepoID),
	idTypeOf("TaskID", "task", (*IDGenerator).NewTaskID, ParseTaskID),
	idTypeOf("SessionID", "ses", (*IDGenerator).NewSessionID, ParseSessionID),
	idTypeOf("CheckID", "chk", (*IDGenerator).NewCheckID, ParseCheckID),
	idTypeOf("EscalationID", "esc", (*IDGenerator).NewEscalationID, ParseEscalationID),
	idTypeOf("HoldID", "hold", (*IDGenerator).NewHoldID, ParseHoldID),
	idTypeOf("EventID", "evt", (*IDGenerator).NewEventID, ParseEventID),
	idTypeOf("CommandID", "cmd", (*IDGenerator).NewCommandID, ParseCommandID),
}

// wantIDRefused checks that the parser and the decoder both refuse id, and
// returns the two error texts.
func wantIDRefused(t *testing.T, of idType, id string) [2]string {
	t.Helper()
	_, parseErr := of.parse(id)
	wantRefused(t, parseErr, of.name, id)
	_, decodeErr := of.decode(t, encode(t, id))
	wantRefused(t, decodeErr, of.name, id)
	if parseErr == nil || decodeErr == nil {
		return [2]string{}
	}
	return [2]string{parseErr.Error(), decodeErr.Error()}
}

func TestParseID(t *testing.T) {
	t.Run("should_reject_id_when_prefix_does_not_match_its_type", testForeignPrefix)
	t.Run("should_reject_id_when_uuid_part_is_not_canonical", testNotCanonical)
	t.Run("should_reject_id_when_json_is_not_a_string", func(t *testing.T) {
		texts := []string{`null`, `17`, `true`, `{}`, `["` + exampleUUID + `"]`}
		wantDecodeRefused(t, TaskID("before"), "TaskID", texts)
		for _, text := range texts {
			if _, err := decodeOver(TaskID(""), text); err == nil || !strings.Contains(err.Error(), "must be a string") {
				t.Errorf("%s: error = %v, want one that asks for a string", text, err)
			}
		}
	})
	t.Run("should_return_the_same_text_when_id_is_canonical", func(t *testing.T) {
		for _, of := range idTypes {
			for _, id := range []string{of.prefix + "_" + exampleUUID, "sim-" + of.prefix + "_" + exampleUUID} {
				if got, err := of.parse(id); err != nil || got != id {
					t.Errorf("parse %s = %q, %v", id, got, err)
				}
				got, err := of.decode(t, encode(t, id))
				if err != nil || got != id {
					t.Errorf("decode %s = %q, %v", id, got, err)
				}
			}
		}
	})
	t.Run("should_read_the_id_when_its_json_text_has_an_escape", func(t *testing.T) {
		const want = "task_" + exampleUUID
		if got, err := decodeOver(TaskID(""), `"\u0074ask_`+exampleUUID+`"`); err != nil || got != want {
			t.Errorf("decoded = %q, %v, want %q", got, err, want)
		}
	})
}

func testForeignPrefix(t *testing.T) {
	prefixes := []string{"aud", "", "sim", "sim-", "ta", "tasks"} // aud is reserved, and no wire type has it
	for _, of := range idTypes {
		prefixes = append(prefixes, of.prefix, strings.ToUpper(of.prefix))
	}
	for _, of := range idTypes {
		for _, prefix := range prefixes {
			if prefix == of.prefix {
				continue
			}
			for _, errText := range wantIDRefused(t, of, prefix+"_"+exampleUUID) {
				if !strings.Contains(errText, `"`+of.prefix+`_"`) {
					t.Errorf("%s from prefix %q: error = %q, want one that names the prefix %s_", of.name, prefix, errText, of.prefix)
				}
			}
		}
	}
}

func testNotCanonical(t *testing.T) {
	ids := []string{
		"",
		"task_",
		"task" + exampleUUID,
		"task_" + strings.ToUpper(exampleUUID),
		"task_{" + exampleUUID + "}",
		"task_urn:uuid:" + exampleUUID,
		"task_" + strings.ReplaceAll(exampleUUID, "-", ""),
		"task_" + exampleUUID[1:],
		"task_" + exampleUUID + "0",
		"task_" + exampleUUID + "\n",
		" task_" + exampleUUID,
		"task_ " + exampleUUID,
		"task_01a2b32f-2d92-7000-8000-00000000000g",
		"task_01a2b32f-2d92-4000-8000-000000000001", // version 4
		"task_01a2b32f-2d92-7000-7000-000000000001", // the variants beside the right one
		"task_01a2b32f-2d92-7000-c000-000000000001",
		"task_00000000-0000-0000-0000-000000000000",
		"sim-sim-task_" + exampleUUID,
		"SIM-task_" + exampleUUID,
		"simtask_" + exampleUUID,
		"task_sim-" + exampleUUID,
	}
	taskID := idTypes[1]
	for _, id := range ids {
		wantIDRefused(t, taskID, id)
	}
}
