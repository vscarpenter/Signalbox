package proc

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

// Tool is a program that Signalbox starts.
type Tool string

const (
	Git       Tool = "git"
	GitHubCLI Tool = "gh"
)

// Find returns the absolute path of tool, from the PATH of this process. It
// skips relative entries, so that a program in the working directory of the
// daemon is never found.
func Find(tool Tool) (string, error) {
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if !filepath.IsAbs(dir) {
			continue
		}
		if path, err := exec.LookPath(filepath.Join(dir, string(tool))); err == nil {
			return path, nil
		}
	}
	return "", &Error{Method: string(tool), Kind: KindToolMissing, cause: syscall.ENOENT}
}

// The variables of a child. The list is section 2.2 of
// tasks/collectors/spec.md, and adding a name starts there. No name of a token
// is on it: gh reads its own credential store.
var (
	fixedVariables = map[Tool][]string{
		Git:       {"LC_ALL=C", "GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0"},
		GitHubCLI: {"LC_ALL=C", "GH_PROMPT_DISABLED=1", "GH_NO_UPDATE_NOTIFIER=1", "GH_TELEMETRY=false"},
	}
	inheritedVariables = map[Tool][]string{
		Git: {"PATH", "HOME", "XDG_CONFIG_HOME"},
		GitHubCLI: {"PATH", "HOME", "XDG_CONFIG_HOME",
			"GH_CONFIG_DIR", "XDG_RUNTIME_DIR", "DBUS_SESSION_BUS_ADDRESS"},
	}
)

// GitEnv holds the variables of git that differ from call to call. They never
// come from the environment of the daemon. An empty one is not passed.
type GitEnv struct {
	CeilingDirectories string // GIT_CEILING_DIRECTORIES
	IndexFile          string // GIT_INDEX_FILE
	Dir                string // GIT_DIR
	WorkTree           string // GIT_WORK_TREE
}

// environment builds the variables of a child. lookup reads the environment
// of the daemon.
func environment(spec Spec, lookup func(string) (string, bool)) []string {
	var variables []string
	variables = append(variables, fixedVariables[spec.Tool]...)
	for _, name := range inheritedVariables[spec.Tool] {
		if value, ok := lookup(name); ok {
			variables = append(variables, name+"="+value)
		}
	}
	for name, value := range map[string]string{
		"GIT_CEILING_DIRECTORIES": spec.GitEnv.CeilingDirectories,
		"GIT_INDEX_FILE":          spec.GitEnv.IndexFile,
		"GIT_DIR":                 spec.GitEnv.Dir,
		"GIT_WORK_TREE":           spec.GitEnv.WorkTree,
	} {
		if value != "" {
			variables = append(variables, name+"="+value)
		}
	}
	return variables
}
