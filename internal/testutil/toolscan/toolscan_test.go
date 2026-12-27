package toolscan

import (
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

var gh = Tool{Constant: "GitHubCLI", Program: "gh", Runner: "internal/collectors/ghrun"}

const (
	usesConstant = "package a\n\nimport \"" + procImport + "\"\n\nvar tool = proc.GitHubCLI\n"
	usesLiteral  = "package a\n\nimport \"" + procImport + "\"\n\nvar spec = proc.Spec{Tool: \"gh\"}\n"
)

// converts is a file that imports internal/proc under a name and has expression
// in its line 6.
func converts(as, expression string) string {
	return "package a\n\nimport " + as + " \"" + procImport + "\"\n\nfunc start(name string) any {\n\treturn " + expression + "\n}\n"
}

// declares is a file that imports internal/proc under a name and has declaration
// in its line 5.
func declares(as, declaration string) string {
	return "package a\n\nimport " + as + " \"" + procImport + "\"\n\n" + declaration + "\n"
}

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
	{"should_report_the_conversion_when_the_name_is_a_variable", "a.go", converts("proc", "proc.Tool(name)"), []string{"a.go:6"}},
	{"should_report_the_conversion_when_the_name_is_put_together", "a.go", converts("proc", `proc.Tool("g" + "h")`), []string{"a.go:6"}},
	{"should_report_the_conversion_when_it_has_more_parentheses", "a.go", converts("proc", "(proc.Tool)((name))"), []string{"a.go:6"}},
	{"should_report_the_conversion_when_the_import_has_another_name", "a.go", converts("run", "run.Tool(name)"), []string{"a.go:6"}},
	{"should_report_the_conversion_when_the_import_is_a_dot_import", "a.go", converts(".", "Tool(name)"), []string{"a.go:6"}},
	{"should_report_the_line_when_a_comment_gives_the_file_another_name", "a.go",
		strings.Replace(usesConstant, "var tool", "//line other.go:99\nvar tool", 1), []string{"a.go:6"}},
	{"should_report_the_type_when_a_function_takes_it", "a.go", declares("proc", "func Start(tool proc.Tool) {}"), []string{"a.go:5"}},
	{"should_report_the_type_when_a_function_returns_it", "a.go",
		declares("proc", "func Default() proc.Tool { return proc.Git }"), []string{"a.go:5"}},
	{"should_report_the_type_when_a_field_has_it", "a.go", declares("proc", "type Job struct{ Tool proc.Tool }"), []string{"a.go:5"}},
	{"should_report_the_type_when_a_field_has_only_the_type", "a.go", declares("proc", "type Job struct{ proc.Tool }"), []string{"a.go:5"}},
	{"should_report_the_type_when_a_variable_has_it", "a.go", declares("proc", "var Chosen proc.Tool"), []string{"a.go:5"}},
	{"should_report_the_type_when_it_gets_another_name", "a.go", declares("proc", "type Program = proc.Tool"), []string{"a.go:5"}},
	{"should_report_the_type_when_a_new_type_comes_from_it", "a.go", declares("proc", "type Program proc.Tool"), []string{"a.go:5"}},
	{"should_report_the_type_when_a_list_has_it", "a.go", declares("proc", "var Known = []proc.Tool{proc.Git}"), []string{"a.go:5"}},
	{"should_report_the_type_when_it_is_an_argument", "a.go", declares("proc", "var Chosen = new(proc.Tool)"), []string{"a.go:5"}},
	{"should_report_the_type_when_the_import_has_another_name", "a.go", declares("run", "func Start(tool run.Tool) {}"), []string{"a.go:5"}},
	{"should_report_the_type_when_the_import_is_a_dot_import", "a.go", declares(".", "func Start(tool Tool) {}"), []string{"a.go:5"}},
	{"should_report_the_line_once_when_it_has_several_reasons", "a.go",
		declares("proc", `var Chosen, other proc.Tool = "gh", proc.GitHubCLI`), []string{"a.go:5"}},
	{"should_report_the_spec_when_it_gets_another_name", "a.go", declares("proc", "type Spec = proc.Spec"), []string{"a.go:5"}},
	{"should_report_the_spec_when_a_new_type_comes_from_it", "a.go", declares("proc", "type Spec (proc.Spec)"), []string{"a.go:5"}},
	{"should_report_the_spec_when_a_type_is_a_list_of_it", "a.go", declares("proc", "type Specs []proc.Spec"), []string{"a.go:5"}},
	{"should_report_the_spec_when_a_type_is_a_map_of_pointers_to_it", "a.go",
		declares("proc", "type Specs = map[string]*proc.Spec"), []string{"a.go:5"}},
	{"should_report_the_spec_when_the_import_has_another_name", "a.go", declares("run", "type Spec = run.Spec"), []string{"a.go:5"}},
	{"should_report_the_spec_when_the_import_is_a_dot_import", "a.go", declares(".", "type Job = Spec"), []string{"a.go:5"}},
	{"should_report_the_line_when_the_directory_has_the_name_of_a_test", "internal/a_test.go/a.go", usesConstant,
		[]string{"internal/a_test.go/a.go:5"}},
	{"should_report_nothing_when_a_spec_is_only_passed_on", "a.go",
		declares("proc", "type runner struct {\n\tspec proc.Spec\n\trun  func(proc.Spec) error\n}\n\n"+
			"func (r runner) start(proc.Spec) error { return r.run(r.spec) }"), nil},
	{"should_report_nothing_when_the_name_of_a_field_is_tool", "a.go",
		declares(".", "type job struct{ Tool string }\n\nvar spec = Spec{Tool: Git}\n\nvar tool = spec.Tool"), nil},
	{"should_report_the_line_when_the_constant_is_a_key", "a.go",
		declares("proc", "var names = map[any]string{proc.GitHubCLI: \"x\"}"), []string{"a.go:5"}},
	{"should_report_the_line_when_the_constant_is_a_key_beside_a_dot_import", "a.go",
		declares(".", "var names = map[any]string{GitHubCLI: \"x\"}"), []string{"a.go:5"}},
	{"should_report_nothing_when_a_member_has_the_name_of_the_constant", "a.go",
		declares("proc", "type health struct{ GitHubCLI string }\n\nvar all = health{GitHubCLI: \"ok\"}\n\n"+
			"var one = all.GitHubCLI\n\nfunc (h health) read() string { return h.GitHubCLI }"), nil},
	{"should_report_nothing_when_a_member_has_the_name_beside_a_dot_import", "a.go",
		declares(".", "type health struct{ GitHubCLI string }\n\nfunc (h health) read() string { return h.GitHubCLI }"), nil},
	{"should_report_nothing_when_the_constant_is_of_another_package", "a.go",
		declares("proc", "var source = domain.GitHubCLI"), nil},
	{"should_report_nothing_when_the_type_tool_is_of_another_package", "a.go", declares("proc", "func Start(tool other.Tool) {}"), nil},
	{"should_report_nothing_when_the_runner_takes_a_tool", "internal/collectors/ghrun/a.go",
		declares("proc", "type spec = proc.Spec\n\nfunc start(tool proc.Tool, s spec) {}"), nil},
	{"should_report_nothing_when_the_runner_of_another_tool_names_its_own", "internal/collectors/gitrun/a.go",
		declares("proc", "type runner struct{ run func(proc.Spec) error }\n\n"+
			"func (r runner) start() error { return r.run(proc.Spec{Tool: proc.Git}) }"), nil},
	{"should_report_nothing_when_a_function_of_another_package_is_called_tool", "a.go", converts("proc", "other.Tool(name)"), nil},
	{"should_report_nothing_when_another_name_is_converted", "a.go", converts("proc", `proc.Tool(("git"))`), nil},
	{"should_report_nothing_when_the_type_of_a_literal_is_in_parentheses", "a.go", converts("proc", `(proc.Tool)("git")`), nil},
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

const (
	imports = "import \"" + procImport + "\"\n"
	wraps   = "package a\n\n" + imports + "\nvar tool = proc.Git\n"
	plain   = "package a\n\nfunc use() { tool = \"gh\" }\n"
)

// treeTests are call sites that no file shows alone.
var treeTests = []struct {
	name  string
	files map[string]string
	want  []string
}{
	{"should_report_the_line_when_another_file_of_the_package_has_the_import",
		map[string]string{"internal/a/wrap.go": wraps, "internal/a/use.go": plain}, []string{"internal/a/use.go:3"}},
	{"should_report_the_conversion_when_the_name_comes_from_another_package",
		map[string]string{
			"internal/a/a.go": "package a\n\n" + imports + "\nfunc Start(name string) proc.Tool { return proc.Tool(name) }\n",
			"internal/b/b.go": "package b\n\nimport \"example.com/a\"\n\nvar tool = a.Start(\"gh\")\n",
		}, []string{"internal/a/a.go:5"}},
	{"should_report_the_parameter_when_another_package_gives_the_name",
		map[string]string{
			"internal/a/a.go": "package a\n\n" + imports + "\nfunc Start(tool proc.Tool, args ...string) {}\n",
			"internal/b/b.go": "package b\n\nimport \"example.com/a\"\n\nfunc use() { a.Start(\"gh\", \"pr\", \"merge\", \"1\") }\n",
		}, []string{"internal/a/a.go:5"}},
	{"should_report_the_field_when_another_package_gives_the_name",
		map[string]string{
			"internal/a/a.go": "package a\n\n" + imports + "\ntype Job struct{ Tool proc.Tool }\n",
			"internal/b/b.go": "package b\n\nimport \"example.com/a\"\n\nvar job = a.Job{Tool: \"gh\"}\n",
		}, []string{"internal/a/a.go:5"}},
	{"should_report_the_alias_when_another_package_gives_the_name",
		map[string]string{
			"internal/a/a.go": "package a\n\n" + imports + "\ntype Spec = proc.Spec\n",
			"internal/b/b.go": "package b\n\nimport \"example.com/a\"\n\nvar spec = a.Spec{Tool: \"gh\"}\n",
		}, []string{"internal/a/a.go:5"}},
	{"should_report_the_line_when_the_package_is_below_the_runner",
		map[string]string{"internal/collectors/ghrun/deep/a.go": usesConstant}, []string{"internal/collectors/ghrun/deep/a.go:5"}},
	{"should_report_nothing_when_only_a_test_of_the_package_has_the_import",
		map[string]string{"internal/a/a_test.go": wraps, "internal/a/use.go": plain}, nil},
	{"should_report_nothing_when_the_import_is_in_another_directory",
		map[string]string{"internal/a/wrap.go": wraps, "internal/a/b/use.go": plain, "internal/use.go": plain}, nil},
	{"should_report_nothing_when_the_other_file_is_a_test",
		map[string]string{"internal/a/wrap.go": wraps, "internal/a/use_test.go": plain}, nil},
	{"should_report_nothing_when_the_file_beside_the_import_is_no_go_file",
		map[string]string{"internal/a/wrap.go": wraps, "internal/a/use.txt": plain, "internal/a/c.go/use.txt": plain}, nil},
}

// missedTests are the forms that get past the scan, in the order in which the
// comment of CallSites names them. A row that fails here says that the comment
// and section 7 of tasks/M1-22/spec.md claim too little.
var missedTests = []struct {
	name  string
	files map[string]string
}{
	{"should_miss_the_name_when_it_is_put_together",
		map[string]string{"a.go": declares("proc", `var spec = proc.Spec{Tool: "g" + "h"}`)}},
	{"should_miss_the_name_when_it_is_put_together_of_a_conversion",
		map[string]string{"a.go": declares("proc", `var tool = proc.Tool("g") + "h"`)}},
	{"should_miss_the_name_when_a_package_without_the_import_has_the_constant",
		map[string]string{
			"internal/names/names.go": "package names\n\nconst CLI = \"gh\"\n",
			"internal/a/a.go": "package a\n\nimport (\n\t\"" + procImport + "\"\n\t\"example.com/names\"\n)\n\n" +
				"var spec = proc.Spec{Tool: names.CLI}\n",
		}},
	{"should_miss_the_name_when_the_wrapper_itself_has_a_helper",
		map[string]string{"internal/proc/gh.go": "package proc\n\nfunc GH(args ...string) { Run(Spec{Tool: GitHubCLI}) }\n"}},
	{"should_miss_the_name_when_a_package_without_the_import_sets_the_field_of_a_spec",
		map[string]string{
			"internal/a/a.go": "package a\n\n" + imports + "\nfunc Default() proc.Spec { return proc.Spec{Tool: proc.Git} }\n",
			"internal/b/b.go": "package b\n\nimport \"example.com/a\"\n\nfunc use() {\n\tspec := a.Default()\n\tspec.Tool = \"gh\"\n}\n",
		}},
	{"should_miss_the_name_when_a_package_without_the_import_calls_a_function_of_the_wrapper",
		map[string]string{
			"internal/a/a.go": "package a\n\n" + imports + "\nvar Find = proc.Find\n",
			"internal/b/b.go": "package b\n\nimport \"example.com/a\"\n\nvar path, err = a.Find(\"gh\")\n",
		}},
	{"should_miss_the_conversion_when_the_type_is_a_type_parameter",
		map[string]string{"a.go": declares("proc", "func as[T ~string](name string, _ T) T { return T(name) }\n\n"+
			"func tool(name string) any { return as(name, proc.Git) }")}},
	{"should_miss_the_spec_when_a_type_is_a_generic_one_of_it",
		map[string]string{"a.go": declares("proc", "type list[T any] []T\n\ntype Specs = list[proc.Spec]")}},
	{"should_miss_the_name_when_reflection_writes_it",
		map[string]string{"a.go": "package a\n\nimport (\n\t\"encoding/json\"\n\n\t\"" + procImport + "\"\n)\n\n" +
			"func read(data []byte, spec *proc.Spec) error { return json.Unmarshal(data, spec) }\n"}},
	{"should_miss_the_name_when_it_is_written_through_a_pointer",
		map[string]string{"a.go": declares("proc", "func set(spec *proc.Spec, name string) { *(*string)(&spec.Tool) = name }")}},
	{"should_miss_the_program_when_the_path_is_not_that_of_the_tool",
		map[string]string{"a.go": declares("proc", "func spec(gh string) proc.Spec { return proc.Spec{Tool: proc.Git, Path: gh} }")}},
	{"should_miss_the_package_when_it_is_in_testdata",
		map[string]string{"internal/a/testdata/b/b.go": usesConstant}},
	{"should_miss_the_package_when_its_directory_begins_with_a_dot",
		map[string]string{"internal/a/.b/b.go": usesConstant}},
}

func TestMissedCallSites(t *testing.T) {
	for _, tt := range missedTests {
		t.Run(tt.name, func(t *testing.T) {
			tree := fstest.MapFS{}
			for name, src := range tt.files {
				tree[name] = &fstest.MapFile{Data: []byte(src)}
			}
			got, err := CallSites(tree, gh)
			if err != nil {
				t.Fatalf("scan: %v", err)
			}
			if len(got) != 0 {
				t.Errorf("call sites = %q: this form is found now, so take it out of the two texts", got)
			}
		})
	}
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
	for _, tt := range treeTests {
		t.Run(tt.name, func(t *testing.T) {
			tree := fstest.MapFS{}
			for name, src := range tt.files {
				tree[name] = &fstest.MapFile{Data: []byte(src)}
			}
			got, err := CallSites(tree, gh)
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
