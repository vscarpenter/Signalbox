package redact

import (
	"encoding/json/jsontext"
	"errors"
	"maps"
	"reflect"
	"strings"
	"sync"
	"testing"
	"unicode"
)

// quoted returns text as a JSON string.
func quoted(text string) []byte {
	quoted, err := jsontext.AppendQuote(nil, text)
	if err != nil {
		panic(err)
	}
	return quoted
}

// object returns a JSON object of names and string values, in turn.
func object(namesAndValues ...string) string {
	var out strings.Builder
	for i, text := range namesAndValues {
		out.WriteString([]string{",", ":"}[i%2])
		out.Write(quoted(text))
	}
	return "{" + strings.TrimPrefix(out.String(), ",") + "}"
}

// checkJSON walks document and compares the result and the counts. Its
// messages leave the document out, because it holds what looks like a secret.
func checkJSON(t *testing.T, document, want string, counts map[Kind]int, typed ...string) {
	t.Helper()
	input := []byte(document)
	got, report, err := redactor.JSON(input, typed...)
	if err != nil {
		t.Fatalf("JSON returned an error: %v", err)
	}
	if string(input) != document {
		t.Error("the walk changed its input")
	}
	if string(got) != want {
		t.Errorf("the filtered document of %d bytes is not the expected one of %d bytes", len(got), len(want))
	}
	if !maps.Equal(report.Counts, counts) || report.RanOut {
		t.Errorf("report = %+v, want the counts %v", report, counts)
	}
}

func TestJSONValues(t *testing.T) {
	t.Run("should_redact_each_pattern_family_when_secret_appears_inside_a_json_string", func(t *testing.T) {
		for _, c := range secretCases() {
			t.Run(c.name, func(t *testing.T) {
				checkJSON(t, object("note", c.text(), "next", "ok"), object("note", c.want(), "next", "ok"), map[Kind]int{c.kind: 1})
			})
		}
	})
	t.Run("should_redact_key_block_when_a_json_string_carries_it_with_escaped_newlines", func(t *testing.T) {
		document := object("output", "first\n"+keyBlock("RSA ", "\n")+"\nlast")
		if !strings.Contains(document, `first\n-----BEGIN`) {
			t.Fatal("the document has no escaped line end")
		}
		checkJSON(t, document, `{"output":"first\n`+Marker+`\nlast"}`, map[Kind]int{KindPrivateKey: 1})
	})
	t.Run("should_redact_the_secret_when_its_characters_are_written_as_escapes", func(t *testing.T) {
		document := `["ghp\u005f` + chars(mixed, 20) + `"]`
		checkJSON(t, document, `["`+Marker+`"]`, map[Kind]int{KindGitHubToken: 1})
	})
	t.Run("should_replace_only_the_string_value_when_its_passes_run_out", func(t *testing.T) {
		got, report, err := redactor.JSON([]byte(object("command", familyC(4), "next", "ok")))
		if err != nil || !report.RanOut || string(got) != object("command", Marker, "next", "ok") {
			t.Errorf("ran out %v, error %v, want only the first value to be the marker", report.RanOut, err)
		}
		got, report, err = redactor.JSON([]byte(object("content", "make\n"+familyC(4)+"\nmake test\n", "next", "ok")))
		if err != nil || !report.RanOut || string(got) != object("content", "make\n"+Marker+"\nmake test\n", "next", "ok") {
			t.Errorf("ran out %v, error %v, want only the second line to be the marker", report.RanOut, err)
		}
	})
}

func TestJSONStructure(t *testing.T) {
	const (
		sha       = "0123456789abcdef0123456789abcdef01234567"
		untouched = `{"z":9007199254740993,"a":[true,false,null,-0,1.50,1E400],"":{},"e":[[],{"a":1}],"a":"twice","sha":"` + sha + `"}`
	)
	t.Run("should_keep_json_structure_and_keys_when_values_are_redacted", func(t *testing.T) {
		checkJSON(t, untouched, untouched, nil)
		checkJSON(t, " [ 1 , { \"a\" :\r\n\"b\" } ] ", `[1,{"a":"b"}]`, nil)
		checkJSON(t, `"top"`, `"top"`, nil)

		// A name that holds a secret stays, because names are not filtered.
		name := "sk-" + chars(mixed, 20)
		secret := "ghp_" + chars(mixed, 36)
		document := func(value string) string {
			return `{"n\u0061me":` + object(name, value) + `,"list":[1,` + string(quoted(value)) + `,` + untouched + `]}`
		}
		checkJSON(t, document(secret), document(Marker), map[Kind]int{KindGitHubToken: 2})
	})
}

func TestJSONStrings(t *testing.T) {
	t.Run("should_leave_strings_alone_when_their_member_is_typed", func(t *testing.T) {
		secret := "ghp_" + chars(mixed, 36)
		value := string(quoted(secret))
		document := func(filtered string) string {
			return `{"branch":` + value + `,"refs":["\/x",[` + value + `]],"nested":{"branch":` + value + `},` +
				`"refs":{"note":"` + filtered + `","list":["` + filtered + `"]},"note":"` + filtered + `","` + token + `":"` + "plain-value" + `"}`
		}
		checkJSON(t, document(secret), document(Marker), map[Kind]int{KindGitHubToken: 3}, "branch", "refs", token)
		checkJSON(t, `{"br\u0061nch":`+value+`}`, `{"br\u0061nch":`+value+`}`, nil, "branch")
	})
	t.Run("should_write_refused_characters_as_escapes_when_a_document_holds_them", func(t *testing.T) {
		checkJSON(t, `{"a":"\u0000\b\r\u001f\t\n\"\\\/ é \u007f\u202e`+"\u202e\u009f\u061c\u2069\u200b"+`"}`,
			`{"a":"\u0000\u0008\u000d\u001f\t\n\"\\/ é \u007f\u202e\u202e\u009f\u061c\u2069`+"\u200b"+`"}`, nil)
		// In a name and in a typed value, a refused character that stands there raw.
		checkJSON(t, `{"x`+"\u200e"+`":"`+"\u2066"+`\u0041"}`, `{"x\u200e":"\u2066\u0041"}`, nil, "x\u200e")
		for r := range rune(0x10000) {
			want := unicode.Is(unicode.Cc, r) && r != '\t' && r != '\n' || unicode.Is(unicode.Bidi_Control, r)
			if isRefused(r) != want {
				t.Errorf("%U is refused: %v, want %v", r, !want, want)
			}
		}
	})
	t.Run("should_repair_strings_when_they_are_not_valid_unicode", func(t *testing.T) {
		checkJSON(t, `["a`+"\xff"+`b","\ud800"]`, `["a`+"\uFFFD"+`b","`+"\uFFFD"+`"]`, nil)
		checkJSON(t, `{"a`+"\xff"+`":"b`+"\xc3"+`"}`, `{"a`+"\uFFFD"+`":"b`+"\uFFFD"+`"}`, nil, "a\uFFFD")
	})
}

func TestJSONMemberNames(t *testing.T) {
	t.Run("should_redact_value_when_json_member_name_is_secret_like", func(t *testing.T) {
		one := map[Kind]int{KindAssignment: 1}
		for _, value := range []string{"abcdef", "two words", "pa$$word", "$HOME/file", "éééééé", "[REDACTED] x"} {
			checkJSON(t, object(apiKey, value, "x", value), object(apiKey, Marker, "x", value), one)
			checkJSON(t, object("client"+"Secret", value), object("client"+"Secret", Marker), one)
		}
		for _, value := range []string{"abcde", "ééééé", "", "$OTHER_NAME", "${OTHER:-x}", "a $(cat file)", "a `cat file`", Marker} {
			checkJSON(t, object(apiKey, value), object(apiKey, value), nil)
		}
		checkJSON(t, `{"api\u005fkey":"two words"}`, `{"api\u005fkey":"`+Marker+`"}`, one)
		checkJSON(t, object(apiKey, "ghp_"+chars(mixed, 36)), object(apiKey, Marker), one)
		for _, name := range []string{"max_" + token + "s", token + "Count", "my " + password, ""} {
			checkJSON(t, object(name, "two words"), object(name, "two words"), nil)
		}
		checkJSON(t, `{"`+apiKey+`":123456789}`, `{"`+apiKey+`":123456789}`, nil)
	})
	t.Run("should_look_at_the_name_again_when_the_filter_took_the_reference_away", func(t *testing.T) {
		checkJSON(t, object(apiKey, token+"='ab`cdef'"), object(apiKey, Marker), map[Kind]int{KindAssignment: 2})
	})
}

func TestJSONArrays(t *testing.T) {
	t.Run("should_redact_every_string_when_an_array_stands_under_a_secret_like_name", func(t *testing.T) {
		document := func(value string) string {
			return `{"headers":{"X-Api` + `-Key":["` + value + `"],"Accept":["two words"]},` +
				`"` + token + `":["` + value + `",1,["` + value + `",[[],"` + value + `"],"abcde"],"$OTHER_NAME",null,"` + value + `"],` +
				`"note":"two words","list":["two words"],"` + password + `":"` + value + `"}`
		}
		checkJSON(t, document("two words"), document(Marker), map[Kind]int{KindAssignment: 6})
		checkToolInput(t, document("two words"), document(Marker), false, map[Kind]int{KindAssignment: 6})
	})
	t.Run("should_keep_strings_when_the_name_of_an_array_is_harmless_or_typed", func(t *testing.T) {
		upperToken := strings.ToUpper(token)
		for _, document := range []string{
			`["two words",["two words"]]`,
			`{"list":["two words",["two words"]],"max_` + token + `s":["two words"]}`,
			// The members of an object have names of their own.
			`{"` + token + `":{"type":"two words","list":["two words"]}}`,
			`{"` + token + `":[{"type":"two words","list":["two words"]},[{"type":"two words"}]]}`,
			`{"env":[{"name":"X_` + upperToken + `","value":"two words"}]}`,
		} {
			checkJSON(t, document, document, nil)
		}
		typed := `{"` + token + `":["two words",["two words"]],"` + apiKey + `":"two words"}`
		checkJSON(t, typed, typed, nil, token, apiKey)
	})
}

func TestJSONTwice(t *testing.T) {
	t.Run("should_change_nothing_when_a_filtered_document_is_walked_again", func(t *testing.T) {
		texts := append(append(familyA(), familyB()...), familyC(3), familyC(4), Marker, "\u202e\r\n", token+"='ab`cdef'")
		for _, c := range secretCases() {
			texts = append(texts, c.text())
		}
		for i, text := range texts {
			once, _, err := redactor.JSON([]byte(` {"note": ` + string(quoted(text)) + `, "` + apiKey + `":` + string(quoted(text)) + `}`))
			if err != nil {
				t.Fatalf("text %d: %v", i, err)
			}
			twice, report, err := redactor.JSON(once)
			if string(twice) != string(once) || !reflect.DeepEqual(report, Report{}) || err != nil {
				t.Errorf("text %d: a second walk changed it (%v), reported %+v or failed: %v", i, string(twice) != string(once), report, err)
			}
		}
	})
}

func TestConcurrentWalks(t *testing.T) {
	t.Run("should_give_identical_results_when_one_redactor_walks_for_many_goroutines", func(t *testing.T) {
		var group sync.WaitGroup
		for range 8 {
			group.Go(func() {
				for _, c := range secretCases() {
					document, report, err := redactor.JSON(quoted(c.text()))
					if string(document) != string(quoted(c.want())) || report.Counts[c.kind] != 1 || err != nil {
						t.Errorf("%s: another result than from one goroutine", c.name)
					}
				}
			})
		}
		group.Wait()
	})
}

func TestUnmadeRedactorOfAWalk(t *testing.T) {
	t.Run("should_panic_when_new_did_not_make_the_redactor_of_a_walk", func(t *testing.T) {
		// Only the last document has a text that String is called for.
		for _, document := range []string{"", "[1]", object(apiKey, "two words"), object("note", "ok")} {
			checkUnmade(t, func(r *Redactor) { _, _, _ = r.JSON([]byte(document)) })
			checkUnmade(t, func(r *Redactor) { _, _ = r.ToolInput([]byte(document)) })
		}
	})
}

func TestMalformedJSON(t *testing.T) {
	secret := "ghp_" + chars(mixed, 36)
	t.Run("should_return_error_and_no_output_when_json_is_malformed", func(t *testing.T) {
		long := `{"a":"` + strings.Repeat("x", maxRead+1) + `","b":`
		for i, document := range []string{
			"", " ", "{", "[1", "[1,]", `{"a":1,}`, `{"a"}`, `{1:2}`, `"a`, "[1}", "nul", "01", "\ufeff{}", "{} {}", "{}x", "1 2",
			`{"` + secret + `":"` + secret + `" "x"}`, `"\x"`, long, long + "nul}",
		} {
			got, report, err := redactor.JSON([]byte(document))
			syntax, ok := errors.AsType[*SyntaxError](err)
			if !ok || got != nil || !reflect.DeepEqual(report, Report{}) {
				t.Errorf("document %d: error %v, %d bytes, report %+v, want a *SyntaxError alone", i, err, len(got), report)
				continue
			}
			if strings.Contains(err.Error(), secret) || syntax.Offset < 0 || syntax.Offset > int64(len(document)) {
				t.Errorf("document %d: the error repeats the document or has the offset %d", i, syntax.Offset)
			}
			copied, err := redactor.ToolInput([]byte(document))
			if _, ok := errors.AsType[*SyntaxError](err); !ok || !reflect.DeepEqual(copied, ToolInput{}) {
				t.Errorf("document %d as a tool input: error %v, want a *SyntaxError alone", i, err)
			}
		}
	})
}
