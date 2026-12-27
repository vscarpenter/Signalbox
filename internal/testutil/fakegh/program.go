package fakegh

import (
	"os"
	"path/filepath"
	"syscall"
)

// tokenVariables are those from which gh would take a credential.
var tokenVariables = []string{"GH_TOKEN", "GITHUB_TOKEN", "GH_ENTERPRISE_TOKEN", "GITHUB_ENTERPRISE_TOKEN"}

// init makes a test binary that is started under the name gh act as the fake. A
// call in the TestMain of each package would do as well, but a package that
// forgot it would run all its tests again for each call of gh.
func init() {
	if filepath.Base(os.Args[0]) == programName {
		// Not os.Exit: with the race detector it can wait for a second first.
		syscall.Exit(program())
	}
}

func program() int { return 0 }
