package toolscan

import (
	"io/fs"
	"slices"
	"testing"
	"testing/fstest"
)

var gh = Tool{Constant: "GitHubCLI", Program: "gh", Runner: "internal/collectors/ghrun"}

const (
	usesConstant = "package a\n\nimport \"" + procImport + "\"\n\nvar tool = proc.GitHubCLI\n"
	usesLiteral  = "package a\n\nimport \"" + procImport + "\"\n\nvar spec = proc.Spec{Tool: \"gh\"}\n"
)

var scanTests = []struct {
	name string
	path string
	src  string
	want []string
}{
	{"should_report_the_line_when_the_constant_is_used", "internal/a/a.go", usesConstant, []string{"internal/a/a.go:5"}},
	{"should_report_the_line_when_the_name_is_written_out", "cmd/a/main.go", usesLiteral, []string{"cmd/a/main.go:5"}},
	{"should_report_the_line_when_the_name_is_in_a_raw_string", "a.go",
		"package a\n\nimport \"" + procImport + "\"\n\nvar tool = proc.Tool(`gh`)\n", []string{"a.go:5"}},
	{"should_report_the_line_when_the_import_has_another_name", "a.go",
		"package a\n\nimport run \"" + procImport + "\"\n\nvar tool = run.GitHubCLI\n", []string{"a.go:5"}},
	{"should_report_the_line_when_the_import_is_a_dot_import", "a.go",
		"package a\n\nimport . \"" + procImport + "\"\n\nvar tool = GitHubCLI\n", []string{"a.go:5"}},
	{"should_report_the_line_when_a_build_tag_leaves_the_file_out", "a.go",
		"//go:build never\n\n" + usesConstant, []string{"a.go:7"}},
	{"should_report_the_line_when_the_file_is_in_a_test_helper", "internal/testutil/a/a.go", usesConstant,
		[]string{"internal/testutil/a/a.go:5"}},
	{"should_report_the_line_when_a_directory_begins_like_the_runner", "internal/collectors/ghrunner/a.go", usesConstant,
		[]string{"internal/collectors/ghrunner/a.go:5"}},
	{"should_report_nothing_when_the_runner_uses_it", "internal/collectors/ghrun/a.go", usesConstant, nil},
	{"should_report_nothing_when_a_test_uses_it", "internal/a/a_test.go", usesConstant, nil},
	{"should_report_nothing_when_the_file_is_test_data", "internal/a/testdata/a.go", usesConstant, nil},
	{"should_report_nothing_when_the_file_is_in_a_linked_worktree", ".claude/worktrees/x/a.go", usesConstant, nil},
	{"should_report_nothing_when_the_file_is_an_installed_web_package", "web/node_modules/x/a.go", usesConstant, nil},
	{"should_report_nothing_when_another_tool_is_used", "a.go",
		"package a\n\nimport \"" + procImport + "\"\n\nvar tool = proc.Git\n", nil},
	{"should_report_nothing_when_the_file_does_not_import_the_wrapper", "a.go",
		"package a\n\nvar GitHubCLI = \"gh\"\n", nil},
}

func TestCallSites(t *testing.T) {
	for _, tt := range scanTests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CallSites(fstest.MapFS{tt.path: {Data: []byte(tt.src)}}, gh)
			if err != nil {
				t.Fatalf("scan: %v", err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("call sites = %q, want %q", got, tt.want)
			}
		})
	}
	t.Run("should_fail_when_a_file_does_not_parse", func(t *testing.T) {
		if _, err := CallSites(fstest.MapFS{"a.go": {Data: []byte("not Go")}}, gh); err == nil {
			t.Error("no error, want one")
		}
	})
}

func TestRepository(t *testing.T) {
	t.Run("should_return_the_module_when_a_test_of_it_asks", func(t *testing.T) {
		tree := Repository(t)
		for _, name := range []string{"go.mod", "internal/proc/proc.go", "internal/testutil/toolscan/toolscan.go"} {
			if _, err := fs.Stat(tree, name); err != nil {
				t.Errorf("%s: %v", name, err)
			}
		}
	})
}
