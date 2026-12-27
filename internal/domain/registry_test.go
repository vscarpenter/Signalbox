package domain

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io/fs"
	"os"
	"reflect"
	"slices"
	"testing"
	"testing/fstest"
	"time"
)

// typesOffWire are the exported types that are not in the JSON of the
// contract, each with the reason.
var typesOffWire = map[string]string{
	"IDGenerator":   "makes ids",
	"ValueError":    "a Go error; a response tells of it in a type of its own",
	"StreamEvent":   "its name is in the event line and its data in the data line, so it is no JSON value itself",
	"StreamData":    "the interface of the types that a StreamEvent carries",
	"WireRegistry":  "describes the wire types",
	"WirePrimitive": "describes the wire types",
	"WireEnum":      "describes the wire types",
	"WireStruct":    "describes the wire types",
}

const (
	inEventLine = "stands in the event line of the stream and never in JSON"
	typeMissing = "has members of its own, and the type with them does not exist yet"
)

// valuesNotInJSON are the enum values that no golden file can show, each with
// the reason. An entry has to go when a golden file shows its value. The test also
// fails when no enum has the value of an entry, because nothing but this list
// would tell that such a value was deleted.
var valuesNotInJSON = map[string]string{
	"StreamEventName snapshot":            inEventLine,
	"StreamEventName repo":                inEventLine,
	"StreamEventName repo_health":         inEventLine,
	"StreamEventName task":                inEventLine,
	"StreamEventName escalation":          inEventLine,
	"StreamEventName timeline_event":      inEventLine,
	"StreamEventName freeze":              inEventLine,
	"StreamEventName metrics":             inEventLine,
	"StreamEventName keep_alive":          inEventLine,
	"ErrorCode VALIDATION_FAILED":         typeMissing,
	"ErrorCode HEAD_SHA_MISMATCH":         typeMissing,
	"ErrorCode ESCALATION_NOT_OPEN":       typeMissing,
	"ErrorCode ESCALATION_NOT_RESOLVABLE": typeMissing,
	"ErrorCode MERGE_GATE_BLOCKED":        typeMissing,
	"ErrorCode SCOPE_FROZEN":              typeMissing,
	"ErrorCode CONTROL_SEQUENCE_STALE":    typeMissing,
	"ErrorCode ACTION_NOT_SUPPORTED":      typeMissing,
	"ErrorCode PRECONDITION_REFUSED":      typeMissing,
	"ErrorCode REPO_NOT_REGISTERED":       typeMissing,
}

// The bad inputs of the checks are built from these types.
type (
	badStage string
	badCard  struct {
		Stage badStage  `json:"stage"`
		Note  *string   `json:"note"`
		Links []string  `json:"links"`
		Flags *[]string `json:"flags"`
	}
	badTags struct {
		Good      string `json:"good"`
		NoTag     string
		NoName    string `json:",omitzero"`
		OmitZero  string `json:"omitZero,omitzero"`
		OmitEmpty string `json:"omitEmpty,omitempty"`
		Hidden    string `json:"-"`
		Snake     string `json:"snake_case"`
		Upper     string `json:"Upper"`
	}
	badBoard struct {
		Top   *badCard  `json:"top"`
		Cards []badCard `json:"cards"`
	}
	badMembers struct {
		Stage   *badStage         `json:"stage"`
		Stages  []badStage        `json:"stages"`
		Seen    bool              `json:"seen"`
		Count   int64             `json:"count"`
		Price   float64           `json:"price"`
		Card    badCard           `json:"card"`
		Cards   []badCard         `json:"cards"`
		Flags   *[]string         `json:"flags"`
		Labels  map[string]string `json:"labels"`
		Payload any               `json:"payload"`
		SeenAt  *time.Time        `json:"seenAt"`
	}
)

func registryOf[T any](samples map[string]T, enums ...WireEnum) WireRegistry {
	return WireRegistry{Enums: enums, Structs: []WireStruct{wireStruct(samples)}}
}

// wantProblems checks what a check finds in a bad input.
func wantProblems(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("problems = %q, want %q", got, want)
	}
}

// wantNone reports each problem that a check finds in this package.
func wantNone(t *testing.T, problems []string) {
	t.Helper()
	for _, problem := range problems {
		t.Error(problem)
	}
}

func declared(t *testing.T, dir fs.FS) declarations {
	t.Helper()
	found, err := declarationsIn(dir)
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// badSource is a package whose declarations differ from the registry of the test.
func badSource(src string) fs.FS {
	return fstest.MapFS{
		"wire.go":      {Data: []byte("package wire\n" + src)},
		"wire_test.go": {Data: []byte("package wire\ntype OnlyInATest struct{}\nconst AlsoInATest = 1\n")},
	}
}

func TestRegistryIsComplete(t *testing.T) {
	t.Run("should_fail_when_an_exported_wire_type_is_missing_from_the_registry", func(t *testing.T) {
		type Known struct{}
		type Both struct{}
		registry := WireRegistry{Structs: []WireStruct{
			wireStruct(map[string]Known{}), wireStruct(map[string]Both{}),
		}}
		source := badSource("type (\n Known struct{}\n Both struct{}\n Forgotten struct{}\n Maker struct{}\n hidden struct{}\n)")
		offWire := map[string]string{"Maker": "a reason", "Both": "a reason", "Gone": "a reason"}
		wantProblems(t, typeProblems(declared(t, source), registry, offWire),
			"Both is in the registry and on the list of types off the wire",
			"Forgotten is neither in the registry nor on the list of types off the wire",
			"Gone is on the list of types off the wire and does not exist",
		)

		wantNone(t, typeProblems(declared(t, os.DirFS(".")), WireContract(), typesOffWire))
	})
	t.Run("should_list_every_enum_value_when_registry_is_enumerated", func(t *testing.T) {
		registry := WireRegistry{Enums: []WireEnum{wireEnum[badStage]("queued", "gone")}}
		source := badSource("const (\n A badStage = \"queued\"\n B badStage = \"added\"\n C = \"untyped\"\n d = \"hidden\"\n)")
		wantProblems(t, enumProblems(declared(t, source), registry),
			`badStage: the constant for "added" is not in the registry`,
			`badStage: the registry has "gone" and no constant does`,
			`C: the exported constant has no type`,
		)
		swapped := badSource("const (\n A badStage = \"gone\"\n B badStage = \"queued\"\n)")
		wantProblems(t, enumProblems(declared(t, swapped), registry),
			`badStage: the registry has ["queued" "gone"], want the order of the constants, ["gone" "queued"]`,
		)

		wantNone(t, enumProblems(declared(t, os.DirFS(".")), WireContract()))
	})
}

func TestTypesForTheGenerator(t *testing.T) {
	t.Run("should_fail_when_a_type_is_registered_twice", func(t *testing.T) {
		type Known struct{}
		registry := registryOf(map[string]Known{}, wireEnum[badStage]())
		registry.Structs = append(registry.Structs, registry.Structs...)
		registry.Primitives = []WirePrimitive{{reflect.TypeFor[badStage](), jsontext.KindString}}
		wantProblems(t, typeProblems(declared(t, badSource("type Known struct{}")), registry, nil),
			"Known is in the registry twice",
			"badStage is in the registry twice",
		)

		wantNone(t, typeProblems(declared(t, os.DirFS(".")), WireContract(), typesOffWire))
	})
	t.Run("should_fail_when_a_member_has_a_type_the_generator_cannot_find", func(t *testing.T) {
		const want = ", want a registered type, string, bool or int64, a pointer to one or a list of them"
		registry := registryOf(map[string]badMembers{}, wireEnum[badStage]())
		wantProblems(t, memberProblems(registry),
			"badMembers.Price has the type float64"+want,
			"badMembers.Card has the type domain.badCard"+want,
			"badMembers.Cards has the type []domain.badCard"+want,
			"badMembers.Flags has the type *[]string"+want,
			"badMembers.Labels has the type map[string]string"+want,
			"badMembers.Payload has the type interface {}"+want,
			"badMembers.SeenAt has the type *time.Time"+want,
		)

		wantNone(t, memberProblems(WireContract()))
	})
}

func TestSamples(t *testing.T) {
	t.Run("should_fail_when_a_nullable_field_or_enum_value_has_no_fixture_showing_it", func(t *testing.T) {
		stages := wireEnum[badStage]("queued", "done", "waived", "stale")
		registry := registryOf(map[string]badCard{"one": {Stage: "queued", Note: new("text")}, "two": {Stage: "stale"}}, stages)
		waived := map[string]string{"badStage waived": "a reason", "badStage stale": "a reason", "badStage gone": "a reason"}
		wantProblems(t, coverageProblems(registry, waived),
			"badCard.Flags with a value is in no fixture",
			"badStage done is in no fixture",
			"badStage stale is in a fixture and on the list of values that cannot be in one",
			"badStage gone is on the list of values that cannot be in a fixture and is in no enum",
		)
		registry = registryOf(map[string]badCard{"one": {Note: new("text"), Flags: new([]string{})}})
		wantProblems(t, coverageProblems(registry, nil),
			"badCard.Note as null is in no fixture",
			"badCard.Flags as null is in no fixture",
		)

		wantNone(t, coverageProblems(WireContract(), valuesNotInJSON))
	})
	t.Run("should_find_a_value_when_it_is_behind_a_pointer_or_in_a_list", func(t *testing.T) {
		registry := registryOf(map[string]badBoard{
			"pointer": {Top: &badCard{Stage: "queued"}},
			"list":    {Cards: []badCard{{Stage: "working"}, {Stage: "done"}}},
		}, wireEnum[badStage]("queued", "working", "done"))
		wantNone(t, coverageProblems(registry, nil))
	})
	t.Run("should_fail_when_a_sample_card_is_queued_without_an_agent", func(t *testing.T) {
		queued := TaskCard{Stage: TaskStageQueued, Agent: &AgentIdentity{}}
		registry := registryOf(map[string]Snapshot{
			"allowed": {Tasks: []TaskCard{queued, {Stage: TaskStageWorking}}},
			"wrong":   {Tasks: []TaskCard{queued, {Stage: TaskStageQueued}}},
		})
		wantProblems(t, queuedProblems(registry),
			"Snapshot.wrong has a card that is queued without an agent")

		wantNone(t, queuedProblems(WireContract()))
	})
}

func TestWireForm(t *testing.T) {
	t.Run("should_fail_when_a_wire_field_has_no_json_name_or_uses_an_omit_option", func(t *testing.T) {
		const want = ", want a camelCase name without an option"
		wantProblems(t, tagProblems(registryOf(map[string]badTags{})),
			`badTags.NoTag: the json tag is ""`+want,
			`badTags.NoName: the json tag is ",omitzero"`+want,
			`badTags.OmitZero: the json tag is "omitZero,omitzero"`+want,
			`badTags.OmitEmpty: the json tag is "omitEmpty,omitempty"`+want,
			`badTags.Hidden: the json tag is "-"`+want,
			`badTags.Snake: the json tag is "snake_case"`+want,
			`badTags.Upper: the json tag is "Upper"`+want,
		)

		wantNone(t, tagProblems(WireContract()))
	})
	t.Run("should_emit_empty_array_not_null_when_a_list_field_is_empty", func(t *testing.T) {
		registry := registryOf(map[string]badCard{})
		wantProblems(t, listProblems(registry, json.FormatNilSliceAsNull(true)),
			"badCard.flags: a list that is empty encodes as null, want []",
			"badCard.flags: a list that is nil encodes as null, want []",
			"badCard.links: a list that is nil encodes as null, want []",
		)

		wantNone(t, listProblems(WireContract()))
	})
	t.Run("should_encode_as_the_registered_kind_when_a_primitive_is_marshalled", func(t *testing.T) {
		for _, primitive := range WireContract().Primitives {
			text, err := json.Marshal(reflect.Zero(primitive.Type).Interface())
			if got := jsontext.Value(text).Kind(); err != nil || got != primitive.Kind {
				t.Errorf("%s encodes as %s (%v), want the kind %v", primitive.Type.Name(), text, err, primitive.Kind)
			}
		}
	})
	t.Run("should_keep_the_value_when_an_enum_value_is_unknown", func(t *testing.T) {
		stage, err := decodeOver(TaskStageQueued, `"from_a_newer_daemon"`)
		if err != nil || stage != "from_a_newer_daemon" {
			t.Fatalf("stage = %q, %v, want the text of the body", stage, err)
		}
		if got := encode(t, stage); got != `"from_a_newer_daemon"` {
			t.Errorf("encoded = %s, want the text of the body", got)
		}
	})
}
