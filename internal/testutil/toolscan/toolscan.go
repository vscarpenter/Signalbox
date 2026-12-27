// Package toolscan finds the code that starts an external program, so that a
// test can fail when a second package starts git or gh. Only tests may import
// it.
package toolscan

import (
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
)

const procImport = "github.com/vscarpenter/Signalbox/internal/proc"

// Tool is a program that one package alone may start.
type Tool struct {
	Constant string // its name in internal/proc, such as "GitHubCLI"
	Program  string // its value there, such as "gh"
	Runner   string // the directory of that one package, from the root of the repository
}

// CallSites lists, as "file:line", each place outside of the runner that names
// the tool in a Go file that imports internal/proc: by the constant, or by the
// name itself, which Go accepts for a proc.Tool. Tests are left out. It does not
// see a name that is put together from parts.
func CallSites(tree fs.FS, tool Tool) ([]string, error) {
	var sites []string
	err := fs.WalkDir(tree, ".", func(name string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case entry.IsDir() && (name == tool.Runner || skipped(name)):
			return fs.SkipDir
		case entry.IsDir() || skipped(name) || path.Ext(name) != ".go":
			return nil
		}
		src, err := fs.ReadFile(tree, name)
		if err != nil {
			return err
		}
		lines, err := callSitesInFile(name, src, tool)
		for _, line := range lines {
			sites = append(sites, fmt.Sprintf("%s:%d", name, line))
		}
		return err
	})
	return sites, err
}

func skipped(name string) bool {
	base := path.Base(name)
	return name == "web/node_modules" || base == "testdata" || strings.HasSuffix(base, "_test.go") ||
		strings.HasPrefix(base, ".") && name != "."
}

func callSitesInFile(name string, src []byte, tool Tool) ([]int, error) {
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, name, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(file.Imports, func(spec *ast.ImportSpec) bool { return text(spec.Path) == procImport }) {
		return nil, nil
	}
	var lines []int
	ast.Inspect(file, func(node ast.Node) bool {
		found := false
		switch node := node.(type) {
		case *ast.Ident:
			found = node.Name == tool.Constant
		case *ast.BasicLit:
			found = text(node) == tool.Program
		}
		if found {
			lines = append(lines, files.Position(node.Pos()).Line)
		}
		return true
	})
	return lines, nil
}

// text returns the value of a string literal, or "" for another literal.
func text(literal *ast.BasicLit) string {
	value, err := strconv.Unquote(literal.Value)
	if literal.Kind != token.STRING || err != nil {
		return ""
	}
	return value
}

// Repository returns the source of the module that the test belongs to.
func Repository(t testing.TB) fs.FS {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("toolscan: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return os.DirFS(dir)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("toolscan: no go.mod above this package")
		}
		dir = parent
	}
}
