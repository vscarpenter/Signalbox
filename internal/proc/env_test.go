package proc

import (
	"errors"
	"io/fs"
	"slices"
	"testing"
)

// secretNames are variables that no child may get. The parent of the tests
// has a value for each.
var secretNames = []string{
	"GH_TOKEN", "GITHUB_TOKEN", "GH_ENTERPRISE_TOKEN", "GITHUB_ENTERPRISE_TOKEN",
	"ANTHROPIC_API_KEY", "AWS_SECRET_ACCESS_KEY", "SSH_AUTH_SOCK", "HTTPS_PROXY",
	"GIT_ASKPASS", "SSH_ASKPASS", "GIT_SSH_COMMAND", "GIT_CONFIG_GLOBAL", "GIT_CONFIG_COUNT",
	"GIT_EXTERNAL_DIFF", "GIT_PAGER", "PAGER", "EDITOR", "LANG",
	"GIT_CEILING_DIRECTORIES", "GIT_INDEX_FILE", "GIT_DIR", "GIT_WORK_TREE",
}

// inheritedNames are the variables that a child may get with the value of the
// parent, some of them only for gh.
var inheritedNames = []string{
	"PATH", "HOME", "XDG_CONFIG_HOME", "GH_CONFIG_DIR", "XDG_RUNTIME_DIR", "DBUS_SESSION_BUS_ADDRESS",
}

// full is a parent environment in which every variable of the tests is set.
func full(name string) (string, bool) {
	if slices.Contains(inheritedNames, name) || slices.Contains(secretNames, name) {
		return "parent " + name, true
	}
	return "", false
}

func empty(string) (string, bool) { return "", false }

var environmentTests = []struct {
	name   string
	spec   Spec
	parent func(string) (string, bool)
	want   []string
}{
	{
		name:   "should_build_environment_of_the_tool_when_parent_environment_is_full/git",
		spec:   Spec{Tool: Git},
		parent: full,
		want: []string{
			"GIT_OPTIONAL_LOCKS=0",
			"GIT_TERMINAL_PROMPT=0",
			"HOME=parent HOME",
			"LC_ALL=C",
			"PATH=parent PATH",
			"XDG_CONFIG_HOME=parent XDG_CONFIG_HOME",
		},
	},
	{
		name:   "should_build_environment_of_the_tool_when_parent_environment_is_full/gh",
		spec:   Spec{Tool: GitHubCLI},
		parent: full,
		want: []string{
			"DBUS_SESSION_BUS_ADDRESS=parent DBUS_SESSION_BUS_ADDRESS",
			"GH_CONFIG_DIR=parent GH_CONFIG_DIR",
			"GH_NO_UPDATE_NOTIFIER=1",
			"GH_PROMPT_DISABLED=1",
			"GH_TELEMETRY=false",
			"HOME=parent HOME",
			"LC_ALL=C",
			"PATH=parent PATH",
			"XDG_CONFIG_HOME=parent XDG_CONFIG_HOME",
			"XDG_RUNTIME_DIR=parent XDG_RUNTIME_DIR",
		},
	},
	{
		name:   "should_leave_out_a_variable_when_the_parent_does_not_have_it/git",
		spec:   Spec{Tool: Git},
		parent: empty,
		want:   []string{"GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0", "LC_ALL=C"},
	},
	{
		name:   "should_leave_out_a_variable_when_the_parent_does_not_have_it/gh",
		spec:   Spec{Tool: GitHubCLI},
		parent: empty,
		want:   []string{"GH_NO_UPDATE_NOTIFIER=1", "GH_PROMPT_DISABLED=1", "GH_TELEMETRY=false", "LC_ALL=C"},
	},
	{
		name: "should_pass_the_git_variables_of_the_spec_when_they_are_set",
		spec: Spec{Tool: Git, GitEnv: GitEnv{
			CeilingDirectories: "/work", IndexFile: "/shadow/index", Dir: "/shadow", WorkTree: "/work/tree",
		}},
		parent: empty,
		want: []string{
			"GIT_CEILING_DIRECTORIES=/work",
			"GIT_DIR=/shadow",
			"GIT_INDEX_FILE=/shadow/index",
			"GIT_OPTIONAL_LOCKS=0",
			"GIT_TERMINAL_PROMPT=0",
			"GIT_WORK_TREE=/work/tree",
			"LC_ALL=C",
		},
	},
}

func TestEnvironment(t *testing.T) {
	for _, tt := range environmentTests {
		t.Run(tt.name, func(t *testing.T) {
			got := slices.Sorted(slices.Values(environment(tt.spec, tt.parent)))
			if !slices.Equal(got, tt.want) {
				t.Errorf("environment = %q\nwant %q", got, tt.want)
			}
		})
	}
}

func TestFindMissing(t *testing.T) {
	for _, list := range []string{"/nonexistent/signalbox-test", ""} {
		t.Run("should_return_tool_absent_error_when_tool_is_not_installed/PATH="+list, func(t *testing.T) {
			t.Setenv("PATH", list)
			for _, tool := range []Tool{Git, GitHubCLI} {
				path, err := Find(tool)
				if failure := checkKind(t, err, KindToolMissing); failure.Method != string(tool) {
					t.Errorf("the error names %q, want %q", failure.Method, tool)
				}
				if !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("error = %v, want one that is %v", err, fs.ErrNotExist)
				}
				if path != "" {
					t.Errorf("path = %q beside an error", path)
				}
			}
		})
	}
}
