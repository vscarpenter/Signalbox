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

func wantEntries(t *testing.T, dir string, want int) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != want {
		t.Errorf("%s has the entries %v, %v; want %d, because resolving creates nothing", dir, entries, err, want)
	}
}

const (
	flagAddress     = "127.0.0.1:1001"
	variableAddress = "[::1]:1002"
	fileAddress     = "127.0.0.1:1003"
)

func found() (datadir.Runtime, error)   { return datadir.Runtime{Address: fileAddress}, nil }
func missing() (datadir.Runtime, error) { return datadir.Runtime{}, datadir.ErrNoRuntimeFile }

func TestResolveAddress(t *testing.T) {
	tests := []struct {
		name, flag, variable string
		readRuntime          func() (datadir.Runtime, error)
		want                 string
		wantSource           datadir.AddressSource
	}{
		{"flag", flagAddress, variableAddress, found, flagAddress, datadir.SourceFlag},
		{"environment", "", variableAddress, found, variableAddress, datadir.SourceEnvironment},
		{"runtime file", "", "", found, fileAddress, datadir.SourceRuntimeFile},
		{"default", "", "", missing, "127.0.0.1:4310", datadir.SourceDefault},
	}
	t.Run("should_prefer_flag_then_environment_then_runtime_file_then_default_when_address_is_resolved", func(t *testing.T) {
		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				got, source, err := datadir.ResolveAddressFrom(test.flag, test.variable, test.readRuntime)
				if err != nil || got != test.want || source != test.wantSource {
					t.Errorf("address = %q from %q, %v; want %q from %q", got, source, err, test.want, test.wantSource)
				}
			})
		}
	})
}

func TestResolveAddressRefuses(t *testing.T) {
	t.Run("should_return_error_when_a_given_address_is_not_host_and_port", func(t *testing.T) {
		for _, bad := range []string{
			"127.0.0.1", ":1001", "127.0.0.1:", "127.0.0.1:0", "127.0.0.1:65536", "127.0.0.1:http",
			"http://127.0.0.1:1001", "::1:1001", " ",
		} {
			if got, _, err := datadir.ResolveAddressFrom(bad, variableAddress, found); !errors.Is(err, datadir.ErrBadAddress) {
				t.Errorf("flag %q: address = %q, error = %v; want ErrBadAddress", bad, got, err)
			}
			if got, _, err := datadir.ResolveAddressFrom("", bad, found); !errors.Is(err, datadir.ErrBadAddress) {
				t.Errorf("variable %q: address = %q, error = %v; want ErrBadAddress", bad, got, err)
			}
		}
	})
}
