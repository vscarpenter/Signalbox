package redact

import (
	"encoding/json/jsontext"
	"strings"
	"testing"
)

// escapes are the backslashes that stand in front of a quote after the text
// was put into a string once, twice and three times.
func escapes() []string { return []string{`\`, `\\\`, `\\\\\\\`} }

// escapedCases are secrets behind quotes with backslashes in front. Each one
// is found by one of the last two rows of the pattern list.
func escapedCases() []secretCase {
	const words = "correct " + word
	upperToken := strings.ToUpper(token)
	cases := []secretCase{
		{"single quote inside single quotes", KindAssignment, `bash -c 'export X_` + upperToken + `='\''`, words, `'\'' && make'`},
		{"names in single quotes inside single quotes", KindAssignment, `x '{'\''` + password + `'\'': '\''`, words, `'\''}'`},
		{"quote inside a value", KindAssignment, `{"` + password + `": "`, `abc\"defghij`, `", "a": 1}`},
		{"apostrophe inside a value", KindAssignment, "{'" + password + "': '", `abc\'defghij`, "', 'a': 1}"},
		{"value that begins with a quote", KindAssignment, token + `="`, `\"abcdef\"`, `" x`},
		{"shell apostrophe at the start", KindAssignment, `X_` + upperToken + `='`, shellQuoted("'abcdefgh"), `' make`},
		{"shell apostrophe behind two letters", KindAssignment, `X_` + upperToken + `='`, shellQuoted("it's abcdefghij"), `' make`},
		{"two shell apostrophes", KindAssignment, `x --` + token + `='`, shellQuoted("ab'cd'efgh"), `' --now`},
		{"shell apostrophe behind a backslash", KindAssignment, password + `: '`, shellQuoted(`ab\'cdefgh`), `' x`},
	}
	for i, escape := range escapes() {
		double, single := escape+`"`, escape+`'`
		inner := escape + escape + `\"` // the same quote after one more string
		level := " of level " + string(rune('1'+i))
		cases = append(cases,
			secretCase{"JSON" + level, KindAssignment, `curl -d "{` + double + password + double + `: ` + double, words, double + `}" https://host.example`},
			secretCase{"export" + level, KindAssignment, `bash -c "export DB_` + strings.ToUpper(password) + `=` + double, word, double + `; make"`},
			secretCase{"small letters" + level, KindAssignment, `ssh host "export db_` + password + `=` + double, word, double + `"`},
			secretCase{"flag" + level, KindAssignment, `sh -c "x --` + token + `=` + double, word, double + ` --now"`},
			secretCase{"single quotes" + level, KindAssignment, `x '{` + single + password + single + `:` + single, words, single + `}'`},
			secretCase{"line feed behind a value" + level, KindAssignment, `printf "db_` + password + `=`, chars(lowerAndDigits, 14), escape + `n" > f`},
			secretCase{"number behind a name" + level, KindAssignment, `x "{` + double + token + double + `: `, "1234567890", `}"`},
			secretCase{"quote inside a value" + level, KindAssignment, `x "{` + double + password + double + `:` + double, "abc" + inner + "defghij", double + `}"`},
		)
	}
	return cases
}

// shellQuoted returns text as a shell has it between single quotes. A string in
// single quotes cannot hold one, so it ends in front of an apostrophe and begins
// again behind it.
func shellQuoted(text string) string { return strings.ReplaceAll(text, "'", `'\''`) }

func TestEscapedQuotes(t *testing.T) {
	one := map[Kind]int{KindAssignment: 1}
	t.Run("should_redact_value_when_quotes_are_escaped", func(t *testing.T) {
		for _, c := range escapedCases() {
			t.Run(c.name, func(t *testing.T) { checkText(t, c.text(), c.want(), one) })
		}
		// A string in single quotes doubles the backslashes and adds none, so the
		// number can be even too.
		for n := 1; n <= 9; n++ {
			quote := strings.Repeat(`\`, n) + `"`
			front, back := quote+password+quote+":"+quote, quote+"}"
			checkText(t, front+"abcdef"+back, front+Marker+back, one)
			// The shell form, put into another string.
			front = token + `='` + strings.Repeat(`\`, n) + `''`
			checkText(t, front+"abcdef'", front+Marker+"'", one)
		}
		// Every kind of character that an unquoted value can have.
		checkText(t, token+`: aB3_c.d-e/f+g=h~1\n`, token+": "+Marker+`\n`, one)
		// Letters that stand for white space only behind a backslash.
		checkText(t, token+`=\"nrtnrt\"`, token+`=\"`+Marker+`\"`, one)
	})
	t.Run("should_redact_the_whole_value_when_it_holds_an_escaped_quote", func(t *testing.T) {
		// An older row takes the first part, and a new one the rest.
		two := map[Kind]int{KindAssignment: 2}
		checkText(t, token+`="abcdef\"ghi" x`, token+`="`+Marker+`" x`, two)
		checkText(t, token+`='abcdef\'ghi' x`, token+`='`+Marker+`' x`, two)
		// Between single quotes a shell runs no command.
		checkText(t, token+"='a$`\\'bcd' x", token+`='`+Marker+`' x`, one)
		// Two quotes, and a backslash of its own in front of the last one.
		checkText(t, token+`=\"a\\\"bc\\\"d\\\\\" x`, token+`=\"`+Marker+`\" x`, one)
		// Three backslashes come from two strings, and so do two of a string in
		// single quotes. The quote inside has seven and six.
		checkText(t, token+`=\\\"abc\\\\\\\"def\\\" x`, token+`=\\\"`+Marker+`\\\" x`, one)
		checkText(t, token+`=\\"abc\\\\\\"def\\" x`, token+`=\\"`+Marker+`\\" x`, one)
	})
}

func TestShellStrings(t *testing.T) {
	front := "X_" + strings.ToUpper(token) + "='"
	t.Run("should_redact_the_whole_value_when_a_shell_writes_an_apostrophe_in_it", func(t *testing.T) {
		for _, c := range []struct {
			value string
			count int // an older row takes a first part of six characters by itself
		}{
			{"'abcdefgh", 1}, {"''abcd", 1}, {"it's abcdefghij", 1}, {"ab'cd'ef", 1}, {"abcde'", 1}, {`ab\'cdefgh`, 1}, {`\''\'`, 1},
			{"it's $5, `x` and $(y)", 1}, {Marker + "'horse battery", 1},
			{"correct'horse battery", 2}, {"abcdef'", 2}, {"abcdef'g", 2}, {"abcdef'ghijkl'm", 2}, {`abcdef\'g`, 2}, {"abcdef'$g", 2},
		} {
			want := front + Marker + "' make"
			checkText(t, front+shellQuoted(c.value)+"' make", want, map[Kind]int{KindAssignment: c.count})
			checkText(t, want, want, nil)
		}
		// Without a closing quote the value ends in front of the last apostrophe.
		checkText(t, front+`it'\''s abcdef'\''gh`, front+Marker+`'\''gh`, map[Kind]int{KindAssignment: 1})
		// Between escaped quotes the first of these quotes ends a string around the value.
		checkText(t, token+`=\'abcdef'\''ghijkl\'`, token+`=\'`+Marker+`'\''ghijkl\'`, map[Kind]int{KindAssignment: 1})
		// These four characters are an opening quote here, and then a closing one.
		front := `bash -c 'export X_` + strings.ToUpper(token) + `='\''`
		checkText(t, front+`abcdef'\''; make 'x'`, front+Marker+`'\''; make 'x'`, map[Kind]int{KindAssignment: 1})
	})
	t.Run("should_keep_a_command_visible_when_it_stands_behind_a_value_that_ends_with_a_backslash", func(t *testing.T) {
		one := map[Kind]int{KindAssignment: 1}
		for _, command := range []string{"$(echo ran >&2)", "`echo ran`", "$HOME"} {
			behind := `\'; X=` + command + `; echo 'done'`
			checkText(t, front+`C:\dir`+behind, front+Marker+behind, one)
			checkText(t, front+`a`+behind, front+`a`+behind, nil)
			// A quote inside the value, and a variable in front of it that no shell reads.
			checkText(t, front+`$a\'bcdef`+behind, front+Marker+behind, one)
			checkText(t, front+`a'\''bcdef`+behind, front+Marker+behind, one)
			// Between double quotes an apostrophe begins no string, so a shell
			// runs the command behind it.
			behind = `\'; echo "it'\''s ` + command + `"; echo 'x'`
			checkText(t, front+`C:\dir`+behind, front+Marker+behind, one)
			behind = `\' bc'\''d ` + command + `' x`
			checkText(t, front+`a`+behind, front+`a`+behind, nil)
		}
		// Without a command the apostrophe is a part of the value, and the last
		// one ends it if no closing quote stands behind it.
		checkText(t, front+`a\' bc'\''d' x`, front+Marker+`' x`, one)
		checkText(t, front+`a\'bcdefg\'\'' x`, front+Marker+`'\'' x`, one)
	})
}

// encoded returns text as it stands in a string that was put into a string,
// and so on, n times.
func encoded(text string, n int) string {
	for range n {
		text = string(quoted(text))
		text = text[1 : len(text)-1]
	}
	return text
}

func decoded(t *testing.T, text string, n int) string {
	t.Helper()
	for range n {
		next, err := jsontext.AppendUnquote(nil, `"`+text+`"`)
		if err != nil {
			t.Errorf("the filtered text is no string any more: %v", err)
			return ""
		}
		text = string(next)
	}
	return text
}

func TestEncodedDocuments(t *testing.T) {
	t.Run("should_change_only_the_value_when_a_document_is_encoded_again", func(t *testing.T) {
		upperToken := strings.ToUpper(token)
		for i, value := range []string{
			"two words", "abcdefg1", `ab"cdefgh`, `"abcdef"`, `C:\dir\file`, `ends with \`, `ends with "`, `a\"b\\"c\`, `\\\\\\`,
			"it's 'here'", `x", "y": "z`, "x " + upperToken + "=abcdef", `x ` + upperToken + `="abcdef"`, token + ": abcdefg1", "{[,:]} a",
		} {
			document := func(value string) string {
				return object("user", `a "b" \`, password, value, "note", "two words", upperToken, value, "next", "")
			}
			for n := range 4 {
				got, report := redactor.String(encoded(document(value), n))
				if decoded(t, got, n) != document(Marker) || report.RanOut || report.Counts[KindAssignment] < 2 {
					t.Errorf("value %d, encoded %d times more: the document has other changes, report %+v", i, n, report)
				}
			}
		}
	})
}

func TestBackslashesOfAQuote(t *testing.T) {
	one := map[Kind]int{KindAssignment: 1}
	t.Run("should_keep_the_backslashes_when_they_belong_to_a_quote", func(t *testing.T) {
		upperToken := strings.ToUpper(token)
		for _, escape := range escapes() {
			front, back := `"{`+escape+`"cmd`+escape+`":`+escape+`"X_`+upperToken+`=`, escape+`"}"`
			checkText(t, front+word+back, front+Marker+back, one)
			checkText(t, "--"+token+"="+word+escape+"'", "--"+token+"="+Marker+escape+"'", one)
			// Without a quote behind them they are a part of the value, as before.
			checkText(t, upperToken+"="+word+escape+" x", upperToken+"="+Marker+" x", one)
			// Seven backslashes are long enough for a value.
			checkText(t, upperToken+"="+escape+`"`, upperToken+"="+escape+`"`, nil)
		}
		// Two backslashes are one of the value, and one row finds all of it.
		checkText(t, token+`="ends with \\"`, token+`="`+Marker+`"`, one)
		checkText(t, token+`='ends with \\'`, token+`='`+Marker+`'`, one)
		// Behind these quotes no other one ends the value.
		checkText(t, token+`="abcdef\" $HOME"`, token+`="`+Marker+`\" $HOME"`, one)
		checkText(t, token+`="abcde\"`, token+`="`+Marker+`\"`, one)
		checkText(t, token+`='abcdef\'`, token+`='`+Marker+`\'`, one)
		checkText(t, token+`=\"abcdef\\\"gh$i\"`, token+`=\"`+Marker+`\\\"gh$i\"`, one)
		checkText(t, token+`="ab\"cdef\" $HOME"`, token+`="`+Marker+`\" $HOME"`, one)
		// These end the string around the value.
		for _, back := range []string{`"`, `\\"`, `\\\\"`} {
			checkText(t, `x "`+token+`=\"abcdef`+back+` y`, `x "`+token+`=\"`+Marker+back+` y`, one)
		}
	})
}

func TestEscapedQuotesThatStay(t *testing.T) {
	t.Run("should_keep_harmless_text_when_quotes_are_escaped", func(t *testing.T) {
		texts := []string{
			// The end of a text, and values that are too short.
			token + `\`, token + `=\`, token + `=\"`, token + `=\"\`, token + `=\"abcdef`, token + `=\"abcdef\`, token + "=\\\"abcdef\n\\\"",
			token + "=\\\"abcdef\r\\\"", token + "='ab\\'cdef\n'", token + "='ab\\'cdef\r'", token + "='abcdef\r'", token + `=\"éééé\"`,
			// A Windows path.
			`cd C:\Users\demo\` + token + `\ && dir "C:\\` + token + `\\" && set out=\"some words\"`,
			// Regular expressions.
			`grep -E "` + password + `\s*=\s*\"[^\"]+\"" f`, `grep "` + token + `=\"[^\"]*\"" f`, `(?i)\b` + token + `\b: \d{8,}`,
			// An escaped line feed or tab in a string of a program.
			`fmt.Println("Enter the ` + token + `:\nthen press a key")`, `"` + password + `:\t" + "some words"`,
			`printf "` + token + `: ` + word + `\n"`, `printf "` + token + `: abcdef1\n"`,
		}
		for _, escape := range escapes() {
			quote := escape + `"`
			member := func(name, value string) string {
				return "{" + quote + name + quote + ": " + quote + value + quote + "}"
			}
			texts = append(texts,
				member("note", "two words"), member("max_"+token+"s", "two words"), member(token, "abcde"), member(token, "$OTHER_NAME"),
				member(token, "$(gh auth status)"), member(token, "`cat file`"), token+"="+escape+"'$(gh auth status)"+escape+"'",
				member(token, "")+", "+member("user", "somebody"),
				// The text between two strings, the first of which ends with a name.
				"{"+quote+"label"+quote+": "+quote+"Enter "+password+":"+quote+","+escape+"n      "+quote+"next"+quote+": 1}",
				"["+quote+token+"="+quote+",       "+quote+"x"+quote+"]",
				"[{("+quote+token+":"+quote+")}]:;,([{"+escape+"r"+escape+"t"+quote+"x"+quote,
			)
		}
		for i, text := range texts {
			if got, report := redactor.String(text); got != text || report.Counts != nil {
				t.Errorf("text %d: %q became %q, report %+v", i, text, got, report)
			}
		}
	})
}

func TestOrderOfTheRows(t *testing.T) {
	t.Run("should_keep_an_assignment_hidden_when_a_new_row_could_take_its_name", func(t *testing.T) {
		checkText(t, password+`=\"abc `+token+`="`+word+`"`, password+`=\"`+Marker+`"`+Marker+`"`, map[Kind]int{KindAssignment: 2})
		checkText(t, token+`="abcdef\" `+password+`="`+word+`"`, token+`="`+Marker+`"`+Marker+`"`, map[Kind]int{KindAssignment: 3})
		// The second value is found in the second pass only.
		checkText(t, apiKey+`=\"abc `+password+`: "`+token+`='ab$cdef' `+word+`"`,
			apiKey+`=\"`+Marker+`"`+Marker+`"`, map[Kind]int{KindAssignment: 3})
		// The second pass takes the password of the URL whole. The last row
		// would count a part of it in the first pass.
		checkText(t, "https://user:--"+password+"=abc/defg;"+token+`=abcdefg1\z@host.example`, "https://user:"+Marker+"@host.example",
			map[Kind]int{KindAssignment: 1, KindURLPassword: 1})
	})
	t.Run("should_redact_the_front_of_a_value_when_a_token_stands_inside_it", func(t *testing.T) {
		key := "sk-" + chars(mixed, 20)
		checkText(t, password+": abcdefghi1/"+key+" x", password+": "+Marker+Marker+" x", map[Kind]int{KindSKKey: 1, KindAssignment: 1})
		for _, front := range []string{"abcdefghij/", "abcde1/"} {
			checkText(t, password+": "+front+key, password+": "+front+Marker, map[Kind]int{KindSKKey: 1})
		}
	})
}
