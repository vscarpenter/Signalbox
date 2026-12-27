package redact

import (
	"math/rand/v2"
	"reflect"
	"regexp"
	"regexp/syntax"
	"slices"
	"strings"
	"testing"
)

// filterPlainly filters text as section 9.3 of the area spec words it. It runs
// every pattern in every pass, and after a value that stays it goes on at the
// first character of that value. It is the measure for the shortcuts.
func filterPlainly(text string) (string, Report) {
	var report Report
	text, n := replacePlainly(redactor.rules[0], strings.ToValidUTF8(text, "\uFFFD"))
	report.add(KindPrivateKey, n)
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = settlePlainly(line, redactor.rules[1:], 5, &report)
	}
	return strings.Join(lines, "\n"), report
}

// filterWhole runs every pattern over the whole text, with as many passes as
// the text needs. It is the measure for the work on single lines.
func filterWhole(text string) (string, Report) {
	var report Report
	text = settlePlainly(strings.ToValidUTF8(text, "\uFFFD"), redactor.rules, 1000, &report)
	return text, report
}

func settlePlainly(text string, rules []rule, passes int, report *Report) string {
	for range passes {
		found := 0
		for _, r := range rules {
			if r.isLast && found > 0 {
				break
			}
			next, n := replacePlainly(r, text)
			text, found = next, found+n
			report.add(r.kind, n)
		}
		if found == 0 {
			return text
		}
	}
	report.RanOut = true
	return Marker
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

// takes says whether a match of pattern can hold c. It asks every instruction
// of the compiled pattern that reads a character.
func takes(t *testing.T, pattern *regexp.Regexp, c rune) bool {
	t.Helper()
	parsed, err := syntax.Parse(pattern.String(), syntax.Perl)
	if err != nil {
		t.Fatal(err)
	}
	program, err := syntax.Compile(parsed.Simplify())
	if err != nil {
		t.Fatal(err)
	}
	reads := []syntax.InstOp{syntax.InstRune, syntax.InstRune1, syntax.InstRuneAny, syntax.InstRuneAnyNotNL}
	return slices.ContainsFunc(program.Inst, func(i syntax.Inst) bool { return slices.Contains(reads, i.Op) && i.MatchRune(c) })
}

func TestSingleLines(t *testing.T) {
	t.Run("should_match_no_line_feed_when_a_row_runs_on_single_lines", func(t *testing.T) {
		for i, r := range redactor.rules {
			if first := i == 0; first != (r.kind == KindPrivateKey) || first != takes(t, r.pattern, '\n') {
				t.Errorf("row %d, kind %s: only the first row may take a line feed, and it is the one for key blocks", i+1, r.kind)
			}
		}
		// A begin line with a part of the marker in it could come up behind the
		// first row.
		begin := regexp.MustCompile("-----BEGIN " + keyBlockLabel)
		for _, c := range "\n" + Marker[:1] + Marker[len(Marker)-1:] {
			if takes(t, begin, c) {
				t.Errorf("the begin line of a key block can hold %q", c)
			}
		}
	})
	t.Run("should_give_the_same_text_and_counts_when_the_text_is_filtered_as_a_whole", func(t *testing.T) {
		random, settled := rand.New(rand.NewPCG(2, 50)), 0
		block := strings.Split(keyBlock("RSA ", "\n"), "\n")
		parts := append(fragments(), block[0], block[0], block[2], block[2])
		for i := range 60 {
			lines := make([]string, 1+random.IntN(8))
			for j := range lines {
				if random.IntN(4) > 0 {
					lines[j] = builtText(random, parts)
				}
			}
			text := strings.Join(lines, []string{"\n", "\r\n"}[random.IntN(2)])
			got, report := redactor.String(text)
			if report.RanOut {
				continue // the whole text may use more passes
			}
			settled++
			if want, whole := filterWhole(text); got != want || !reflect.DeepEqual(report, whole) {
				t.Errorf("built text %d: report %+v, as a whole %+v, same text %v", i, report, whole, got == want)
			}
		}
		if settled < 20 {
			t.Errorf("only %d of the built texts settled", settled)
		}
	})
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
