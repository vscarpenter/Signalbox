// Package glob matches repository-relative paths against patterns in the
// style of a .gitignore file. Go's path.Match has no "**" and its "*" stops
// at a slash, so with it ".github/workflows/**" covers one directory level
// and misses every file below that.
//
// A pattern is split on "/" and matched segment by segment:
//
//	**  as a whole segment: any number of segments, none included.
//	    As the last segment it needs at least one.
//	*   any run of characters inside one segment, the empty run included
//	?   exactly one character inside one segment
//
// Everything else stands for itself, byte for byte. Matching is
// case-sensitive, and a leading dot is an ordinary character.
//
// A pattern with a slash before its last character is anchored at the
// repository root. Any other pattern matches at any depth, as if it began
// with "**/". A trailing slash limits a pattern to what lies below a
// directory of that name.
//
// A pattern that matches a directory matches everything below it too:
// "prisma/migrations" covers "prisma/migrations/001.sql", and "docs/*" covers
// "docs/api/index.md" through the directory "docs/api". The reading is wide
// on purpose. The callers guard protected paths, and a path that fails to
// match is a path left unguarded.
//
//	workflows, err := glob.Compile(".github/workflows/**")
//	if err != nil {
//		return err // a *glob.PatternError
//	}
//	workflows.Match(".github/workflows/deploy/prod.yml") // true
//
// The package compares text and reads no file. It cannot tell a directory
// from a file or follow a symbolic link, and it does not promise to agree
// with git on every pattern.
package glob

import (
	"errors"
	"fmt"
	"path"
	"strings"
	"unicode/utf8"
)

// doubleStar is the pattern segment that stands for any number of segments.
const doubleStar = "**"

// A Pattern is a compiled pattern. Only Compile makes a usable one: the zero
// Pattern matches every path, and Match panics on a nil *Pattern. A Pattern
// never changes, so several goroutines may use it at once.
type Pattern struct {
	// segments is the pattern in the form that matchSegments takes. See
	// normalize.
	segments []string
}

// Kind says why Compile rejected a pattern. Its text is written for the
// person who typed the pattern.
type Kind string

// The kinds of a PatternError. A file name that holds one of the rejected
// characters can still be matched: "?" stands for any one character.
const (
	KindEmpty          Kind = "empty pattern"
	KindAbsolute       Kind = "leading slash: a pattern is relative to the repository root"
	KindNegation       Kind = `leading "!": negation is not supported`
	KindParentSegment  Kind = `".." segment: a pattern cannot leave the repository`
	KindDotSegment     Kind = `"." segment: write the pattern without it`
	KindEmptySegment   Kind = "empty segment: two slashes in a row"
	KindBackslash      Kind = `backslash: the separator is "/", and nothing can be escaped`
	KindCharacterClass Kind = `"[": character classes are not supported`
	KindBraceList      Kind = `"{": brace lists are not supported`
	KindDoubleStar     Kind = `"**" next to other characters: it has to be a whole segment`
)

// A PatternError is the error that Compile returns.
type PatternError struct {
	Pattern string // the pattern as it was given
	Kind    Kind   // what is wrong with it
	Offset  int    // the byte of Pattern where that starts
}

func (e *PatternError) Error() string {
	// %q, because the pattern is text that somebody sent. A line break in it
	// must not split the message into two lines.
	return fmt.Sprintf("glob: pattern %q, byte %d: %s", e.Pattern, e.Offset, e.Kind)
}

// Compile checks pattern and returns it in compiled form. Its error is always
// a *PatternError, which names the leftmost problem.
//
// Compile refuses an empty pattern, a leading slash, an empty segment, a "."
// or ".." segment, and the syntax of other glob dialects: a backslash, "[",
// "{", a leading "!", and "**" next to other characters. The mistake then
// shows when the pattern is saved, and not as a path that silently fails to
// match. A cleaned path has no "." segment, so "./src/**" would match nothing.
func Compile(pattern string) (*Pattern, error) {
	fail := func(kind Kind, offset int) (*Pattern, error) {
		return nil, &PatternError{Pattern: pattern, Kind: kind, Offset: offset}
	}
	switch {
	case pattern == "":
		return fail(KindEmpty, 0)
	case pattern[0] == '/':
		return fail(KindAbsolute, 0)
	case pattern[0] == '!':
		return fail(KindNegation, 0)
	}
	body := strings.TrimSuffix(pattern, "/")
	segments := strings.Split(body, "/")
	offset := 0
	for _, segment := range segments {
		if kind, at := segmentProblem(segment); kind != "" {
			return fail(kind, offset+at)
		}
		offset += len(segment) + 1
	}
	return &Pattern{segments: normalize(segments, body != pattern)}, nil
}

// segmentProblem returns what is wrong with one segment of a pattern and the
// byte of the segment where that starts. kind is empty when nothing is wrong.
func segmentProblem(segment string) (kind Kind, at int) {
	switch segment {
	case "":
		return KindEmptySegment, 0
	case "..":
		return KindParentSegment, 0
	case ".":
		return KindDotSegment, 0
	case doubleStar:
		return "", 0
	}
	for i := range len(segment) {
		switch {
		case segment[i] == '\\':
			return KindBackslash, i
		case segment[i] == '[':
			return KindCharacterClass, i
		case segment[i] == '{':
			return KindBraceList, i
		case strings.HasPrefix(segment[i:], doubleStar):
			return KindDoubleStar, i
		}
	}
	return "", 0
}

// normalize turns the segments of a checked pattern into the form that
// matchSegments takes. A match there may end at any directory of the path,
// because what lies below a matched directory matches too. So:
//
//   - a pattern without a slash gets a leading "**", to match at any depth;
//   - a last "**" becomes "*": it stands for one segment at least, and what
//     lies below that segment matches anyway;
//   - a trailing slash becomes one more "*": something has to lie below the
//     directory that the pattern names.
func normalize(segments []string, directoryOnly bool) []string {
	if len(segments) == 1 {
		segments = []string{doubleStar, segments[0]}
	}
	if last := len(segments) - 1; segments[last] == doubleStar {
		segments[last] = "*"
	}
	if directoryOnly {
		segments = append(segments, "*")
	}
	return segments
}

// Match reports whether the pattern matches relPath, a path relative to the
// repository root. The path is cleaned first, as CleanRel does it, so
// "./a/b", "a//b" and "a/x/../b" all match as "a/b". A path that CleanRel
// rejects matches nothing.
//
// The work is at most the length of the pattern times the length of the path.
// The package limits neither length. A caller that takes both from outside
// has to, because a pattern and a path of 100 KB each take seconds.
func (p *Pattern) Match(relPath string) bool {
	cleaned, err := CleanRel(relPath)
	if err != nil {
		return false
	}
	return matchSegments(p.segments, strings.Split(cleaned, "/"))
}

// matchSegments reports whether pattern matches the segments of a path, or a
// leading run of them, which is a directory that the path lies below.
//
// It walks both lists once. When a segment does not fit, it goes back to the
// last "**" and lets that one take a segment more. Going back to an earlier
// "**" never helps: if the earlier one took more, the later one would be left
// with the same choices or fewer. So the work is at most the product of the
// two lengths, however many "**" the pattern has.
//
// The "**" case has to come first: a directory may be named "**" too, and
// comparing the names would then use up the "**" of the pattern on it.
func matchSegments(pattern, segments []string) bool {
	p, s := 0, 0
	resumeP, resumeS := -1, 0 // where each list goes on after the last "**"
	for p < len(pattern) {
		switch {
		case pattern[p] == doubleStar:
			p++
			resumeP, resumeS = p, s
		case s < len(segments) && matchName(pattern[p], segments[s]):
			p++
			s++
		case resumeP >= 0 && s < len(segments):
			resumeS++
			p, s = resumeP, resumeS
		default:
			return false
		}
	}
	return true
}

// matchName reports whether name, one segment of a path, matches glob, one
// segment of a pattern. It works as matchSegments does, with "*" in the place
// of "**" and characters in the place of segments, except that the whole
// name has to match. "?" takes one whole character, and "*" gives way by
// whole characters, so the bytes of one character never count as two. The
// wildcard cases come first here as well: "*" is legal in a file name.
func matchName(glob, name string) bool {
	g, n := 0, 0
	resumeG, resumeN := -1, 0 // where each string goes on after the last "*"
	for n < len(name) {
		switch {
		case g < len(glob) && glob[g] == '*':
			g++
			resumeG, resumeN = g, n
		case g < len(glob) && glob[g] == '?':
			g++
			n += characterLen(name[n:])
		case g < len(glob) && glob[g] == name[n]:
			g++
			n++
		case resumeG >= 0:
			resumeN += characterLen(name[resumeN:])
			g, n = resumeG, resumeN
		default:
			return false
		}
	}
	// The name is used up. What is left of the glob may only be stars.
	return strings.Trim(glob[g:], "*") == ""
}

// characterLen returns the number of bytes in the first character of s,
// which must not be empty. A byte that is not part of valid UTF-8 counts as a
// character of its own.
func characterLen(s string) int {
	_, size := utf8.DecodeRuneInString(s)
	return size
}

// The errors of CleanRel.
var (
	ErrEmptyPath    = errors.New("glob: path is empty or names the root itself")
	ErrAbsolutePath = errors.New("glob: path is absolute")
	ErrEscapesRoot  = errors.New("glob: path climbs above the root")
)

// CleanRel returns relPath in the one spelling that Match compares: its
// segments joined by single slashes, none of them empty, "." or "..". A ".."
// is resolved against the segment before it, and a trailing slash is dropped.
//
// CleanRel works on the text alone. It does not follow a symbolic link. A
// backslash is an ordinary byte to it, as it is in a file name on the systems
// that Signalbox runs on. A path that names nothing below the root is an
// error: ErrEmptyPath, ErrAbsolutePath or ErrEscapesRoot.
func CleanRel(relPath string) (string, error) {
	if strings.HasPrefix(relPath, "/") {
		return "", ErrAbsolutePath
	}
	cleaned := path.Clean(relPath)
	switch {
	case cleaned == ".": // the root itself, and what Clean makes of ""
		return "", ErrEmptyPath
	case cleaned == ".." || strings.HasPrefix(cleaned, "../"):
		return "", ErrEscapesRoot
	}
	return cleaned, nil
}
