package homeguard_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// helpers has the packages that only tests may import.
const helpers = "github.com/vscarpenter/Signalbox/internal/testutil/"

// testOnlyUses reports, as "file:line: what", each import of a test helper and
// each use of datadir.SetPathGuard in the Go files of tree. It leaves out the
// tests and the helpers themselves.
func testOnlyUses(tree fs.FS) ([]string, error) {
	var uses []string
	err := fs.WalkDir(tree, ".", func(name string, entry fs.DirEntry, err error) error {
		base := path.Base(name)
		hidden := strings.HasPrefix(base, ".") && name != "."
		switch {
		case err != nil:
			return err
		case entry.IsDir() && (hidden || base == "testdata" || name == "internal/testutil" || name == "web/node_modules"):
			return fs.SkipDir
		case entry.IsDir() || hidden || path.Ext(name) != ".go" || strings.HasSuffix(name, "_test.go"):
			return nil
		}
		src, err := fs.ReadFile(tree, name)
		if err != nil {
			return err
		}
		found, err := usesInFile(name, src)
		uses = append(uses, found...)
		return err
	})
	return uses, err
}

func usesInFile(name string, src []byte) ([]string, error) {
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, name, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var uses []string
	var declared *ast.Ident // the name in the declaration of a function is no use of it
	ast.Inspect(file, func(node ast.Node) bool {
		what := ""
		switch node := node.(type) {
		case *ast.FuncDecl:
			declared = node.Name
		case *ast.ImportSpec:
			if local, found := strings.CutPrefix(strings.Trim(node.Path.Value, "\"`"), helpers); found {
				what = local
			}
		case *ast.Ident:
			if node.Name == "SetPathGuard" && node != declared {
				what = node.Name
			}
		}
		if what != "" {
			uses = append(uses, fmt.Sprintf("%s:%d: %s", name, files.Position(node.Pos()).Line, what))
		}
		return true
	})
	return uses, nil
}

const (
	importsHelper = "package a\n\nimport _ \"" + helpers + "homeguard\"\n"
	setsGuard     = "package a\n\nimport d \"x/datadir\"\n\nvar restore = d.SetPathGuard(nil)\n"
)

func TestOnlyTestsUseTheGuard(t *testing.T) {
	for _, tt := range []struct {
		name, path, src string
		want            []string
	}{
		{"should_report_the_import_when_a_product_file_has_it", "internal/a/a.go", importsHelper,
			[]string{"internal/a/a.go:3: homeguard"}},
		{"should_report_the_call_when_a_product_file_sets_the_guard", "cmd/a/a.go", setsGuard,
			[]string{"cmd/a/a.go:5: SetPathGuard"}},
		{"should_report_the_call_when_the_package_itself_sets_the_guard", "internal/datadir/datadir.go",
			"package datadir\n\nfunc SetPathGuard() {}\n\nfunc init() { SetPathGuard() }\n",
			[]string{"internal/datadir/datadir.go:5: SetPathGuard"}},
		{"should_report_nothing_when_a_test_imports_the_helper", "internal/a/a_test.go", importsHelper, nil},
		{"should_report_nothing_when_a_helper_sets_the_guard", "internal/testutil/a/a.go", setsGuard, nil},
		{"should_skip_the_file_when_it_is_in_a_linked_worktree", ".claude/worktrees/a/a.go", setsGuard, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := testOnlyUses(fstest.MapFS{tt.path: {Data: []byte(tt.src)}})
			if err != nil || !slices.Equal(got, tt.want) {
				t.Errorf("uses = %q, %v; want %q", got, err, tt.want)
			}
		})
	}

	t.Run("should_find_no_use_outside_of_tests_when_the_repository_is_scanned", func(t *testing.T) {
		tree := os.DirFS("../../..")
		// Without this, a scan of the wrong directory would pass as well.
		if _, err := fs.Stat(tree, "internal/testutil/homeguard/homeguard.go"); err != nil {
			t.Fatalf("this is not the repository: %v", err)
		}
		uses, err := testOnlyUses(tree)
		if err != nil {
			t.Fatalf("scan: %v", err)
		}
		for _, use := range uses {
			t.Errorf("%s: only tests may use this", use)
		}
	})
}
