package repocheck

import (
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

const (
	fixtureFile = ".github/workflows/ci.yml"

	checkoutPin = "actions/checkout@aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa # v7.0.1"
	setupGoPin  = "actions/setup-go@bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb # v7.1.0"

	unpinned       = ": not pinned to a 40-hex commit SHA: "
	noRow          = ": no row in the dependency sheet: "
	badPermissions = ": permissions must be one top-level block with the single entry contents: read"
	namesSecret    = ": names a secret"
	refusedForm    = ": not in the YAML form that the scan reads: "
	refusedChar    = ": holds a character outside printable ASCII"

	noGoInputs = "11: job go: actions/setup-go needs go-version: '1.27' and check-latest: true as the first lines under with:"
	noNodeTest = "26: job fresh-clone without \"    if command -v node || command -v npm; then\""
	noNodeExit = "26: job fresh-clone without \"    if node --version || npm --version; then\\n" +
		"      echo 'fresh-clone: node or npm still runs' >&2\\n      exit 1\\n    fi\""
)

// brokenRule holds the changes to the fixture workflow that break one rule.
type brokenRule struct {
	name    string
	changes []change
}

// change replaces the first occurrence of old in the fixture workflow.
type change struct {
	name     string
	old, new string
	want     []string // the problems, without the file name
}

var brokenRules = []brokenRule{
	{
		name: "should_fail_when_a_workflow_action_is_not_pinned_to_a_40_hex_sha",
		changes: []change{
			{"tag", checkoutPin, "actions/checkout@v7.0.1", []string{"14" + unpinned + "actions/checkout@v7.0.1"}},
			{"branch", checkoutPin, "actions/checkout@main", []string{"14" + unpinned + "actions/checkout@main"}},
			{"short SHA", checkoutPin, "actions/checkout@aaaaaaa # v7.0.1", []string{"14" + unpinned + "actions/checkout@aaaaaaa # v7.0.1"}},
			{"41 digits", checkoutPin, strings.Replace(checkoutPin, "@", "@a", 1), []string{"14" + unpinned + strings.Replace(checkoutPin, "@", "@a", 1)}},
			{"SHA in the comment only", checkoutPin, "actions/checkout@v7.0.1 # @aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
				[]string{"14" + unpinned + "actions/checkout@v7.0.1 # @aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}},
			{"no version", checkoutPin, "actions/checkout", []string{"14" + unpinned + "actions/checkout"}},
			{"local action", checkoutPin, "./.github/actions/checkout", []string{"14" + unpinned + "./.github/actions/checkout"}},
			{"value on the next line", "uses: " + checkoutPin, "uses:\n          actions/checkout@v7.0.1", []string{"14" + unpinned + "uses:"}},
			{"flow mapping", "- uses: " + checkoutPin, "- {uses: actions/checkout@v7.0.1}", []string{
				"14" + refusedForm + "- {uses: actions/checkout@v7.0.1}", "14" + unpinned + "{uses: actions/checkout@v7.0.1}",
			}},
			{"quoted key", "- uses: " + checkoutPin, `- "uses" : actions/checkout@v7.0.1`, []string{
				"14" + refusedForm + `- "uses" : actions/checkout@v7.0.1`, "14" + unpinned + `"uses" : actions/checkout@v7.0.1`,
			}},
		},
	},
	{
		name: "should_fail_when_a_pinned_sha_differs_from_the_dependency_sheet",
		changes: []change{
			{"another SHA", checkoutPin, "actions/checkout@dddddddddddddddddddddddddddddddddddddddd # v7.0.1",
				[]string{"14: differs from the dependency sheet, which has " + checkoutPin}},
			{"SHA of another action", checkoutPin, "actions/checkout@bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb # v7.0.1",
				[]string{"14: differs from the dependency sheet, which has " + checkoutPin}},
			{"another tag", checkoutPin, strings.Replace(checkoutPin, "v7.0.1", "v7.0.0", 1),
				[]string{"14: differs from the dependency sheet, which has " + checkoutPin}},
			{"no tag", checkoutPin, strings.TrimSuffix(checkoutPin, " # v7.0.1"),
				[]string{"14: differs from the dependency sheet, which has " + checkoutPin}},
			{"action without a row", checkoutPin, "actions/cache@aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa # v7.0.1",
				[]string{"14" + noRow + "actions/cache@aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa # v7.0.1"}},
			{"directory of a listed action", checkoutPin, "actions/checkout/sub@aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa # v7.0.1",
				[]string{"14" + noRow + "actions/checkout/sub@aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa # v7.0.1"}},
			{"action whose row is not a pin", checkoutPin, "actions/labeler@eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee # v7.3.0",
				[]string{"14" + noRow + "actions/labeler@eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee # v7.3.0"}},
		},
	},
	{
		name: "should_fail_when_a_workflow_omits_read_only_permissions_or_names_a_secret",
		changes: []change{
			{"no block", "permissions:\n  contents: read\n", "\n\n", []string{"1: no top-level permissions block"}},
			{"write", "contents: read", "contents: write", []string{"7" + badPermissions}},
			{"write-all", "permissions:\n  contents: read", "permissions: write-all\n", []string{"7" + badPermissions}},
			{"read-all", "permissions:\n  contents: read", "permissions: read-all\n", []string{"7" + badPermissions}},
			{"empty block", "  contents: read", "", []string{"7" + badPermissions}},
			{"second entry", "  contents: read", "  contents: read\n  id-token: write", []string{"7" + badPermissions}},
			{"second identical block", "jobs:", "permissions:\n  contents: read\njobs:", []string{"10" + badPermissions}},
			{"raised in a job", "    steps:", "    permissions:\n      contents: write\n    steps:", []string{"13" + badPermissions}},
			{"raised in a job in flow form", "    steps:", "    \"permissions\": {contents: write}\n    steps:",
				[]string{"13" + refusedForm + `"permissions": {contents: write}`, "13" + badPermissions}},
			{"only in a job", "permissions:\n  contents: read\n\njobs:\n  go:\n", "jobs:\n  go:\n    permissions:\n      contents: read\n",
				[]string{"9" + badPermissions}},
			{"secret", "make test", "make test TOKEN=${{ secrets.TOKEN }}", []string{"24" + namesSecret}},
			{"secret by index", "make test", "make test TOKEN=${{ Secrets['TOKEN'] }}", []string{"24" + namesSecret}},
			{"all secrets", "make test", "echo '${{ toJSON(secrets) }}'", []string{"24" + namesSecret}},
			{"secret in a comment", "          go test ./...", "          # ${{ secrets.TOKEN }}", []string{"42" + namesSecret}},
		},
	},
	{
		name: "should_fail_when_workflow_go_version_differs_from_go_mod",
		changes: []change{
			{"older version", "'1.27'", "'1.26'", []string{noGoInputs}},
			{"patch version", "'1.27'", "'1.27.0'", []string{noGoInputs}},
			{"no quotes", "'1.27'", "1.27", []string{noGoInputs}},
			{"no version", "          go-version: '1.27'\n", "", []string{noGoInputs}},
			{"no check-latest", "          check-latest: true\n", "", []string{noGoInputs}},
			{"check-latest is false", "check-latest: true", "check-latest: false", []string{noGoInputs}},
			{"inputs under env", "with:", "env:", []string{noGoInputs}},
			{"inputs under env below a with", "with:", "with:\n          cache: false\n        env:", []string{noGoInputs}},
			{"inputs beside with", "          go-version: '1.27'\n          check-latest: true\n",
				"        go-version: '1.27'\n        check-latest: true\n", []string{noGoInputs}},
			{"second setup without inputs", "- run: make test", "- uses: " + setupGoPin, []string{noGoInputs}},
			{"job without Go", "uses: " + setupGoPin, "run: go version", []string{"11: job go does not set up Go"}},
			{"no job that the scan can read", "jobs:", "jobs: # all", []string{"1: no job found", "-: no job fresh-clone"}},
		},
	},
	{
		name: "should_fail_when_fresh_clone_job_has_no_node_absence_check",
		changes: []change{
			{"no step", "          if command -v node || command -v npm; then\n            PATH=\"$stubs:$PATH\"\n          fi\n" +
				"          if node --version || npm --version; then\n            echo 'fresh-clone: node or npm still runs' >&2\n" +
				"            exit 1\n          fi\n", "", []string{noNodeTest, noNodeExit}},
			{"npm is not looked for", " || command -v npm", "", []string{noNodeTest}},
			{"not looked for on every run", "          if command -v node || command -v npm; then\n",
				"          if false; then\n            if command -v node || command -v npm; then\n", []string{noNodeTest}},
			{"npm is not run", " || npm --version", "", []string{noNodeExit}},
			{"exit 1 removed", "            exit 1\n", "", []string{noNodeExit}},
			{"exit 1 after the block", "            exit 1\n          fi\n", "          fi\n          exit 1\n", []string{noNodeExit}},
			{"only in a comment behind a command", "          if node --version || npm --version; then\n",
				"          true # if node --version || npm --version; then\n", []string{noNodeExit}},
			{"commented out", "if node --version || npm --version; then", "# if node --version || npm --version; then",
				[]string{noNodeExit}},
			{"no such job", "  fresh-clone:", "  clone:", []string{"-: no job fresh-clone"}},
		},
	},
	{
		name: "should_fail_when_a_workflow_line_has_a_yaml_form_that_can_hide_a_key",
		changes: []change{
			{"carriage return in a comment", "- run: make test", "# x\r      - uses: a/b@main", []string{"24" + refusedChar}},
			{"next line in a comment", "- run: make test", "# x\u0085      - uses: a/b@main", []string{"24" + refusedChar}},
			{"line separator in a comment", "- run: make test", "# x\u2028      - uses: a/b@main", []string{"24" + refusedChar}},
			{"paragraph separator in a comment", "- run: make test", "# x\u2029      - uses: a/b@main", []string{"24" + refusedChar}},
			{"permissions after a carriage return", "    steps:", "    # x\r    permissions: write-all\n    steps:", []string{"13" + refusedChar}},
			{"tab", "make test", "make\ttest", []string{"24" + refusedChar}},
			{"explicit key", "- run: make test", "- ? uses\n        : a/b@main",
				[]string{"24" + refusedForm + "- ? uses", "25" + refusedForm + ": a/b@main"}},
			{"explicit key in a flow mapping", "- run: make test", "- {? uses\n        : a/b@main}",
				[]string{"24" + refusedForm + "- {? uses", "25" + refusedForm + ": a/b@main}"}},
			{"alias as a key", "- run: make test", "- *k : a/b@main", []string{"24" + refusedForm + "- *k : a/b@main"}},
			{"alias as a key in a nested list", "- run: make test", "- - *k : a/b@main", []string{"24" + refusedForm + "- - *k : a/b@main"}},
			{"alias as a key in a flow list", "- run: make test", "- run: [*k : a/b@main]", []string{"24" + refusedForm + "- run: [*k : a/b@main]"}},
			{"escape in a key", "- run: make test", `- "\x75ses": a/b@main`, []string{"24" + refusedForm + `- "\x75ses": a/b@main`}},
			{"escape in a key of a flow mapping", "- run: make test", `- env: {A: b, "\x75ses": a/b@main}`,
				[]string{"24" + refusedForm + `- env: {A: b, "\x75ses": a/b@main}`}},
			{"anchor before a mapping", "- run: make test", "- &k\n        run: make test", []string{"24" + refusedForm + "- &k"}},
		},
	},
}

func TestCheckWorkflows(t *testing.T) {
	workflow := readFixture(t, "ci.yml")
	for _, rule := range brokenRules {
		t.Run(rule.name, func(t *testing.T) {
			for _, c := range rule.changes {
				t.Run(c.name, func(t *testing.T) {
					if !strings.Contains(workflow, c.old) {
						t.Fatalf("the fixture does not hold %q", c.old)
					}
					got := check(t, repoWith(t, strings.Replace(workflow, c.old, c.new, 1)))
					if want := located(c.want); !slices.Equal(got, want) {
						t.Errorf("problems:\n got %q\nwant %q", got, want)
					}
				})
			}
		})
	}
	t.Run("should_report_no_problem_when_a_workflow_keeps_every_rule", func(t *testing.T) {
		if got := check(t, repoWith(t, workflow)); len(got) != 0 {
			t.Errorf("problems = %q, want none", got)
		}
	})
	t.Run("should_report_no_problem_when_only_one_of_two_workflows_has_the_fresh_clone_job", func(t *testing.T) {
		repo := repoWith(t, workflow)
		repo[".github/workflows/macos.yml"] = &fstest.MapFile{Data: []byte(withoutFreshClone(t, workflow))}
		if got := check(t, repo); len(got) != 0 {
			t.Errorf("problems = %q, want none", got)
		}
	})
	t.Run("should_check_a_workflow_when_its_name_ends_in_yaml", func(t *testing.T) {
		repo := repoWith(t, workflow)
		second := strings.Replace(withoutFreshClone(t, workflow), checkoutPin, "actions/checkout@main", 1)
		repo[".github/workflows/other.yaml"] = &fstest.MapFile{Data: []byte(second)}
		want := []string{".github/workflows/other.yaml:14" + unpinned + "actions/checkout@main"}
		if got := check(t, repo); !slices.Equal(got, want) {
			t.Errorf("problems = %q, want %q", got, want)
		}
	})
	t.Run("should_fail_when_no_workflow_uses_an_action", func(t *testing.T) {
		repo := repoWith(t, workflow)
		delete(repo, fixtureFile)
		want := []string{workflowDir + ": no job fresh-clone", workflowDir + ": no uses: line in any workflow"}
		if got := check(t, repo); !slices.Equal(got, want) {
			t.Errorf("problems = %q, want %q", got, want)
		}
	})
}

func TestCheckWorkflowsInputs(t *testing.T) {
	workflow := readFixture(t, "ci.yml")
	t.Run("should_report_every_action_when_the_sheet_has_no_action_row", func(t *testing.T) {
		repo := repoWith(t, workflow)
		repo[sheetFile] = &fstest.MapFile{Data: []byte("# Dependency baseline\n")}
		if got := check(t, repo); len(got) != strings.Count(workflow, "uses: ") {
			t.Errorf("problems = %q, want one for each uses: line", got)
		}
	})
	t.Run("should_return_an_error_when_the_sheet_or_go_mod_is_missing", func(t *testing.T) {
		for _, name := range []string{sheetFile, "go.mod"} {
			repo := repoWith(t, workflow)
			delete(repo, name)
			if _, err := CheckWorkflows(repo); err == nil || !strings.Contains(err.Error(), name) {
				t.Errorf("error = %v, want one that names %s", err, name)
			}
		}
	})
	t.Run("should_return_an_error_when_go_mod_has_no_go_line", func(t *testing.T) {
		repo := repoWith(t, workflow)
		repo["go.mod"] = &fstest.MapFile{Data: []byte("module example.com/m\n")}
		if _, err := CheckWorkflows(repo); err == nil {
			t.Error("no error, want one")
		}
	})
	t.Run("should_return_an_error_when_a_workflow_cannot_be_read", func(t *testing.T) {
		repo := repoWith(t, workflow)
		repo[fixtureFile] = &fstest.MapFile{Mode: fs.ModeDir}
		if _, err := CheckWorkflows(repo); err == nil {
			t.Error("no error, want one")
		}
	})
}

func TestRepositoryWorkflows(t *testing.T) {
	t.Run("should_report_no_problem_when_the_repository_workflows_are_scanned", func(t *testing.T) {
		// The scan itself reports a problem when it finds no uses: line, so
		// this cannot pass on an empty directory.
		for _, problem := range check(t, os.DirFS("../../..")) {
			t.Error(problem)
		}
	})
}

// check runs the scan and stops the test on an error.
func check(t *testing.T, repo fs.FS) []string {
	t.Helper()
	problems, err := CheckWorkflows(repo)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	return problems
}

// repoWith returns a repository with the fixture sheet, a go.mod and one workflow.
func repoWith(t *testing.T, workflow string) fstest.MapFS {
	t.Helper()
	return fstest.MapFS{
		fixtureFile: {Data: []byte(workflow)},
		sheetFile:   {Data: []byte(readFixture(t, "sheet.md"))},
		"go.mod":    {Data: []byte("module example.com/m\n\ngo 1.27.0\n")},
	}
}

func readFixture(t *testing.T, name string) string {
	t.Helper()
	text, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatalf("read the fixture: %v", err)
	}
	return string(text)
}

// withoutFreshClone cuts the last job off the fixture workflow.
func withoutFreshClone(t *testing.T, workflow string) string {
	t.Helper()
	before, _, found := strings.Cut(workflow, "  fresh-clone:")
	if !found {
		t.Fatal("the fixture has no job fresh-clone")
	}
	return before
}

// located puts the place in front of each expected problem: the fixture file,
// or the workflow directory for a problem that starts with "-".
func located(problems []string) []string {
	var full []string
	for _, problem := range problems {
		if rest, ok := strings.CutPrefix(problem, "-"); ok {
			full = append(full, workflowDir+rest)
			continue
		}
		full = append(full, fixtureFile+":"+problem)
	}
	return full
}
