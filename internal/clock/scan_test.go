package clock

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

// systemClockFile is the one file that may use the real clock.
const systemClockFile = "internal/clock/clock.go"

// clockFunctions are the functions of the time package that read the real
// clock or wait on it.
var clockFunctions = []string{
	"Now", "Since", "Until",
	"Sleep", "After", "AfterFunc", "Tick", "NewTimer", "NewTicker",
}

// realClockUses reports each use of a clock function in the Go files of tree,
// as "file:line: time.Name". A use counts without a call as well, because
// `now: time.Now` brings in the real clock just the same. Test files are left
// out: in a synctest bubble the time package runs on fake time.
func realClockUses(tree fs.FS) ([]string, error) {
	var uses []string
	err := fs.WalkDir(tree, ".", func(name string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case skipped(name) && entry.IsDir():
			return fs.SkipDir
		case skipped(name) || entry.IsDir() || path.Ext(name) != ".go":
			return nil
		}
		src, err := fs.ReadFile(tree, name)
		if err != nil {
			return err
		}
		found, err := clockUsesInFile(name, src)
		uses = append(uses, found...)
		return err
	})
	return uses, err
}

// skipped reports whether the scan leaves out the file or directory name.
func skipped(name string) bool {
	base := path.Base(name)
	return name == systemClockFile || name == "web/node_modules" || base == "testdata" ||
		strings.HasSuffix(base, "_test.go") || (strings.HasPrefix(base, ".") && name != ".")
}

func clockUsesInFile(name string, src []byte) ([]string, error) {
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, name, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var uses []string
	report := func(node ast.Node, what string) {
		uses = append(uses, fmt.Sprintf("%s:%d: %s", name, files.Position(node.Pos()).Line, what))
	}

	timeNames := map[string]bool{} // what this file calls the time package
	for _, spec := range file.Imports {
		localName := timeImportName(spec)
		timeNames[localName] = localName != ""
		if localName == "." {
			// Its functions are then called by their bare names, which the
			// search below does not look for.
			report(spec, "dot import of time")
		}
	}
	ast.Inspect(file, func(node ast.Node) bool {
		selector, ok := node.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		pkg, ok := selector.X.(*ast.Ident)
		if ok && timeNames[pkg.Name] && slices.Contains(clockFunctions, selector.Sel.Name) {
			report(selector, "time."+selector.Sel.Name)
		}
		return true
	})
	return uses, nil
}

// timeImportName returns the name that an import gives to the time package,
// or "" when it imports another package.
func timeImportName(spec *ast.ImportSpec) string {
	importPath, err := strconv.Unquote(spec.Path.Value)
	switch {
	case err != nil || importPath != "time":
		return ""
	case spec.Name != nil:
		return spec.Name.Name
	}
	return "time"
}

// scanTests plant one file each in a tree that is otherwise empty.
var scanTests = []struct {
	name string
	path string
	src  string
	want []string
}{
	{
		name: "should_report_file_and_line_when_a_non_test_file_calls_a_clock_function",
		path: "internal/a/a.go",
		src: `package a

import "time"

func f() {
	time.Now()
	time.Sleep(1)
	time.Since(t)
	time.Until(t)
	time.After(1)
	time.AfterFunc(1, f)
	time.Tick(1)
	time.NewTimer(1)
	time.NewTicker(1)
}
`,
		want: []string{
			"internal/a/a.go:6: time.Now",
			"internal/a/a.go:7: time.Sleep",
			"internal/a/a.go:8: time.Since",
			"internal/a/a.go:9: time.Until",
			"internal/a/a.go:10: time.After",
			"internal/a/a.go:11: time.AfterFunc",
			"internal/a/a.go:12: time.Tick",
			"internal/a/a.go:13: time.NewTimer",
			"internal/a/a.go:14: time.NewTicker",
		},
	},
	{
		name: "should_report_the_call_when_the_import_has_another_name",
		path: "cmd/a/a.go",
		src:  "package a\n\nimport clock `time`\n\nvar t = clock.Now()\n",
		want: []string{"cmd/a/a.go:5: time.Now"},
	},
	{
		name: "should_report_the_call_when_time_is_between_other_imports",
		path: "a.go",
		src:  "package a\n\nimport (\n\t\"fmt\"\n\t\"time\"\n\n\t\"x/y\"\n)\n\nvar t = time.Now()\n",
		want: []string{"a.go:10: time.Now"},
	},
	{
		name: "should_report_a_clock_function_when_it_is_passed_on_and_not_called",
		path: "a.go",
		src:  "package a\n\nimport \"time\"\n\nvar now = time.Now\n",
		want: []string{"a.go:5: time.Now"},
	},
	{
		name: "should_report_the_import_when_it_is_a_dot_import",
		path: "a.go",
		src:  "package a\n\nimport . \"time\"\n\nvar t = Now()\n",
		want: []string{"a.go:3: dot import of time"},
	},
	{
		name: "should_report_the_call_when_a_build_tag_leaves_the_file_out",
		path: "a.go",
		src:  "//go:build never\n\npackage a\n\nimport \"time\"\n\nvar t = time.Now()\n",
		want: []string{"a.go:7: time.Now"},
	},
	{
		name: "should_report_the_call_when_it_is_in_this_package_but_not_in_the_system_clock",
		path: "internal/clock/manual.go",
		src:  callsNow,
		want: []string{"internal/clock/manual.go:5: time.Now"},
	},
	{
		name: "should_report_the_call_when_another_package_has_a_file_named_like_the_system_clock",
		path: "internal/a/clock.go",
		src:  callsNow,
		want: []string{"internal/a/clock.go:5: time.Now"},
	},
	{
		name: "should_report_nothing_when_the_system_clock_calls_a_clock_function",
		path: "internal/clock/clock.go",
		src:  callsNow,
	},
	{
		name: "should_report_nothing_when_a_test_file_calls_a_clock_function",
		path: "internal/a/a_test.go",
		src:  callsNow,
	},
	{
		name: "should_report_nothing_when_other_parts_of_the_time_package_are_used",
		path: "a.go",
		src:  "package a\n\nimport \"time\"\n\nvar d, t = time.Second, time.Unix(0, 0)\n",
	},
	{
		name: "should_report_nothing_when_another_package_has_a_function_of_that_name",
		path: "a.go",
		src:  "package a\n\nimport (\n\t\"time\"\n\n\t\"x/clock\"\n)\n\nvar d, t = time.Second, clock.Now()\n",
	},
	{
		name: "should_skip_the_file_when_it_is_under_testdata",
		path: "internal/a/testdata/a.go",
		src:  callsNow,
	},
	{
		name: "should_skip_the_file_when_a_directory_name_starts_with_a_dot",
		path: ".claude/worktrees/x/a.go",
		src:  callsNow,
	},
	{
		name: "should_skip_the_file_when_it_is_an_installed_web_package",
		path: "web/node_modules/x/a.go",
		src:  callsNow,
	},
}

const callsNow = "package a\n\nimport \"time\"\n\nvar t = time.Now()\n"

func TestRealClockScan(t *testing.T) {
	for _, tt := range scanTests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := realClockUses(fstest.MapFS{tt.path: {Data: []byte(tt.src)}})
			if err != nil {
				t.Fatalf("scan: %v", err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("uses = %q, want %q", got, tt.want)
			}
		})
	}
	t.Run("should_fail_when_a_file_does_not_parse", func(t *testing.T) {
		if _, err := realClockUses(fstest.MapFS{"a.go": {Data: []byte("not Go")}}); err == nil {
			t.Error("no error, want one")
		}
	})
	t.Run("should_fail_when_a_file_or_directory_cannot_be_read", func(t *testing.T) {
		for _, name := range []string{"internal/a", "internal/a/a.go"} {
			tree := unreadable{fstest.MapFS{"internal/a/a.go": {Data: []byte(callsNow)}}, name}
			if _, err := realClockUses(tree); !errors.Is(err, fs.ErrPermission) {
				t.Errorf("%s: error = %v, want %v", name, err, fs.ErrPermission)
			}
		}
	})
	t.Run("should_find_no_real_clock_use_when_the_repository_is_scanned", func(t *testing.T) {
		tree := os.DirFS(moduleRoot(t))
		// Without this, a scan of the wrong directory would pass as well.
		if _, err := fs.Stat(tree, systemClockFile); err != nil {
			t.Fatalf("this is not the repository: %v", err)
		}
		uses, err := realClockUses(tree)
		if err != nil {
			t.Fatalf("scan: %v", err)
		}
		for _, use := range uses {
			t.Errorf("%s: take the time from a clock.Clock instead", use)
		}
	})
}

// unreadable is a tree in which one file or directory cannot be opened. The
// tree is a field and not embedded, because fs.ReadFile and fs.ReadDir would
// then use its own methods and go around Open.
type unreadable struct {
	tree fs.FS
	name string
}

func (u unreadable) Open(name string) (fs.File, error) {
	if name == u.name {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrPermission}
	}
	return u.tree.Open(name)
}

// moduleRoot returns the nearest directory above this package that holds go.mod.
func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("find the working directory: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("no go.mod above this package")
		}
		dir = parent
	}
}
