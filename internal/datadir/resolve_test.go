package datadir_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/vscarpenter/Signalbox/internal/datadir"
	"github.com/vscarpenter/Signalbox/internal/testutil/homeguard"
)

func TestResolve(t *testing.T) {
	tests := []struct {
		name, flag, variable string
		want                 string // below the temporary directory
	}{
		{name: "flag before the rest", flag: "from-flag", variable: "from-variable", want: "from-flag"},
		{name: "variable before home", variable: "from-variable", want: "from-variable"},
		{name: "home when nothing is set", want: "home/.signalbox"},
		{name: "relative variable", variable: "a/../b/", want: "b"},
	}
	t.Run("should_prefer_flag_then_environment_then_home_when_directory_is_resolved", func(t *testing.T) {
		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				root := homeguard.New(t)
				t.Chdir(root)
				t.Setenv(datadir.HomeVariable, test.variable)

				got, err := datadir.Resolve(test.flag)
				if want := filepath.Join(root, test.want); err != nil || got != want {
					t.Errorf("Resolve(%q) = %q, %v; want %q", test.flag, got, err, want)
				}
				wantEntries(t, root, 1) // the home directory
				wantEntries(t, filepath.Join(root, "home"), 0)
			})
		}
	})

	t.Run("should_return_error_when_there_is_no_home_directory", func(t *testing.T) {
		homeguard.New(t)
		t.Setenv("HOME", "")
		t.Setenv(datadir.HomeVariable, "")
		if got, err := datadir.Resolve(""); err == nil {
			t.Errorf("Resolve = %q and no error, want an error", got)
		}
	})
}

func TestResolveTilde(t *testing.T) {
	const reason = ` begins with "~", which signalbox does not expand;` +
		` write the path in full, or put ./ before it for a directory with that name`
	t.Run("should_refuse_the_path_when_it_begins_with_a_tilde", func(t *testing.T) {
		root := homeguard.New(t)
		t.Chdir(root)
		for _, test := range []struct{ flag, variable, home, path string }{
			{flag: "~", path: "~"},
			{flag: "~/data", path: "~/data"},
			{variable: "~other/data", path: "~other/data"},
			{home: "~", path: "~/.signalbox"},
		} {
			t.Setenv(datadir.HomeVariable, test.variable)
			t.Setenv("HOME", test.home)
			got, err := datadir.Resolve(test.flag)
			var refused *datadir.RefusedError
			if want := test.path + reason; !errors.As(err, &refused) || err.Error() != want {
				t.Errorf("%+v: Resolve = %q, %v; want a RefusedError: %s", test, got, err, want)
			}
		}
	})

	t.Run("should_accept_a_directory_named_tilde_when_the_path_says_so", func(t *testing.T) {
		root := homeguard.New(t)
		t.Chdir(root)
		for _, path := range []string{"./~", filepath.Join(root, "~")} {
			if got, err := datadir.Resolve(path); err != nil || got != filepath.Join(root, "~") {
				t.Errorf("Resolve(%q) = %q, %v; want the directory ~ in %s", path, got, err, root)
			}
		}
	})
}

func wantEntries(t *testing.T, dir string, want int) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != want {
		t.Errorf("%s has the entries %v, %v; want %d, because resolving creates nothing", dir, entries, err, want)
	}
}
