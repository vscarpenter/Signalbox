package redact

import (
	"maps"
	"reflect"
	"strings"
	"testing"
)

// checkToolInput filters document as a tool input. Its messages leave the
// document out, because it holds what looks like a secret.
func checkToolInput(t *testing.T, document, want string, truncated bool, counts map[Kind]int) {
	t.Helper()
	got, err := redactor.ToolInput([]byte(document))
	if err != nil {
		t.Fatalf("ToolInput returned an error: %v", err)
	}
	if got.Text != want {
		t.Errorf("the copy of %d bytes is not the expected one of %d bytes", len(got.Text), len(want))
	}
	if got.Truncated != truncated || !maps.Equal(got.Report.Counts, counts) {
		t.Errorf("truncated %v, counts %v, want %v and %v", got.Truncated, got.Report.Counts, truncated, counts)
	}
}

// openKeyBlock is a key block of n bytes without its end line. The filter
// makes the marker of it, so a copy stays short however much was read.
func openKeyBlock(n int) string {
	begin := strings.SplitAfter(keyBlock("", "\n"), "\n")[0]
	return begin + strings.Repeat("A", n-len(begin))
}

func TestToolInput(t *testing.T) {
	key := "sk-" + chars(mixed, 40)
	t.Run("should_equal_the_unbounded_walk_when_a_tool_input_is_small", func(t *testing.T) {
		for _, c := range secretCases() {
			document := object("command", c.text(), "n", "x", apiKey, "two words")
			want, report, err := redactor.JSON([]byte(document))
			if err != nil {
				t.Fatalf("%s: %v", c.name, err)
			}
			got, err := redactor.ToolInput([]byte(document))
			if err != nil || got.Text != string(want) || got.Truncated || !reflect.DeepEqual(got.Report, report) {
				t.Errorf("%s: the bounded walk differs, truncated %v, error %v", c.name, got.Truncated, err)
			}
		}
	})
	t.Run("should_filter_a_bounded_part_when_a_tool_input_is_megabytes_long", func(t *testing.T) {
		// One key stands in the part that is kept, one before the bound and one behind it.
		text := []byte(strings.Repeat("x ", 1<<20))
		for _, at := range []int{100, 100_000, 200_000} {
			copy(text[at:], key+" ")
		}
		filtered := strings.Replace(string(text), key, Marker, 1)
		document := object("content", string(text), "next", "ok")
		checkToolInput(t, document, (`{"content":"` + filtered)[:65536], true, map[Kind]int{KindSKKey: 2})
	})
}

func TestToolInputBound(t *testing.T) {
	key := "sk-" + chars(mixed, 40)
	t.Run("should_leave_no_half_secret_when_the_bound_cuts_a_value", func(t *testing.T) {
		// The bound leaves ten characters of the key, which match no pattern.
		text := strings.Repeat("x ", 5000)
		block := openKeyBlock(maxRead - len(text) - 10)
		document := object("a", block, "b", text+key, "c", "ok")
		want := `{"a":"` + Marker + `","b":"` + text[:len(text)+10-4096] + Marker + `"`
		checkToolInput(t, document, want, true, map[Kind]int{KindPrivateKey: 1})

		// A whole key block in front makes the filtered text shorter than the
		// part that was read. The 4096 bytes count from the end of the filtered
		// text.
		text = text[:5000]
		closed := openKeyBlock(10_000) + "\n" + strings.Split(keyBlock("", "\n"), "\n")[2]
		block = openKeyBlock(maxRead - len(closed) - len(text) - 10)
		document = object("a", block, "b", closed+text+key, "c", "ok")
		want = `{"a":"` + Marker + `","b":"` + Marker + text[:len(text)+10-4096] + Marker + `"`
		checkToolInput(t, document, want, true, map[Kind]int{KindPrivateKey: 2})
	})
	t.Run("should_replace_the_whole_part_when_the_bound_leaves_a_short_one", func(t *testing.T) {
		document := object("a", openKeyBlock(maxRead-3), "b", "abcdef", "c", "ok")
		checkToolInput(t, document, `{"a":"`+Marker+`","b":"`+Marker+`"`, true, map[Kind]int{KindPrivateKey: 1})
	})
	t.Run("should_not_be_cut_when_the_string_values_end_at_the_bound", func(t *testing.T) {
		document := object("a", openKeyBlock(131072), "b", "")
		checkToolInput(t, document, `{"a":"`+Marker+`","b":""}`, false, map[Kind]int{KindPrivateKey: 1})
	})
	t.Run("should_replace_the_next_value_when_the_bound_leaves_nothing_of_it", func(t *testing.T) {
		want := `{"a":"` + Marker + `","b":"` + Marker + `"`
		// In the second document one byte is left, and the next character has two.
		for _, document := range []string{
			object("a", openKeyBlock(maxRead), "b", "ok"),
			object("a", openKeyBlock(maxRead-1), "b", "é"),
		} {
			checkToolInput(t, document, want, true, map[Kind]int{KindPrivateKey: 1})
		}
	})
	t.Run("should_end_the_copy_at_the_value_that_does_not_fit_when_the_bound_is_anywhere", func(t *testing.T) {
		// The values have 7, 0, 2 and 1 bytes. A value that is cut loses more at
		// its end than these have, so nothing but the marker is left of it.
		document := object("a", "aé€b", "b", "", "c", "é", "d", "x")
		for _, c := range []struct {
			from, to int
			want     string
		}{
			{0, 6, `{"a":"` + Marker + `"`},
			{7, 8, `{"a":"aé€b","b":"","c":"` + Marker + `"`},
			{9, 9, `{"a":"aé€b","b":"","c":"é","d":"` + Marker + `"`},
			{10, 11, document},
		} {
			for bound := c.from; bound <= c.to; bound++ {
				w, err := redactor.walk([]byte(document), nil, bound, maxWritten)
				if err != nil {
					t.Fatalf("bound %d: %v", bound, err)
				}
				if got := string(w.out); got != c.want || w.stopped != (c.want != document) {
					t.Errorf("bound %d: %s, stopped %v, want %s", bound, got, w.stopped, c.want)
				}
			}
		}
	})
}

func TestToolInputCut(t *testing.T) {
	key := "sk-" + chars(mixed, 40)
	const front = `{"a":"`
	t.Run("should_keep_the_marker_whole_when_the_copy_is_cut_inside_it", func(t *testing.T) {
		for _, inside := range []int{1, len(Marker) - 1} {
			text := strings.Repeat(" ", maxWritten-len(front)-inside)
			checkToolInput(t, object("a", text+key), front+text, true, map[Kind]int{KindSKKey: 1})

			// A name is not filtered, but it can hold the marker itself.
			name := strings.Repeat(" ", maxWritten-len(`{"`)-inside)
			checkToolInput(t, object(name+Marker+" and more", "x"), `{"`+name, true, nil)
		}
		text := strings.Repeat(" ", maxWritten-len(front)-len(Marker))
		checkToolInput(t, object("a", text+key), front+text+Marker, true, map[Kind]int{KindSKKey: 1})
	})
	t.Run("should_be_cut_only_when_the_copy_is_over_the_limit", func(t *testing.T) {
		document := object("a", strings.Repeat(" ", maxWritten-len(front)-2))
		checkToolInput(t, document, document, false, nil)
		document = object("a", strings.Repeat(" ", maxWritten-len(front)-1))
		checkToolInput(t, document, document[:maxWritten], true, nil)
	})
	t.Run("should_be_cut_when_escapes_make_the_copy_longer", func(t *testing.T) {
		document := front + strings.Repeat("\u202e", 13_000) + `"}`
		checkToolInput(t, document, (front + strings.Repeat(`\u202e`, 13_000))[:maxWritten], true, nil)
	})
	t.Run("should_stop_writing_when_a_member_name_is_longer_than_the_copy", func(t *testing.T) {
		document := `{"` + strings.Repeat("\u202e", 100_000) + `":"x"}`
		w, err := redactor.walk([]byte(document), nil, maxRead, maxWritten)
		if err != nil {
			t.Fatal(err)
		}
		// The end of a marker and one escape may stand behind the limit.
		if most := maxWritten + len(Marker) + len(`\u202e`); len(w.out) > most {
			t.Errorf("%d bytes written, want at most %d", len(w.out), most)
		}
		checkToolInput(t, document, (`{"` + strings.Repeat(`\u202e`, 100_000))[:maxWritten], true, nil)
	})
	t.Run("should_split_no_character_when_the_limit_is_inside_it", func(t *testing.T) {
		for _, c := range []struct {
			text string
			n    int
			want string
		}{
			{"aé€b", 2, "a"}, {"aé€b", 3, "aé"}, {"aé€b", 5, "aé"}, {"aé€b", 6, "aé€"}, {"aé€b", 7, "aé€b"}, {"aé€b", 9, "aé€b"},
			{"é", 1, ""}, {"ab", 0, ""}, {"ab", -4096, ""}, {"", 0, ""}, {"", -4096, ""},
			{Marker + Marker, 10, Marker}, {Marker + Marker, 11, Marker}, {Marker + Marker, 19, Marker}, {Marker, 9, ""},
		} {
			if got := cut(c.text, c.n); got != c.want {
				t.Errorf("cut(%q, %d) = %q, want %q", c.text, c.n, got, c.want)
			}
		}
	})
}
