package domain

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"strings"
	"testing"
)

// decodeOver reads text as a member of an object, the way a wire type is
// read, into a target that already holds before.
func decodeOver[T any](before T, text string, options ...json.Options) (T, error) {
	target := struct {
		Value T `json:"value"`
	}{before}
	err := json.Unmarshal([]byte(`{"value":`+text+`}`), &target, options...)
	return target.Value, err
}

func encode(t *testing.T, value any) string {
	t.Helper()
	text, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("encode %#v: %v", value, err)
	}
	return string(text)
}

// wantRefused checks that err is a ValueError of the type and does not repeat
// the input, which may stand in quotes. An empty input and null say nothing
// about that.
func wantRefused(t *testing.T, err error, typeName, input string) {
	t.Helper()
	var valueErr *ValueError
	if !errors.As(err, &valueErr) {
		t.Errorf("%s: error = %v, want a ValueError", input, err)
		return
	}
	if valueErr.Type != typeName || !strings.Contains(err.Error(), typeName) {
		t.Errorf("%s: error = %q of type %q, want one that names %s", input, err, valueErr.Type, typeName)
	}
	bare := strings.Trim(input, `"`)
	if bare != "" && bare != "null" && strings.Contains(err.Error(), bare) {
		t.Errorf("%s: error = %q, want one without the input", input, err)
	}
}

// wantDecodeRefused decodes each text over a value and checks that the error
// is right and that the value is still there.
func wantDecodeRefused[T comparable](t *testing.T, before T, typeName string, texts []string) {
	t.Helper()
	for _, text := range texts {
		after, err := decodeOver(before, text)
		wantRefused(t, err, typeName, text)
		if after != before {
			t.Errorf("%s: the target is %v, want it to stay %v", text, after, before)
		}
	}
}

// everyPrimitive has one nullable member of each kind of primitive.
type everyPrimitive struct {
	ID     *TaskID      `json:"id"`
	At     *Timestamp   `json:"at"`
	Cost   *MicroUSD    `json:"cost"`
	Tokens *TokenCounts `json:"tokens"`
}

func TestNullableFields(t *testing.T) {
	t.Run("should_leave_a_nullable_field_nil_when_json_is_null", func(t *testing.T) {
		const text = `{"id":null,"at":null,"cost":null,"tokens":null}`
		got := everyPrimitive{new(TaskID), new(Timestamp), new(MicroUSD), new(TokenCounts)}
		if err := json.Unmarshal([]byte(text), &got); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if got != (everyPrimitive{}) {
			t.Errorf("decoded = %+v, want only nil", got)
		}
		if back := encode(t, got); back != text {
			t.Errorf("encoded = %s, want %s", back, text)
		}
	})
}

func TestRefusedMember(t *testing.T) {
	t.Run("should_point_at_the_member_when_its_value_is_refused", func(t *testing.T) {
		tests := []struct{ text, want string }{
			{`{"id":[1]}`, "/id"},
			{`{"at":{"a":1}}`, "/at"},
			{`{"cost":-1}`, "/cost"},
			{`{"tokens":[1]}`, "/tokens"},
			{`{"tokens":` + tokenJSON("cacheRead", `-1`) + `}`, "/tokens/cacheRead"},
			// Without a number there, the pointer stops at the object.
			{`{"tokens":` + tokenJSON("cacheRead", `null`) + `}`, "/tokens"},
			{`{"tokens":` + tokenJSON("cacheRead", ``) + `}`, "/tokens"},
		}
		for _, tt := range tests {
			err := json.Unmarshal([]byte(tt.text), new(everyPrimitive))
			var semanticErr *json.SemanticError
			if !errors.As(err, &semanticErr) || string(semanticErr.JSONPointer) != tt.want {
				t.Errorf("%s: error = %v, want one with the pointer %s", tt.text, err, tt.want)
			}
		}
	})
}

// wantSyntaxError decodes a body that breaks at the value of each primitive in
// turn. Each rest is the text behind the colon.
func wantSyntaxError(t *testing.T, rests []string) {
	t.Helper()
	for _, member := range []string{"id", "at", "cost", "tokens"} {
		for _, rest := range rests {
			text := `{"` + member + `":` + rest
			err := json.Unmarshal([]byte(text), new(everyPrimitive))
			var valueErr *ValueError
			var syntaxErr *jsontext.SyntacticError
			if errors.As(err, &valueErr) || !errors.As(err, &syntaxErr) {
				t.Errorf("%#q: error = %v, want a syntax error and no ValueError", text, err)
			}
		}
	}
}

func TestBrokenJSON(t *testing.T) {
	t.Run("should_keep_the_syntax_error_when_json_is_cut_off", func(t *testing.T) {
		wantSyntaxError(t, []string{``, `"20`, `tru`, `[`, `[1,`, `{"a`, `{"input":1`})
	})
	t.Run("should_keep_the_syntax_error_when_json_is_malformed", func(t *testing.T) {
		wantSyntaxError(t, []string{
			`}`, `tru}`, `"\q"}`, `[1 2]}`, `{"a" 1}}`,
			`{"a":1,"a":2}}`, "\"\xff\"}", // a duplicate member and invalid UTF-8
		})
	})
}
