// Package toolscan finds the code that starts an external program, so that a
// test can fail when a second package starts git or gh. Only tests may import
// it.
package toolscan

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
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
// the tool. It looks at every package with a file that imports internal/proc,
// and there at all files but the tests, for three things: the constant, the name
// itself, which Go accepts for a proc.Tool, and a conversion of anything but a
// literal to proc.Tool, whichever tool that gives.
//
// Four forms still get past it: a name that is put together without a
// conversion, as in proc.Spec{Tool: "g" + "h"}; a constant of a package that
// does not import internal/proc; a conversion that calls the type by another
// name; and a Spec whose Path is another program than its Tool.
func CallSites(tree fs.FS, tool Tool) ([]string, error) {
	var sites []string
	err := fs.WalkDir(tree, ".", func(name string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case !entry.IsDir():
			return nil
		case skipped(name):
			return fs.SkipDir
		case name == tool.Runner:
			return nil // and go on below it, where other packages can be
		}
		found, err := callSitesInPackage(tree, name, tool)
		sites = append(sites, found...)
		return err
	})
	return sites, err
}

func skipped(name string) bool {
	base := path.Base(name)
	return name == "web/node_modules" || base == "testdata" || strings.HasSuffix(base, "_test.go") ||
		strings.HasPrefix(base, ".") && name != "."
}

// callSitesInPackage looks at the files of one directory. An import in one of
// them counts for all, because a file without it can pass "gh" to a function of
// the package that takes a proc.Tool.
func callSitesInPackage(tree fs.FS, dir string, tool Tool) ([]string, error) {
	positions := token.NewFileSet()
	files, err := parsePackage(tree, dir, positions)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(files, func(file *ast.File) bool { return len(toolTypes(file)) > 0 }) {
		return nil, nil
	}
	var sites []string
	for _, file := range files {
		names := toolTypes(file)
		ast.Inspect(file, func(node ast.Node) bool {
			if namesTool(node, tool, names) {
				at := positions.PositionFor(node.Pos(), false)
				sites = append(sites, fmt.Sprintf("%s:%d", at.Filename, at.Line))
			}
			return true
		})
	}
	return sites, nil
}

// parsePackage reads the Go files of one directory, but not the tests.
func parsePackage(tree fs.FS, dir string, positions *token.FileSet) ([]*ast.File, error) {
	entries, err := fs.ReadDir(tree, dir)
	if err != nil {
		return nil, err
	}
	var files []*ast.File
	for _, entry := range entries {
		name := path.Join(dir, entry.Name())
		if entry.IsDir() || skipped(name) || path.Ext(name) != ".go" {
			continue
		}
		src, err := fs.ReadFile(tree, name)
		if err != nil {
			return nil, err
		}
		file, err := parser.ParseFile(positions, name, src, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		files = append(files, file)
	}
	return files, nil
}

// toolTypes returns what the type proc.Tool is called in file, for each import
// of internal/proc.
func toolTypes(file *ast.File) []string {
	var names []string
	for _, spec := range file.Imports {
		switch {
		case text(spec.Path) != procImport:
		case spec.Name == nil:
			names = append(names, "proc.Tool")
		case spec.Name.Name == ".":
			names = append(names, "Tool")
		default:
			names = append(names, spec.Name.Name+".Tool")
		}
	}
	return names
}

func namesTool(node ast.Node, tool Tool, toolTypes []string) bool {
	switch node := node.(type) {
	case *ast.Ident:
		return node.Name == tool.Constant
	case *ast.BasicLit:
		return text(node) == tool.Program
	case *ast.CallExpr:
		if len(node.Args) != 1 || !slices.Contains(toolTypes, types.ExprString(ast.Unparen(node.Fun))) {
			return false
		}
		_, literal := ast.Unparen(node.Args[0]).(*ast.BasicLit)
		return !literal
	}
	return false
}

// text returns the value of a string literal, or "" for a number.
func text(literal *ast.BasicLit) string {
	value, err := strconv.Unquote(literal.Value)
	if err != nil {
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
