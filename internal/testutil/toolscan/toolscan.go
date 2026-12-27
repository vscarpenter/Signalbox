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
// the tool, or that lets another package name it. It looks at every package with
// a file that imports internal/proc, and there at all files but the tests, for:
//
//   - the constant, and the name itself, which Go accepts for a proc.Tool
//   - the type proc.Tool, whichever tool it is for. A parameter, a field or a
//     variable of this type takes a plain "gh" from a package without the import,
//     and a conversion takes any text. Only the conversion of a literal, as in
//     proc.Tool("git"), is left out.
//   - a type that is declared as proc.Spec, or as a pointer, list or map of it,
//     because a package that knows its name can write a Spec without the import
//
// These forms still get past it:
//
//   - a name that is put together, as in proc.Spec{Tool: "g" + "h"}
//   - a constant of a package that does not import internal/proc
//   - internal/proc itself, which has no such import: a helper there can name gh
//   - in such a package, a proc.Tool that it reaches without the name of a type:
//     the field of a Spec that it gets from a function, a variable or a struct of
//     another package, or the parameter of a function that is handed on, as in
//     var Find = proc.Find
//   - a type parameter: a conversion to one, and a generic type of proc.Spec
//   - a Tool that reflection writes, as encoding/json does
//   - a Tool that is written through a pointer, as in *(*string)(&spec.Tool) = name
//   - a Spec of another tool that starts gh all the same, by its Path or because
//     that program does
//   - a package in a directory testdata, which another one can import
//   - a package in a directory that begins with a dot, for the same reason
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

// skipped reports whether the scan leaves out the file or directory name.
func skipped(name string) bool {
	base := path.Base(name)
	return name == "web/node_modules" || base == "testdata" || strings.HasPrefix(base, ".") && name != "."
}

// callSitesInPackage looks at the files of one directory. An import in one of
// them counts for all, because a file without it can give "gh" to a variable of
// the package that is a proc.Tool.
func callSitesInPackage(tree fs.FS, dir string, tool Tool) ([]string, error) {
	positions := token.NewFileSet()
	files, err := parsePackage(tree, dir, positions)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(files, func(file *ast.File) bool { return len(localNames(file, "Tool")) > 0 }) {
		return nil, nil
	}
	var sites []string
	for _, file := range files {
		for _, node := range callSitesInFile(file, tool) {
			at := positions.PositionFor(node.Pos(), false)
			sites = append(sites, fmt.Sprintf("%s:%d", at.Filename, at.Line))
		}
	}
	return slices.Compact(sites), nil // a line can have several reasons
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
		if entry.IsDir() || skipped(name) || path.Ext(name) != ".go" || strings.HasSuffix(name, "_test.go") {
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

// localNames returns what the type or constant name of internal/proc is called in
// file, for each import of that package.
func localNames(file *ast.File, name string) []string {
	var names []string
	for _, spec := range file.Imports {
		switch {
		case text(spec.Path) != procImport:
		case spec.Name == nil:
			names = append(names, "proc."+name)
		case spec.Name.Name == ".":
			names = append(names, name)
		default:
			names = append(names, spec.Name.Name+"."+name)
		}
	}
	return names
}

// callSitesInFile returns the nodes of file that CallSites reports, in their
// order.
func callSitesInFile(file *ast.File, tool Tool) []ast.Node {
	names, specs := localNames(file, "Tool"), localNames(file, "Spec")
	constants := localNames(file, tool.Constant)
	names = append(names, constants...)
	// fine has the nodes that look like the type proc.Tool or the constant and are
	// no call site: the type in the conversion of a literal and, beside a dot
	// import, a member with one of the two names. The walk meets each of them after
	// the node that puts it here.
	fine := map[ast.Node]bool{}
	var sites []ast.Node
	ast.Inspect(file, func(node ast.Node) bool {
		found := false
		switch node := node.(type) {
		case *ast.BasicLit:
			found = text(node) == tool.Program
		case *ast.Ident:
			found = !fine[node] && isOne(node, names)
		case *ast.SelectorExpr:
			found = !fine[node] && isOne(node, names)
			fine[node.Sel] = true
		case *ast.CallExpr:
			if len(node.Args) == 1 {
				_, literal := ast.Unparen(node.Args[0]).(*ast.BasicLit)
				fine[ast.Unparen(node.Fun)] = literal
			}
		case *ast.KeyValueExpr:
			fine[node.Key] = !isOne(node.Key, constants) // it can be the key of a map
		case *ast.Field:
			for _, name := range node.Names {
				fine[name] = true
			}
		case *ast.TypeSpec:
			found = isOne(element(node.Type), specs)
		}
		if found {
			sites = append(sites, node)
		}
		return true
	})
	return sites
}

func isOne(expr ast.Expr, names []string) bool { return slices.Contains(names, types.ExprString(expr)) }

// element returns the type that a pointer, a list or a map leads to, or the type
// itself.
func element(expr ast.Expr) ast.Expr {
	for {
		switch outer := expr.(type) {
		case *ast.ParenExpr:
			expr = outer.X
		case *ast.StarExpr:
			expr = outer.X
		case *ast.ArrayType:
			expr = outer.Elt
		case *ast.MapType:
			expr = outer.Value
		default:
			return expr
		}
	}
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
