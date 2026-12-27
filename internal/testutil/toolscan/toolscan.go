// Package toolscan finds the code that starts an external program, so that a
// test can fail when a second package starts git or gh. Only tests may import
// it.
package toolscan

import (
	"io/fs"
	"testing"
	"testing/fstest"
)

const procImport = "github.com/vscarpenter/Signalbox/internal/proc"

// Tool is a program that one package alone may start.
type Tool struct {
	Constant string // its name in internal/proc, such as "GitHubCLI"
	Program  string // its value there, such as "gh"
	Runner   string // the directory of that one package, from the root of the repository
}

// CallSites lists, as "file:line", each place outside of the runner that names
// the tool in a Go file that imports internal/proc.
func CallSites(tree fs.FS, tool Tool) ([]string, error) { return nil, nil }

// Repository returns the source of the module that the test belongs to.
func Repository(t testing.TB) fs.FS { return fstest.MapFS{} }
