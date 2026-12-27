package api

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// exemptPatterns are the constants that routes.go may register beside the rows
// of the table (ADR-0003, decision 3).
var exemptPatterns = []string{"apiCatchAll"}

// strayRegistrations reports each place in the Go files of tree that registers
// a pattern outside the route table, as "file:line: name". Test files are left
// out. A use of Handle or HandleFunc counts without a call as well, because
// `register := mux.Handle` registers patterns just the same.
func strayRegistrations(tree fs.FS) ([]string, error) {
	names, err := fs.Glob(tree, "*.go")
	if err != nil {
		return nil, err
	}
	var stray []string
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := fs.ReadFile(tree, name)
		if err != nil {
			return nil, err
		}
		found, err := strayInFile(name, src)
		if err != nil {
			return nil, err
		}
		stray = append(stray, found...)
	}
	return stray, nil
}

func strayInFile(name string, src []byte) ([]string, error) {
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, name, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var stray []string
	allowed := map[ast.Node]bool{} // the functions of the calls that the table needs
	ast.Inspect(file, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.CallExpr:
			allowed[node.Fun] = name == "routes.go" && len(node.Args) > 0 && isTablePattern(node.Args[0])
		case *ast.SelectorExpr:
			used := node.Sel.Name
			if (used == "Handle" || used == "HandleFunc") && !allowed[node] {
				stray = append(stray, fmt.Sprintf("%s:%d: %s", name, files.Position(node.Pos()).Line, used))
			}
		}
		return true
	})
	return stray, nil
}

// isTablePattern reports whether a pattern is written as row.pattern() or as
// one of the exempt constants.
func isTablePattern(pattern ast.Expr) bool {
	text := types.ExprString(pattern)
	return text == "row.pattern()" || slices.Contains(exemptPatterns, text)
}

// scanTests plant one file each in a directory that is otherwise empty.
var scanTests = []struct {
	name, file, body string
	want             []string
}{
	{
		name: "should_fail_when_a_registered_pattern_is_missing_from_the_route_table",
		file: "stream.go",
		body: "mux.HandleFunc(\"GET /api/v1/stream\", stream)\n\tmux.Handle(\"/x\", handler)",
		want: []string{"stream.go:4: HandleFunc", "stream.go:5: Handle"},
	},
	{
		name: "should_fail_when_routes_go_registers_a_pattern_that_is_no_row",
		file: "routes.go",
		body: "mux.Handle(\"GET /api/v1/stream\", handler)\n\tmux.Handle(other, handler)\n\tmux.Handle(name.String(), handler)",
		want: []string{"routes.go:4: Handle", "routes.go:5: Handle", "routes.go:6: Handle"},
	},
	{
		name: "should_fail_when_the_function_is_passed_on_and_not_called",
		file: "routes.go",
		body: "register := mux.Handle\n\tregister(\"/x\", handler)",
		want: []string{"routes.go:4: Handle"},
	},
	{
		name: "should_fail_when_another_file_registers_a_row_or_the_catch_all",
		file: "other.go",
		body: "mux.Handle(row.pattern(), handler)\n\tmux.Handle(apiCatchAll, handler)",
		want: []string{"other.go:4: Handle", "other.go:5: Handle"},
	},
	{
		name: "should_pass_when_routes_go_registers_a_row_and_the_catch_all",
		file: "routes.go",
		body: "mux.Handle(row.pattern(), handler)\n\tmux.HandleFunc(apiCatchAll, catchAll)",
	},
	{
		name: "should_pass_when_a_test_file_registers_a_pattern",
		file: "routes_test.go",
		body: "mux.Handle(\"/x\", handler)",
	},
}

func TestRegistrationScan(t *testing.T) {
	for _, tt := range scanTests {
		t.Run(tt.name, func(t *testing.T) {
			src := "package api\n\nfunc f() {\n\t" + tt.body + "\n}\n"
			got, err := strayRegistrations(fstest.MapFS{tt.file: {Data: []byte(src)}})
			if err != nil {
				t.Fatalf("scan: %v", err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("registrations = %q, want %q", got, tt.want)
			}
		})
	}
	t.Run("should_return_an_error_when_a_file_does_not_parse", func(t *testing.T) {
		if _, err := strayRegistrations(fstest.MapFS{"a.go": {Data: []byte("not Go")}}); err == nil {
			t.Error("no error, want one")
		}
	})
	t.Run("should_find_no_other_registration_when_the_package_is_scanned", func(t *testing.T) {
		tree := os.DirFS(".")
		// Without this, a scan of the wrong directory would pass as well.
		if _, err := fs.Stat(tree, "routes.go"); err != nil {
			t.Fatalf("this is not the package: %v", err)
		}
		got, err := strayRegistrations(tree)
		if err != nil {
			t.Fatalf("scan: %v", err)
		}
		for _, place := range got {
			t.Errorf("%s: add a row to the table in routes.go instead", place)
		}
	})
}
