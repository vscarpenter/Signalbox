//go:build integration

package proc

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFind(t *testing.T) {
	t.Run("should_return_absolute_path_when_a_relative_entry_comes_first", func(t *testing.T) {
		root := t.TempDir()
		for name, mode := range map[string]fs.FileMode{
			"relative/git": 0o700, "no-program/git": 0o600, "first/git": 0o700, "second/git": 0o700,
		} {
			file := filepath.Join(root, name)
			if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, nil, mode); err != nil {
				t.Fatal(err)
			}
		}
		t.Chdir(filepath.Join(root, "relative"))
		t.Setenv("PATH", strings.Join([]string{
			"", ".", "../relative", root + "/no-program", root + "/first", root + "/second",
		}, string(filepath.ListSeparator)))

		path, err := Find(Git)
		if want := filepath.Join(root, "first/git"); err != nil || path != want {
			t.Errorf("path = %q, error %v; want %q", path, err, want)
		}
	})
}
