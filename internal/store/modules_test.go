package store

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

// The driver works with exactly the version of modernc.org/libc that its own
// go.mod names. Change the two together, after reading the go.mod of the new
// driver. "go get -u" would raise libc alone.
const (
	driverModule = "modernc.org/sqlite v1.64.0"
	libcModule   = "modernc.org/libc v1.80.1"
)

// pinError compares the text of a go.mod with the two versions above. A line
// that replaces or excludes one of the modules is an error too.
func pinError(goMod string) error {
	for _, want := range []string{driverModule, libcModule} {
		path, _, _ := strings.Cut(want, " ")
		var found []string
		for line := range strings.Lines(goMod) {
			if strings.Contains(line, path) {
				line, _, _ = strings.Cut(line, "//")
				found = append(found, strings.TrimSpace(strings.TrimPrefix(line, "require ")))
			}
		}
		if !slices.Equal(found, []string{want}) {
			return fmt.Errorf("go.mod has %q, want the one line %q", found, want)
		}
	}
	return nil
}

func TestModulePins(t *testing.T) {
	t.Run("should_fail_when_libc_version_differs_from_the_driver_requirement", func(t *testing.T) {
		content, err := os.ReadFile("../../go.mod")
		if err != nil {
			t.Fatal(err)
		}
		goMod := string(content)
		if err := pinError(goMod); err != nil {
			t.Error(err)
		}
		for name, altered := range map[string]string{
			"another libc":     strings.ReplaceAll(goMod, libcModule, "modernc.org/libc v1.83.5"),
			"another driver":   strings.ReplaceAll(goMod, driverModule, "modernc.org/sqlite v1.65.0"),
			"no libc":          strings.ReplaceAll(goMod, libcModule, "example.com/other v1.0.0"),
			"a longer version": strings.ReplaceAll(goMod, libcModule, libcModule+"-0.20270101000000-0123456789ab"),
			"a replacement":    goMod + "\nreplace modernc.org/libc => ../libc\n",
		} {
			if altered == goMod {
				t.Errorf("%s: the copy is not altered", name)
			}
			if pinError(altered) == nil {
				t.Errorf("%s: no error, want one", name)
			}
		}
	})
}
