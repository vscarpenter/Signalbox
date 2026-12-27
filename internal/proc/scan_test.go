package proc

import (
	"fmt"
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

// execImports lists, as "file:line", each import of os/exec in the Go files of
// tree that belong to neither this package nor a test helper. Test files are
// left out: some start the built binary.
func execImports(tree fs.FS) ([]string, error) {
	var found []string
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
		files := token.NewFileSet()
		file, err := parser.ParseFile(files, name, src, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			if imported, _ := strconv.Unquote(spec.Path.Value); imported == "os/exec" {
				found = append(found, fmt.Sprintf("%s:%d", name, files.Position(spec.Pos()).Line))
			}
		}
		return nil
	})
	return found, err
}

// skipped reports whether the scan leaves out the file or directory name.
func skipped(name string) bool {
	base := path.Base(name)
	return name == "internal/proc" || name == "internal/testutil" || name == "web/node_modules" ||
		base == "testdata" || strings.HasSuffix(base, "_test.go") || (strings.HasPrefix(base, ".") && name != ".")
}

const importsExec = "package a\n\nimport \"os/exec\"\n\nvar c exec.Cmd\n"

var scanTests = []struct {
	name string
	path string
	src  string
	want []string
}{
	{"should_fail_when_another_package_imports_os_exec",
		"internal/a/a.go", importsExec, []string{"internal/a/a.go:3"}},
	{"should_fail_when_a_command_imports_os_exec",
		"cmd/a/main.go", importsExec, []string{"cmd/a/main.go:3"}},
	{"should_fail_when_the_import_has_another_name_and_stands_between_others", "a.go",
		"package a\n\nimport (\n\t\"os\"\n\trun `os/exec`\n)\n\nvar c, f = run.Cmd{}, os.Args\n", []string{"a.go:5"}},
	{"should_fail_when_a_build_tag_leaves_the_file_out",
		"a.go", "//go:build never\n\n" + importsExec, []string{"a.go:5"}},
	{"should_fail_when_the_name_of_a_directory_begins_like_an_exempt_one",
		"internal/process/a.go", importsExec, []string{"internal/process/a.go:3"}},
	{"should_pass_when_this_package_imports_os_exec", "internal/proc/a.go", importsExec, nil},
	{"should_pass_when_a_test_helper_imports_os_exec", "internal/testutil/a/a.go", importsExec, nil},
	{"should_pass_when_a_test_file_imports_os_exec", "internal/a/a_test.go", importsExec, nil},
	{"should_pass_when_the_file_is_in_a_linked_worktree", ".claude/worktrees/x/a.go", importsExec, nil},
	{"should_pass_when_the_file_is_test_data", "internal/a/testdata/a.go", importsExec, nil},
	{"should_pass_when_the_file_is_an_installed_web_package", "web/node_modules/x/a.go", importsExec, nil},
	{"should_pass_when_os_is_imported", "a.go", "package a\n\nimport \"os\"\n\nvar a = os.Args\n", nil},
}

func TestExecImportScan(t *testing.T) {
	for _, tt := range scanTests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := execImports(fstest.MapFS{tt.path: {Data: []byte(tt.src)}})
			if err != nil {
				t.Fatalf("scan: %v", err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("imports = %q, want %q", got, tt.want)
			}
		})
	}
	t.Run("should_fail_when_a_file_does_not_parse", func(t *testing.T) {
		if _, err := execImports(fstest.MapFS{"a.go": {Data: []byte("not Go")}}); err == nil {
			t.Error("no error, want one")
		}
	})
	t.Run("should_find_no_import_of_os_exec_when_the_repository_is_scanned", func(t *testing.T) {
		tree := os.DirFS(moduleRoot(t))
		// Without this, a scan of the wrong directory would pass as well.
		if _, err := fs.Stat(tree, "internal/proc/proc.go"); err != nil {
			t.Fatalf("this is not the repository: %v", err)
		}
		imports, err := execImports(tree)
		if err != nil {
			t.Fatalf("scan: %v", err)
		}
		for _, found := range imports {
			t.Errorf("%s imports os/exec: start the program through internal/proc instead", found)
		}
	})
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
