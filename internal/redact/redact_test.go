package redact

import (
	"encoding/base64"
	"maps"
	"reflect"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"
)

// redactor is the one filter of all tests, as a process has one.
var redactor = New()

// checkText filters text and compares the result and the counts. Its messages
// leave the text out, because it holds what looks like a secret.
func checkText(t *testing.T, text, want string, counts map[Kind]int) {
	t.Helper()
	got, report := redactor.String(text)
	if got != want {
		t.Errorf("the filtered text of %d bytes is not the expected one of %d bytes", len(got), len(want))
	}
	if !maps.Equal(report.Counts, counts) || report.RanOut {
		t.Errorf("report = %+v, want the counts %v", report, counts)
	}
}

// checkUnmade calls use with the two forms of a Redactor that New did not make.
func checkUnmade(t *testing.T, use func(*Redactor)) {
	t.Helper()
	for name, unmade := range map[string]*Redactor{"zero": {}, "nil": nil} {
		if message := panicOf(func() { use(unmade) }); !strings.Contains(message, "redact.New") {
			t.Errorf("a %s Redactor: panic %q, want one that names redact.New", name, message)
		}
	}
}

// panicOf returns the text that f panics with, or nothing.
func panicOf(f func()) (message string) {
	defer func() { message, _ = recover().(string) }()
	f()
	return ""
}

func TestUnmadeRedactor(t *testing.T) {
	t.Run("should_panic_when_new_did_not_make_the_redactor", func(t *testing.T) {
		for _, text := range []string{"", "ok", "ghp_" + chars(mixed, 36)} {
			checkUnmade(t, func(r *Redactor) { r.String(text) })
		}
	})
}

func TestPlainText(t *testing.T) {
	t.Run("should_not_redact_when_text_only_resembles_a_prefix", func(t *testing.T) {
		for _, c := range plainCases() {
			t.Run(c.name, func(t *testing.T) { checkText(t, c.text, c.text, nil) })
		}
	})
	t.Run("should_repair_the_text_when_it_is_not_valid_utf8", func(t *testing.T) {
		checkText(t, "a\xffb", "a\uFFFDb", nil)
		checkText(t, "\xc3 --"+password+"="+word+"\xc3", "\uFFFD --"+password+"="+Marker, map[Kind]int{KindAssignment: 1})
	})
}

func TestKeyBlock(t *testing.T) {
	t.Run("should_redact_multi_line_private_key_block_when_embedded_in_tool_output", func(t *testing.T) {
		front, back := "$ cat id_rsa\n", "\n$ echo done\ndone\n"
		checkText(t, front+keyBlock("RSA ", "\n")+back+keyBlock("", "\r\n")+back,
			front+Marker+back+Marker+back, map[Kind]int{KindPrivateKey: 2})
	})
	t.Run("should_redact_to_end_of_text_when_private_key_block_has_no_end_line", func(t *testing.T) {
		cut := strings.Split(keyBlock("EC ", "\n"), "-----END")[0]
		checkText(t, "before\n"+cut+"and more\n", "before\n"+Marker, map[Kind]int{KindPrivateKey: 1})
	})
}

func TestAssignment(t *testing.T) {
	const shellValue, looseValue = "abc-defg", "abcdefg1"
	names := []string{
		password, "passwd", "pass" + "phrase", "client_sec" + "ret", token, "creden" + "tial", "aws.creden" + "tials", apiKey,
		"access" + "Key", "sec" + "ret.key", "PRIVATE" + "-KEY", "signing" + "key", "encryption" + "_key", "secret" + "_key_base",
	}
	t.Run("should_replace_value_and_keep_name_when_a_secret_like_variable_is_assigned", func(t *testing.T) {
		for _, name := range names {
			shellName := strings.NewReplacer(".", "_", "-", "_").Replace(strings.ToUpper(name))
			for _, form := range []struct{ front, value, back string }{
				{shellName + "=", shellValue, ""},
				{"export " + shellName + "=", shellValue, "; make"},
				{"--" + name + "=", shellValue, " x"},
				{name + `="`, "two words", `"`},
				{`{"` + name + `" : "`, "two words", `"}`},
				{name + " := '", "a$b`c!", "'"},
				{name + ": ", looseValue, ""},
				{name + " => ", looseValue, ", x"},
			} {
				checkText(t, form.front+form.value+form.back, form.front+Marker+form.back, map[Kind]int{KindAssignment: 1})
			}
		}
	})
}

func TestAssignmentThatStays(t *testing.T) {
	const looseValue = "abcdefg1"
	t.Run("should_keep_the_value_when_an_unquoted_one_goes_on_behind_its_characters", func(t *testing.T) {
		for _, behind := range []string{"(", "!", "\f", "é"} {
			checkText(t, token+": "+looseValue+behind, token+": "+looseValue+behind, nil)
		}
		for _, behind := range []string{" ", "\t", "\r", "\n", ",", ";", `"`, "'", "}", "]", ")", "&"} {
			checkText(t, token+": "+looseValue+behind, token+": "+Marker+behind, map[Kind]int{KindAssignment: 1})
		}
	})
	t.Run("should_keep_command_substitution_visible_when_it_is_assigned_to_a_secret_like_name", func(t *testing.T) {
		for _, command := range []string{"$(gh auth status)", "`cat file`", "${OTHER_NAME}", "$OTHER_NAME"} {
			for _, text := range []string{
				strings.ToUpper(token) + "=" + command, "--" + token + "=" + command,
				token + `="` + command + `"`, token + ": " + command,
			} {
				checkText(t, text, text, nil)
			}
		}
	})
}

func TestReport(t *testing.T) {
	t.Run("should_report_counts_by_kind_when_several_secrets_are_redacted", func(t *testing.T) {
		var text, want strings.Builder
		counts := map[Kind]int{}
		for _, c := range secretCases() {
			if c.name == "key block without its end line" {
				continue // it takes everything behind it
			}
			text.WriteString(c.text() + "\n")
			want.WriteString(c.want() + "\n")
			counts[c.kind]++
		}
		checkText(t, text.String(), want.String(), counts)
		checkText(t, "All 12 checks passed on main.", "All 12 checks passed on main.", nil)
		checkText(t, "", "", nil)
	})
}

func TestSearchPosition(t *testing.T) {
	t.Run("should_search_inside_the_value_when_a_match_is_not_replaced", func(t *testing.T) {
		// The first candidate is the name of nine characters, which holds no digit.
		front := password + "=" + "api_" + token + ":"
		checkText(t, front+"abcdefg1 x", front+Marker+" x", map[Kind]int{KindAssignment: 1})

		// The first candidate ends with the separator of the second name.
		front = password + "=" + "x_" + token + "= "
		checkText(t, front+"abcdefg1 x", front+Marker+" x", map[Kind]int{KindAssignment: 1})

		// The second name has a dot in it.
		front = password + "=/my.api" + ".key:"
		checkText(t, front+"abcdefg1 x", front+Marker+" x", map[Kind]int{KindAssignment: 1})

		// The first candidate is the 15 characters behind the first word.
		front = "Basic " + chars("Zm9v", 9) + "+basic "
		checkText(t, front+basicCredential(7)+" x", front+Marker+" x", map[Kind]int{KindBasic: 1})

		// The first candidate is the marker, and what is behind it is a URL of its own.
		front = "a://u:" + Marker + "@b://u:"
		checkText(t, front+word+"@h", front+Marker+"@h", map[Kind]int{KindURLPassword: 1})
	})
	t.Run("should_redact_basic_credential_when_its_padding_is_wrong", func(t *testing.T) {
		padded := basicCredential(7)
		if !strings.HasSuffix(padded, "==") {
			t.Fatal("the credential has no two padding characters")
		}
		one := strings.TrimSuffix(padded, "=")
		if _, err := base64.StdEncoding.DecodeString(one); err == nil {
			t.Fatal("a strict decoder takes the credential")
		}
		checkText(t, "Authorization: Basic "+one, "Authorization: Basic "+Marker, map[Kind]int{KindBasic: 1})
	})
}

func TestPasses(t *testing.T) {
	t.Run("should_repeat_the_list_when_a_pass_replaced_something", func(t *testing.T) {
		const host = "@host.example"
		checkText(t, familyA()[0], "https://user:"+Marker+host, map[Kind]int{KindAssignment: 1, KindURLPassword: 1})
		checkText(t, familyA()[1], "https://user:"+Marker+host, map[Kind]int{KindAssignment: 1, KindURLPassword: 1})
		checkText(t, familyA()[2], "https://user:"+Marker+host, map[Kind]int{KindAssignment: 1, KindURLPassword: 1})
		checkText(t, familyA()[3], "https://--"+token+"="+Marker+";i:"+Marker+host, map[Kind]int{KindAssignment: 1, KindURLPassword: 1})
		checkText(t, familyB()[0], password+`: "`+Marker+`"`, map[Kind]int{KindAssignment: 2})
		checkText(t, familyB()[1], apiKey+` = "`+Marker+`"`, map[Kind]int{KindAssignment: 2})
	})
	t.Run("should_replace_the_whole_value_when_the_passes_run_out", func(t *testing.T) {
		for levels := 1; levels <= 6; levels++ {
			got, report := redactor.String("git status && " + familyC(levels) + " && make")
			if ranOut := levels >= 4; report.RanOut != ranOut || (got == Marker) != ranOut {
				t.Errorf("%d levels: ran out %v, marker alone %v, want both to be %v", levels, report.RanOut, got == Marker, ranOut)
			}
		}
	})
	t.Run("should_be_idempotent_when_applied_twice", func(t *testing.T) {
		texts := append(append(familyA(), familyB()...), familyC(3), familyC(4), "a\xffb", "")
		for _, c := range secretCases() {
			texts = append(texts, c.text())
		}
		for i, text := range texts {
			once, _ := redactor.String(text)
			twice, report := redactor.String(once)
			if twice != once || !reflect.DeepEqual(report, Report{}) || !utf8.ValidString(once) {
				t.Errorf("text %d: a second filtering changed it (%v) or reported %+v", i, twice != once, report)
			}
		}
	})
}

// joined joins lines with one kind of line end.
func joined(lineEnd string, lines ...string) string { return strings.Join(lines, lineEnd) }

func TestLines(t *testing.T) {
	t.Run("should_settle_each_line_when_unrelated_lines_need_many_passes", func(t *testing.T) {
		outer, inner := apiKey+`: "--`+password+`='$DB_PASS'"`, token+`: "x `+password+`='a$b\'cdef' y"`
		shell, variable := `printf "`+token+`: abcdefg1\n" > f`, token+`: "x `+password+`='it\'s $5 now' y"`
		for _, end := range []string{"\n", "\r\n"} {
			// Alone these lines need two passes, two and one. The last row would
			// wait for all others.
			checkText(t, joined(end, "# notes", outer, "make test", inner, "", shell, "make test"),
				joined(end, "# notes", apiKey+`: "`+Marker+`"`, "make test", token+`: "`+Marker+`"`, "", `printf "`+token+`: `+Marker+`\n" > f`, "make test"),
				map[Kind]int{KindAssignment: 5})
			// The text of the review.
			checkText(t, joined(end, outer, "make test", variable, "make test", shell, ""),
				joined(end, apiKey+`: "`+Marker+`"`, "make test", variable, "make test", `printf "`+token+`: `+Marker+`\n" > f`, ""),
				map[Kind]int{KindAssignment: 3})
		}
	})
	t.Run("should_replace_only_the_line_when_its_passes_run_out", func(t *testing.T) {
		bad, good := "git status && "+familyC(4), "DB_"+strings.ToUpper(password)+"="
		for _, end := range []string{"\n", "\r\n"} {
			for _, last := range []string{"", "make test", bad} {
				text := joined(end, "make build", "", bad, good+word, keyBlock("", end), "ok", "", last)
				// A carriage return in front of the line feed belongs to the line.
				want := joined(end, "make build", "", "") + Marker + "\n" + joined(end, good+Marker, Marker, "ok", "", strings.Replace(last, bad, Marker, 1))
				got, report := redactor.String(text)
				if got != want || !report.RanOut || report.Counts[KindPrivateKey] != 1 {
					t.Errorf("last line of %d bytes: report %+v, the expected text %v", len(last), report, got == want)
				}
				checkText(t, want, want, nil)
			}
		}
	})
}

func TestConcurrentUse(t *testing.T) {
	t.Run("should_give_identical_results_when_one_redactor_is_used_from_many_goroutines", func(t *testing.T) {
		var group sync.WaitGroup
		for range 8 {
			group.Go(func() {
				for _, c := range secretCases() {
					text, report := redactor.String(c.text())
					if text != c.want() || report.Counts[c.kind] != 1 {
						t.Errorf("%s: another result than from one goroutine", c.name)
					}
				}
			})
		}
		group.Wait()
	})
}
