package glob

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// matchCase is one pattern with paths it must match and paths it must not.
type matchCase struct {
	pattern string
	matches []string
	misses  []string
}

// matchTests give each matching rule a name. Every pattern that can match has
// a path on each side, so neither a matcher that always says yes nor one that
// always says no passes a rule.
var matchTests = []struct {
	name  string
	cases []matchCase
}{
	// "**" as a whole segment.
	{
		name: "should_match_nested_file_when_pattern_has_leading_double_star",
		cases: []matchCase{{
			pattern: "**/auth/**",
			matches: []string{"auth/mw.go", "internal/auth/mw.go", "internal/api/auth/session/token.go"},
			misses:  []string{"author/x.go", "internal/authz/x.go", "internal/auth"},
		}},
	},
	{
		name: "should_match_directory_contents_when_pattern_ends_with_double_star",
		cases: []matchCase{{
			pattern: "prisma/migrations/**",
			matches: []string{"prisma/migrations/001.sql", "prisma/migrations/2026/01_init/migration.sql"},
			misses:  []string{"prisma/migrations", "prisma/schema.prisma", "app/prisma/migrations/001.sql"},
		}},
	},
	{
		name: "should_match_any_number_of_directories_when_double_star_is_in_the_middle",
		cases: []matchCase{
			{
				pattern: "src/**/keys.go",
				matches: []string{"src/keys.go", "src/a/keys.go", "src/a/b/keys.go"},
				misses:  []string{"src/akeys.go", "srckeys.go", "lib/src/keys.go"},
			},
			// The first "a" is not followed by "b", so the matcher has to go on to the second.
			{pattern: "**/a/b", matches: []string{"a/x/a/b", "a/a/b"}, misses: []string{"a/x/b"}},
			// The match starts inside the first attempt, one segment after its start.
			{pattern: "**/a/a/b", matches: []string{"a/a/a/b"}, misses: []string{"a/b"}},
		},
	},

	// "*" and "?" stay inside one segment.
	{
		name: "should_not_match_sibling_when_single_star_would_cross_a_slash",
		cases: []matchCase{
			{pattern: "docs/*.md", matches: []string{"docs/a.md"}, misses: []string{"docs/sub/a.md", "docs/a.mdx"}},
			{pattern: "src/*/keys.go", matches: []string{"src/a/keys.go"}, misses: []string{"src/a/b/keys.go", "src/keys.go"}},
			{pattern: "a?b", matches: []string{"axb"}, misses: []string{"a/b"}},
		},
	},
	{
		name: "should_match_any_run_of_characters_when_segment_has_stars",
		cases: []matchCase{
			// The empty run counts, and a leading dot is an ordinary character.
			{pattern: "docs/*.md", matches: []string{"docs/.md", "docs/a.b.md"}, misses: []string{"docs/md"}},
			{pattern: "config/*", matches: []string{"config/.env"}, misses: []string{"config"}},
			// The first "b" is not followed by "c", so the matcher has to go on to the second.
			{pattern: "a*bc*", matches: []string{"abxbc", "abc"}, misses: []string{"abxb", "xabc"}},
			// The match starts inside the first attempt, one character after its start.
			{pattern: "*aab", matches: []string{"aaab"}, misses: []string{"ab"}},
		},
	},
	{
		name: "should_match_exactly_one_character_when_pattern_has_question_mark",
		cases: []matchCase{
			// One character may be two or three bytes, or one byte that is not valid UTF-8.
			{pattern: "v?.txt", matches: []string{"v1.txt", "v\u00e9.txt", "v\u20ac.txt", "v\xff.txt"}, misses: []string{"v.txt", "v12.txt"}},
			// "*" gives way by whole characters, so the three bytes of a euro sign never count as two.
			{pattern: "*??", matches: []string{"ab", "\u20ac\u20ac"}, misses: []string{"a", "\u20ac"}},
			{pattern: "*??ab", matches: []string{"xyab", "\u20ac\u20acab"}, misses: []string{"xab", "\u20acab"}},
		},
	},
	{
		// "*" is a legal character in a file name. Only a star in the pattern is special.
		name: "should_match_as_usual_when_path_has_stars_in_its_names",
		cases: []matchCase{
			{pattern: "config/*", matches: []string{"config/*ab"}, misses: []string{"*/ab"}},
			{pattern: "docs/**/x", matches: []string{"docs/**/y/x"}, misses: []string{"docs/**"}},
		},
	},

	// Where a pattern applies.
	{
		name: "should_match_at_any_depth_when_pattern_has_no_slash",
		cases: []matchCase{
			{pattern: "*.pem", matches: []string{"a.pem", "keys/prod/a.pem"}, misses: []string{"a.pem.bak", "keys/a.pub"}},
			{pattern: "Makefile", matches: []string{"Makefile", "tools/Makefile"}, misses: []string{"GNUMakefile", "Makefile.in"}},
		},
	},
	{
		name: "should_match_only_from_the_root_when_pattern_has_a_slash_before_its_end",
		cases: []matchCase{{
			pattern: "config/secrets.yml",
			matches: []string{"config/secrets.yml"},
			misses:  []string{"app/config/secrets.yml", "config/app/secrets.yml"},
		}},
	},
	{
		name: "should_match_everything_below_when_pattern_names_a_directory",
		cases: []matchCase{
			// A trailing slash: what lies below, at any depth, and never the name itself.
			{pattern: "secrets/", matches: []string{"secrets/a", "app/secrets/a/b"}, misses: []string{"secrets", "app/secrets", "secrets.txt"}},
			{pattern: "prisma/migrations/", matches: []string{"prisma/migrations/001.sql"}, misses: []string{"prisma/migrations", "app/prisma/migrations/001.sql"}},
			{pattern: "a/**/", matches: []string{"a/b/c"}, misses: []string{"a/b"}},
			// No trailing slash: the name itself as well.
			{pattern: "prisma/migrations", matches: []string{"prisma/migrations", "prisma/migrations/2026/init.sql"}, misses: []string{"prisma/migrations2/001.sql", "prisma"}},
			// "docs/*" matches the directory docs/api, and with it what lies below.
			{pattern: "docs/*", matches: []string{"docs/a.md", "docs/api/index.md"}, misses: []string{"docs"}},
		},
	},
	{
		// Each example of the product spec at depth zero, one and three, and one near miss.
		name: "should_match_spec_examples_when_given_workflow_migration_and_auth_globs",
		cases: []matchCase{
			{
				pattern: ".github/workflows/**",
				matches: []string{".github/workflows/ci.yml", ".github/workflows/deploy/prod.yml", ".github/workflows/a/b/c/job.yml"},
				misses:  []string{".github/workflows-old/ci.yml"},
			},
			{
				pattern: "prisma/migrations/**",
				matches: []string{"prisma/migrations/001.sql", "prisma/migrations/2026/init.sql", "prisma/migrations/2026/01_init/steps/up.sql"},
				misses:  []string{"prisma/schema.prisma"},
			},
			{
				pattern: "**/auth/**",
				matches: []string{"auth/mw.go", "internal/auth/mw.go", "services/api/internal/auth/mw.go"},
				misses:  []string{"internal/authz/mw.go"},
			},
		},
	},

	// Everything but "*", "?" and "/" stands for itself.
	{
		name: "should_not_match_when_path_differs_only_in_case",
		cases: []matchCase{{
			pattern: ".github/workflows/**",
			matches: []string{".github/workflows/ci.yml"},
			misses:  []string{".GitHub/workflows/ci.yml", ".github/Workflows/ci.yml"},
		}},
	},
	{
		name: "should_match_the_same_bytes_when_pattern_has_other_punctuation",
		cases: []matchCase{{
			pattern: "#a]b}!c d",
			matches: []string{"#a]b}!c d", "notes/#a]b}!c d"},
			misses:  []string{"a]b}!c d"},
		}},
	},

	// The path is cleaned before it is compared.
	{
		name: "should_match_the_cleaned_path_when_path_has_dot_or_parent_segments",
		cases: []matchCase{
			{pattern: "a/b", matches: []string{"./a/b", "a//b", "a/./b", "a/x/../b", "a/b/"}, misses: []string{"a/b/.."}},
			// ".." is resolved first, so the second path is not below secrets.
			{pattern: "secrets/**", matches: []string{"public/../secrets/key"}, misses: []string{"secrets/../public/key"}},
		},
	},
	{
		name: "should_not_match_when_path_is_empty_absolute_or_escapes_the_root",
		cases: []matchCase{{
			pattern: "**",
			matches: []string{"a", "a/b"},
			misses:  []string{"", ".", "/a", "../a", "a/../../b"},
		}},
	},
}

func TestMatch(t *testing.T) {
	for _, tt := range matchTests {
		t.Run(tt.name, func(t *testing.T) {
			for _, c := range tt.cases {
				checkMatchCase(t, c)
			}
		})
	}
}

// checkMatchCase compiles the pattern of c and reports each path that lands
// on the wrong side.
func checkMatchCase(t *testing.T, c matchCase) {
	t.Helper()
	compiled, err := Compile(c.pattern)
	if err != nil {
		t.Fatalf("Compile(%q) error = %v, want none", c.pattern, err)
	}
	for _, relPath := range c.matches {
		if !compiled.Match(relPath) {
			t.Errorf("Compile(%q).Match(%q) = false, want true", c.pattern, relPath)
		}
	}
	for _, relPath := range c.misses {
		if compiled.Match(relPath) {
			t.Errorf("Compile(%q).Match(%q) = true, want false", c.pattern, relPath)
		}
	}
}

// TestMatchCost holds the bound on the work of one Match. A matcher that
// tries every way to place twenty stars never comes back with the "no", and
// the test then fails by its timeout.
func TestMatchCost(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		match   string
		miss    string
	}{
		{
			name:    "should_finish_when_pattern_has_twenty_double_stars_and_path_has_two_hundred_segments",
			pattern: strings.Repeat("**/a/", 20) + "b",
			match:   strings.Repeat("a/", 199) + "b",
			miss:    strings.Repeat("a/", 199) + "a",
		},
		{
			name:    "should_finish_when_segment_has_twenty_stars_and_name_has_two_hundred_characters",
			pattern: strings.Repeat("*a", 20) + "b",
			match:   strings.Repeat("a", 199) + "b",
			miss:    strings.Repeat("a", 200),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkMatchCase(t, matchCase{pattern: tt.pattern, matches: []string{tt.match}, misses: []string{tt.miss}})
		})
	}
}

// rejection is a pattern that Compile must refuse, with the kind and the
// byte that the error must name.
type rejection struct {
	pattern string
	kind    Kind
	offset  int
}

var compileTests = []struct {
	name    string
	rejects []rejection
	accepts []string // near misses that are valid patterns
}{
	{
		name: "should_reject_pattern_when_it_contains_parent_segment",
		rejects: []rejection{
			{"..", KindParentSegment, 0},
			{"../a", KindParentSegment, 0},
			{"a/../b", KindParentSegment, 2},
			{"a/b/..", KindParentSegment, 4},
			{"a/../", KindParentSegment, 2},
			{"**/..", KindParentSegment, 3},
		},
		// Two dots are a parent segment only when they are the whole segment.
		accepts: []string{"...", "a..b", "..a/b", "a/b.."},
	},
	{
		// A cleaned path has no "." segment, so such a pattern would match nothing.
		name: "should_reject_pattern_when_it_contains_dot_segment",
		rejects: []rejection{
			{".", KindDotSegment, 0},
			{"./.github/workflows/**", KindDotSegment, 0},
			{"a/./b", KindDotSegment, 2},
			{"a/.", KindDotSegment, 2},
			{"a/./", KindDotSegment, 2},
		},
		accepts: []string{".a", "a.", "a/.b/c"},
	},
	{
		// One row for each kind, and a second where the position differs.
		name: "should_return_typed_error_when_pattern_is_empty_absolute_backslashed_or_unsupported",
		rejects: []rejection{
			{"", KindEmpty, 0},
			{"/etc/passwd", KindAbsolute, 0},
			{"/", KindAbsolute, 0},
			{`src\auth`, KindBackslash, 3},
			{"src/[ab].go", KindCharacterClass, 4},
			{"*.{js,ts}", KindBraceList, 2},
			{"!keep.me", KindNegation, 0},
			{"src/**.go", KindDoubleStar, 4},
			{"src/a**", KindDoubleStar, 5},
			{"***", KindDoubleStar, 0},
			{"a//b", KindEmptySegment, 2},
			{"a//", KindEmptySegment, 2},
		},
		accepts: []string{"a]b", "a}b", "a!b", "a/!x", "*", "?", "**", "a/**/b/"},
	},
	{
		name: "should_name_the_leftmost_problem_when_pattern_has_several",
		rejects: []rejection{
			{`a\b/..`, KindBackslash, 1},
			{`../a\b`, KindParentSegment, 0},
			{"a[**", KindCharacterClass, 1},
			{"a**[", KindDoubleStar, 1},
			{`!\`, KindNegation, 0},
		},
	},
}

func TestCompile(t *testing.T) {
	for _, tt := range compileTests {
		t.Run(tt.name, func(t *testing.T) {
			for _, r := range tt.rejects {
				checkRejection(t, r)
			}
			for _, pattern := range tt.accepts {
				if _, err := Compile(pattern); err != nil {
					t.Errorf("Compile(%q) error = %v, want none", pattern, err)
				}
			}
		})
	}
}

// checkRejection reports a Compile that accepts the pattern of r, or that
// refuses it with another error than the one r describes.
func checkRejection(t *testing.T, r rejection) {
	t.Helper()
	compiled, err := Compile(r.pattern)
	var patternErr *PatternError
	if !errors.As(err, &patternErr) {
		t.Errorf("Compile(%q) error = %v, want a *PatternError", r.pattern, err)
		return
	}
	if compiled != nil {
		t.Errorf("Compile(%q) returned a pattern next to its error", r.pattern)
	}
	want := PatternError{Pattern: r.pattern, Kind: r.kind, Offset: r.offset}
	if *patternErr != want {
		t.Errorf("Compile(%q) error = %+v, want %+v", r.pattern, *patternErr, want)
	}
}

func TestPatternError(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		want    string
	}{
		{
			name:    "should_name_the_pattern_the_byte_and_the_problem_when_printed",
			pattern: "a/../b",
			want:    `glob: pattern "a/../b", byte 2: ".." segment: a pattern cannot leave the repository`,
		},
		{
			// A pattern is text that somebody sent. A line break in it must
			// not split the message into two lines.
			name:    "should_show_a_newline_as_an_escape_when_the_pattern_holds_one",
			pattern: "a\n/[",
			want:    `glob: pattern "a\n/[", byte 3: "[": character classes are not supported`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Compile(tt.pattern)
			if err == nil || err.Error() != tt.want {
				t.Errorf("Compile(%q) error = %v, want %s", tt.pattern, err, tt.want)
			}
		})
	}
}

// cleaning is a path with what CleanRel must return for it.
type cleaning struct {
	relPath string
	want    string
	wantErr error
}

var cleanRelTests = []struct {
	name string
	rows []cleaning
}{
	{
		name: "should_return_the_one_spelling_when_path_has_dot_parent_or_empty_segments",
		rows: []cleaning{
			{relPath: "a/b", want: "a/b"},
			{relPath: "./a/b", want: "a/b"},
			{relPath: "a//b", want: "a/b"},
			{relPath: "a/./b", want: "a/b"},
			{relPath: "a/x/../b", want: "a/b"},
			{relPath: "a/b/", want: "a/b"},
			// Dots are special only as a whole segment, and a backslash is an ordinary byte.
			{relPath: "..a/b..", want: "..a/b.."},
			{relPath: `a\..\b`, want: `a\..\b`},
		},
	},
	{
		name: "should_return_error_when_path_is_absolute_or_escapes_the_root",
		rows: []cleaning{
			{relPath: "/etc/passwd", wantErr: ErrAbsolutePath},
			{relPath: "/", wantErr: ErrAbsolutePath},
			{relPath: "../a", wantErr: ErrEscapesRoot},
			{relPath: "..", wantErr: ErrEscapesRoot},
			{relPath: "a/../../b", wantErr: ErrEscapesRoot},
		},
	},
	{
		name: "should_return_error_when_path_is_empty_or_names_the_root_itself",
		rows: []cleaning{
			{relPath: "", wantErr: ErrEmptyPath},
			{relPath: ".", wantErr: ErrEmptyPath},
			{relPath: "./", wantErr: ErrEmptyPath},
			{relPath: "a/..", wantErr: ErrEmptyPath},
		},
	},
}

func TestCleanRel(t *testing.T) {
	for _, tt := range cleanRelTests {
		t.Run(tt.name, func(t *testing.T) {
			for _, row := range tt.rows {
				got, err := CleanRel(row.relPath)
				if got != row.want || !errors.Is(err, row.wantErr) {
					t.Errorf("CleanRel(%q) = %q, %v; want %q, %v", row.relPath, got, err, row.want, row.wantErr)
				}
			}
		})
	}
}

// FuzzMatch gives Compile, CleanRel and Match arbitrary text. None of them
// may panic, and what they return has to hang together. The rows of the
// tables above are the seeds, so a plain "go test" runs them as well.
func FuzzMatch(f *testing.F) {
	for _, tt := range matchTests {
		for _, c := range tt.cases {
			for _, relPath := range slices.Concat(c.matches, c.misses) {
				f.Add(c.pattern, relPath)
			}
		}
	}
	for _, tt := range compileTests {
		for _, r := range tt.rejects {
			f.Add(r.pattern, r.pattern)
		}
	}
	f.Fuzz(func(t *testing.T, pattern, relPath string) {
		cleaned, cleanErr := CleanRel(relPath)
		if cleanErr == nil {
			checkCleaned(t, relPath, cleaned)
		}
		compiled, err := Compile(pattern)
		if err != nil {
			checkPatternError(t, pattern, compiled, err)
			return
		}
		checkCanMatch(t, pattern, compiled)
		matched := compiled.Match(relPath)
		switch {
		case cleanErr != nil && matched:
			t.Errorf("Compile(%q).Match(%q) = true, and CleanRel rejects that path: %v", pattern, relPath, cleanErr)
		case cleanErr == nil && matched != compiled.Match(cleaned):
			t.Errorf("Compile(%q) answers %v for %q and not for its cleaned form %q", pattern, matched, relPath, cleaned)
		case matched && !compiled.Match(cleaned+"/below"):
			t.Errorf("Compile(%q) matches %q and not %q below it", pattern, cleaned, cleaned+"/below")
		}
	})
}

// checkCanMatch reports a pattern that Compile accepts and that matches no
// path. With an "x" for each star and question mark, and one more name below,
// a pattern spells a path that it has to match.
func checkCanMatch(t *testing.T, pattern string, compiled *Pattern) {
	t.Helper()
	relPath := strings.NewReplacer("*", "x", "?", "x").Replace(pattern) + "/x"
	if !compiled.Match(relPath) {
		t.Errorf("Compile(%q).Match(%q) = false, want true", pattern, relPath)
	}
}

// checkCleaned reports a result of CleanRel that is not in the one spelling:
// segments that are not empty, "." or "..", and the same again when cleaned
// twice. A cleaned path that is a valid pattern must also match itself.
func checkCleaned(t *testing.T, relPath, cleaned string) {
	t.Helper()
	for _, segment := range strings.Split(cleaned, "/") {
		if segment == "" || segment == "." || segment == ".." {
			t.Errorf("CleanRel(%q) = %q, which has the segment %q", relPath, cleaned, segment)
		}
	}
	if again, err := CleanRel(cleaned); again != cleaned || err != nil {
		t.Errorf("CleanRel(%q) = %q, %v; want the cleaned path back", cleaned, again, err)
	}
	if self, err := Compile(cleaned); err == nil && !self.Match(cleaned) {
		t.Errorf("Compile(%q).Match(%q) = false, want true", cleaned, cleaned)
	}
}

// checkPatternError reports a failed Compile that does not return exactly a
// *PatternError which names the pattern and a byte inside it.
func checkPatternError(t *testing.T, pattern string, compiled *Pattern, err error) {
	t.Helper()
	var patternErr *PatternError
	if !errors.As(err, &patternErr) {
		t.Fatalf("Compile(%q) error = %v, want a *PatternError", pattern, err)
	}
	if compiled != nil || patternErr.Pattern != pattern || patternErr.Kind == "" {
		t.Errorf("Compile(%q) = %v, %+v; want no pattern, and an error with the pattern and a kind", pattern, compiled, *patternErr)
	}
	// An empty pattern has no byte to name, so its error names byte 0.
	if last := max(len(pattern)-1, 0); patternErr.Offset < 0 || patternErr.Offset > last {
		t.Errorf("Compile(%q) error names byte %d, which is outside the pattern", pattern, patternErr.Offset)
	}
}
