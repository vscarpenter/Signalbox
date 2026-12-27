package redact

import (
	"math/rand/v2"
	"reflect"
	"strings"
	"testing"
)

// filterPlainly filters text as section 9.3 of the area spec words it. It runs
// every pattern in every pass, and after a value that stays it goes on at the
// first character of that value. It is the measure for the shortcuts.
func filterPlainly(text string) (string, Report) {
	text = strings.ToValidUTF8(text, "\uFFFD")
	var report Report
	for range 5 {
		found := 0
		for _, r := range redactor.rules {
			if r.isLast && found > 0 {
				break
			}
			next, n := replacePlainly(r, text)
			text, found = next, found+n
			report.add(r.kind, n)
		}
		if found == 0 {
			return text, report
		}
	}
	report.RanOut = true
	return Marker, report
}

func replacePlainly(r rule, text string) (string, int) {
	done, found := "", 0
	for {
		match := r.pattern.FindStringSubmatchIndex(text)
		if match == nil {
			return done + text, found
		}
		// The backslashes in front of an opening quote stand in the match.
		end := r.end(text, match[2], match[3])
		value, rest := text[match[2]:end], text[end:]
		done += text[:match[2]]
		if value == Marker || value == "" || !r.isSecret(value, rest) {
			text = value + rest
			continue
		}
		done, text, found = done+Marker, rest, found+1
	}
}

// fragments are parts of the texts that builtText joins. Two of them have a
// letter that a pattern takes for an "s" or a "k" when it ignores case.
func fragments() []string {
	parts := []string{
		"=", ":", " ", "\n", `"`, "'", "$", "`", ";", "&", "@", "/", "?", ",", "~", "+", ":=", "=>", "--", "://", "a://:", "\xff",
		"abcdef", "abcdefg1", "x", "1", "ok ", Marker, "bearer ", "basic ", password, token, apiKey, strings.ToUpper(token),
		"pa\u017f\u017fword", "to\u212aen", token + "=", token + "=/", strings.ToUpper(password) + "=",
		`\`, `\"`, `\'`, `\\\"`, `'\''`, `\n`, token + `=\"`, password + `\": \"`, apiKey + `='\''`, "abcdefg1/",
	}
	parts = append(append(parts, familyA()...), familyB()...)
	for _, c := range secretCases() {
		parts = append(parts, c.text(), c.secret)
	}
	return append(parts, familyC(2), familyC(4))
}

func builtText(random *rand.Rand, parts []string) string {
	var text strings.Builder
	for range 2 + random.IntN(10) {
		text.WriteString(parts[random.IntN(len(parts))])
	}
	return text.String()
}

func TestShortcuts(t *testing.T) {
	t.Run("should_give_the_same_text_and_counts_when_the_shortcuts_are_left_out", func(t *testing.T) {
		random, parts := rand.New(rand.NewPCG(1, 27)), fragments()
		for i := range 60 {
			text := builtText(random, parts)
			got, report := redactor.String(text)
			want, plainReport := filterPlainly(text)
			if got != want || !reflect.DeepEqual(report, plainReport) {
				t.Errorf("built text %d: report %+v, without the shortcuts %+v, same text %v", i, report, plainReport, got == want)
			}
		}
	})
	t.Run("should_find_the_name_when_it_has_another_form_of_its_letters", func(t *testing.T) {
		for _, name := range []string{"pa\u017f\u017fword", "to\u212aen", strings.ToUpper(apiKey)} {
			checkText(t, name+": abcdefg1", name+": "+Marker, map[Kind]int{KindAssignment: 1})
		}
	})
	t.Run("should_judge_a_chain_of_names_once_when_no_value_is_replaced", func(t *testing.T) {
		for _, name := range []string{token + "=", token + "=/", token + "=~+"} {
			judged := 0
			loose := redactor.rules[len(redactor.rules)-1]
			isSecret := loose.isSecret
			loose.isSecret = func(value, rest string) bool {
				judged++
				return isSecret(value, rest)
			}
			chain := strings.Repeat(name, 100)
			if got, n := loose.replace(chain + "!"); got != chain+"!" || n != 0 || judged != 1 {
				t.Errorf("a chain of 100 names: %d values judged and %d replaced, want 1 and 0", judged, n)
			}
			got, n := loose.replace(chain + token + ": abcdefg1")
			if got != chain+token+": "+Marker || n != 1 {
				t.Errorf("the value behind the chain: %d replaced, want 1", n)
			}
		}
	})
}
