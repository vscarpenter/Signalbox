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

func TestCutOffJSON(t *testing.T) {
	t.Run("should_keep_the_syntax_error_when_json_is_cut_off", func(t *testing.T) {
		for _, text := range []string{`{"id":`, `{"at":"20`, `{"cost":`, `{"tokens":`, `{"tokens":{"input":1`} {
			err := json.Unmarshal([]byte(text), new(everyPrimitive))
			var valueErr *ValueError
			if errors.As(err, &valueErr) {
				t.Errorf("%s: error = %v, want no ValueError", text, err)
			}
			var syntaxErr *jsontext.SyntacticError
			if !errors.As(err, &syntaxErr) {
				t.Errorf("%s: error = %v, want a syntax error", text, err)
			}
		}
	})
}
