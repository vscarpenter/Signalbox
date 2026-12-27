// Package repocheck checks files of this repository that no compiler reads. Its tests run the
// checks on the repository itself, so `make test` fails when a file breaks a rule.
package repocheck

import (
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
)

const (
	workflowDir = ".github/workflows"
	sheetFile   = "tasks/deps-baseline/spec.md"
)

var (
	// sheetRow matches the row of a GitHub Action in the dependency sheet: name, tag and SHA.
	sheetRow = regexp.MustCompile("(?m)^\\| (\\S+/\\S+) \\| (\\S+) \\| `([0-9a-f]{40})` \\|.*\\| `action-sha` \\|$")
	goLine   = regexp.MustCompile(`(?m)^go (\d+\.\d+)`)

	usesKey        = regexp.MustCompile(`\buses["']?\s*:`)
	permissionsKey = regexp.MustCompile(`\bpermissions["']?\s*:`)
	fullSHA        = regexp.MustCompile(`^[^\s@]+@[0-9a-f]{40}(\s|$)`)
	secretName     = regexp.MustCompile(`(?i)\bsecrets\b`)

	// These two match what can hide a key from usesKey and permissionsKey: a character that ends a
	// line in YAML only, a line that does not start with a plain word, and a flow collection.
	oddCharacter = regexp.MustCompile(`[^ -~]`)
	otherForm    = regexp.MustCompile(`^(- +)*[^\w$./ -]|[^\w${][{[]`)
)

// nodeChecks are the parts of the fresh-clone script that prove that the job runs without Node. The
// first decides whether node and npm need a stub. The second ends the job when either still runs.
var nodeChecks = []string{
	"    if command -v node || command -v npm; then",
	"    if node --version || npm --version; then\n" +
		"      echo 'fresh-clone: node or npm still runs' >&2\n" +
		"      exit 1\n" +
		"    fi",
}

// CheckWorkflows returns one line for each rule of tasks/foundation-ci/spec.md, section 6, that a
// workflow of repo breaks. tasks/M0-19/spec.md lists the rules it knows.
//
// No YAML parser is an approved dependency, so it reads lines, and refuses the YAML forms that would
// hide a key from it. It does not tell a line of YAML from text inside a value, so text can pass for
// a key or a step. It catches slips, and a review still has to read every change to a workflow.
func CheckWorkflows(repo fs.FS) ([]string, error) {
	pins, err := readPins(repo)
	if err != nil {
		return nil, err
	}
	goVersion, err := readGoVersion(repo)
	if err != nil {
		return nil, err
	}
	files, err := fs.Glob(repo, workflowDir+"/*.y*ml")
	if err != nil {
		return nil, err
	}
	s := scan{pins: pins, goVersion: goVersion}
	for _, file := range files {
		text, err := fs.ReadFile(repo, file)
		if err != nil {
			return nil, err
		}
		s.checkFile(file, string(text))
	}
	if !s.sawFreshClone {
		s.problems = append(s.problems, workflowDir+": no job fresh-clone")
	}
	if !s.sawUses {
		s.problems = append(s.problems, workflowDir+": no uses: line in any workflow")
	}
	return s.problems, nil
}

// readPins returns the one accepted value of a uses: line for each action in the dependency sheet.
func readPins(repo fs.FS) (map[string]string, error) {
	sheet, err := fs.ReadFile(repo, sheetFile)
	if err != nil {
		return nil, err
	}
	pins := map[string]string{}
	for _, row := range sheetRow.FindAllStringSubmatch(string(sheet), -1) {
		name, tag, sha := row[1], row[2], row[3]
		pins[name] = name + "@" + sha + " # " + tag
	}
	return pins, nil
}

// readGoVersion returns the major and minor version of the go line in go.mod.
func readGoVersion(repo fs.FS) (string, error) {
	mod, err := fs.ReadFile(repo, "go.mod")
	if err != nil {
		return "", err
	}
	match := goLine.FindStringSubmatch(string(mod))
	if match == nil {
		return "", errors.New("go.mod: no go line")
	}
	return match[1], nil
}

// scan holds what the workflows must match, and what the files read so far have shown.
type scan struct {
	pins      map[string]string
	goVersion string

	problems      []string
	sawUses       bool
	sawFreshClone bool
}

func (s *scan) report(file string, line int, format string, args ...any) {
	s.problems = append(s.problems, fmt.Sprintf("%s:%d: %s", file, line, fmt.Sprintf(format, args...)))
}

func (s *scan) checkFile(file, text string) {
	// Comments count here: GitHub fills in an expression in a comment of a script as well.
	for i, raw := range strings.Split(text, "\n") {
		if oddCharacter.MatchString(raw) {
			s.report(file, i+1, "holds a character outside printable ASCII")
		}
		if secretName.MatchString(raw) {
			s.report(file, i+1, "names a secret")
		}
	}
	lines := parseLines(text)
	for _, l := range lines {
		if otherForm.MatchString(l.text) {
			s.report(file, l.number, "not in the YAML form that the scan reads: %s", l.text)
		}
		s.checkUses(file, l)
	}
	s.checkPermissions(file, lines)
	jobs := parseJobs(lines)
	if len(jobs) == 0 {
		s.report(file, 1, "no job found")
	}
	for _, j := range jobs {
		s.checkGoSetup(file, j)
		if j.name == "fresh-clone" {
			s.sawFreshClone = true
			s.checkNodeAbsence(file, j)
		}
	}
}

func (s *scan) checkUses(file string, l line) {
	if !usesKey.MatchString(l.text) {
		return
	}
	s.sawUses = true
	action := strings.TrimPrefix(strings.TrimPrefix(l.text, "- "), "uses: ")
	name, _, _ := strings.Cut(action, "@")
	pin, listed := s.pins[name]
	switch {
	case !fullSHA.MatchString(action):
		s.report(file, l.number, "not pinned to a 40-hex commit SHA: %s", action)
	case !listed:
		s.report(file, l.number, "no row in the dependency sheet: %s", action)
	case action != pin:
		s.report(file, l.number, "differs from the dependency sheet, which has %s", pin)
	}
}

func (s *scan) checkPermissions(file string, lines []line) {
	found := false
	for i, l := range lines {
		if !permissionsKey.MatchString(l.text) {
			continue
		}
		entries := block(lines, i)
		readOnly := l.indent == 0 && len(entries) == 1 && entries[0].text == "contents: read"
		if found || !readOnly {
			s.report(file, l.number, "permissions must be one top-level block with the single entry contents: read")
		}
		found = true
	}
	if !found {
		s.report(file, 1, "no top-level permissions block")
	}
}

// checkGoSetup looks at the whole step of actions/setup-go, because the step of another setup
// action in the same job can have check-latest too.
func (s *scan) checkGoSetup(file string, j job) {
	inputs := "\n  with:\n    go-version: '" + s.goVersion + "'\n    check-latest: true\n"
	setsUpGo := false
	for _, step := range j.steps() {
		if !strings.Contains(step, "\n  uses: actions/setup-go@") {
			continue
		}
		setsUpGo = true
		if !strings.Contains(step, inputs) {
			s.report(file, j.line, "job %s: actions/setup-go needs go-version: '%s' and check-latest: true as the first lines under with:",
				j.name, s.goVersion)
		}
	}
	if !setsUpGo {
		s.report(file, j.line, "job %s does not set up Go", j.name)
	}
}

func (s *scan) checkNodeAbsence(file string, j job) {
	for _, check := range nodeChecks {
		if !slices.ContainsFunc(j.steps(), func(step string) bool { return strings.Contains(step, "\n"+check+"\n") }) {
			s.report(file, j.line, "job %s without %q", j.name, check)
		}
	}
}

// line is a line of a workflow that is neither blank nor a comment.
type line struct {
	number int
	indent int
	text   string // without the space around it
}

func parseLines(text string) []line {
	var lines []line
	for i, raw := range strings.Split(text, "\n") {
		content := strings.TrimSpace(raw)
		if content == "" || strings.HasPrefix(content, "#") {
			continue
		}
		indent := len(raw) - len(strings.TrimLeft(raw, " "))
		lines = append(lines, line{number: i + 1, indent: indent, text: content})
	}
	return lines
}

// block returns the lines that belong to line i: those after it with a deeper indent.
func block(lines []line, i int) []line {
	end := i + 1
	for end < len(lines) && lines[end].indent > lines[i].indent {
		end++
	}
	return lines[i+1 : end]
}

type job struct {
	name string
	line int
	body []line
}

func parseJobs(lines []line) []job {
	start := slices.IndexFunc(lines, func(l line) bool { return l.indent == 0 && l.text == "jobs:" })
	if start < 0 {
		return nil
	}
	var jobs []job
	body := block(lines, start)
	for i, l := range body {
		if l.indent == body[0].indent {
			jobs = append(jobs, job{name: strings.TrimSuffix(l.text, ":"), line: l.number, body: block(body, i)})
		}
	}
	return jobs
}

// steps returns the text of each list item in the job. A line keeps its depth below the dash of the
// item, and has a line break on both sides.
func (j job) steps() []string {
	var steps []string
	for i, l := range j.body {
		first, isItem := strings.CutPrefix(l.text, "- ")
		if !isItem {
			continue
		}
		step := "\n  " + first + "\n"
		for _, rest := range block(j.body, i) {
			step += strings.Repeat(" ", rest.indent-l.indent) + rest.text + "\n"
		}
		steps = append(steps, step)
	}
	return steps
}
