package domain

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "write the golden files instead of comparing with them")

const goldenDir = "testdata/golden"

// goldenFile is one sample of a registered type and the file that holds its JSON.
type goldenFile struct {
	name       string
	structType reflect.Type
	sample     any
}

// goldenFiles returns the files that belong to the registry, ordered by type
// and sample.
func goldenFiles(registry WireRegistry) []goldenFile {
	var files []goldenFile
	for _, entry := range registry.Structs {
		for _, sample := range slices.Sorted(maps.Keys(entry.Samples)) {
			name := entry.Type.Name() + "." + sample + ".json"
			files = append(files, goldenFile{name, entry.Type, entry.Samples[sample]})
		}
	}
	return files
}

// encodeGolden returns the JSON of value in the form of a golden file.
func encodeGolden(value any) ([]byte, error) {
	text, err := json.Marshal(value, jsontext.WithIndent("  "))
	return append(text, '\n'), err
}

// checkGolden returns an error when the file at path does not hold got. With
// write it writes the file instead.
func checkGolden(path string, got []byte, write bool) error {
	if write {
		return os.WriteFile(path, got, 0o644)
	}
	want, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read the golden file, which -update writes: %w", err)
	}
	if !bytes.Equal(got, want) {
		return fmt.Errorf("%s differs from the output, and only -update changes it\noutput:\n%s\nfile:\n%s", path, got, want)
	}
	return nil
}

// roundTrip decodes text into a new value of the type of sample. It returns an
// error unless that gives sample and encodes to text again.
func roundTrip(text []byte, sample any) error {
	decoded := reflect.New(reflect.TypeOf(sample))
	if err := json.Unmarshal(text, decoded.Interface(), json.RejectUnknownMembers(true)); err != nil {
		return err
	}
	if got := decoded.Elem().Interface(); !reflect.DeepEqual(got, sample) {
		return fmt.Errorf("decoded = %+v, want %+v", got, sample)
	}
	back, err := encodeGolden(decoded.Elem().Interface())
	if err != nil {
		return err
	}
	if !bytes.Equal(back, text) {
		return fmt.Errorf("encoded again:\n%s\nwant:\n%s", back, text)
	}
	return nil
}

// orphanGoldenFiles returns the entries of dir that belong to no sample.
func orphanGoldenFiles(dir string, registry WireRegistry) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var orphans []string
	for _, entry := range entries {
		belongs := func(file goldenFile) bool { return file.name == entry.Name() }
		if !slices.ContainsFunc(goldenFiles(registry), belongs) {
			orphans = append(orphans, entry.Name())
		}
	}
	return orphans, nil
}

// The first test writes the golden files when -update is set, so it stands in
// front of the tests that read them.
func TestGoldenFiles(t *testing.T) {
	t.Run("should_match_golden_file_when_each_registered_type_is_marshalled", func(t *testing.T) {
		for _, file := range goldenFiles(WireContract()) {
			t.Run(file.name, func(t *testing.T) {
				got, err := encodeGolden(file.sample)
				if err != nil {
					t.Fatalf("encode the sample: %v", err)
				}
				if err := checkGolden(filepath.Join(goldenDir, file.name), got, *update); err != nil {
					t.Error(err)
				}
			})
		}
	})
	t.Run("should_decode_golden_file_back_to_an_equal_value_when_round_tripped", func(t *testing.T) {
		for _, file := range goldenFiles(WireContract()) {
			t.Run(file.name, func(t *testing.T) {
				text, err := os.ReadFile(filepath.Join(goldenDir, file.name))
				if err != nil {
					t.Fatal(err)
				}
				if err := roundTrip(text, file.sample); err != nil {
					t.Error(err)
				}
			})
		}
	})
	t.Run("should_fail_when_a_golden_file_matches_no_registered_sample", func(t *testing.T) {
		dir := t.TempDir()
		for _, name := range []string{"Known.old.json", "Known.shown.json", "Removed.shown.json"} {
			writeFile(t, filepath.Join(dir, name), "{}\n")
		}
		type Known struct{}
		registry := WireRegistry{Structs: []WireStruct{wireStruct(map[string]Known{"shown": {}})}}
		orphans, err := orphanGoldenFiles(dir, registry)
		if want := []string{"Known.old.json", "Removed.shown.json"}; err != nil || !slices.Equal(orphans, want) {
			t.Errorf("orphans = %q, %v, want %q", orphans, err, want)
		}

		orphans, err = orphanGoldenFiles(goldenDir, WireContract())
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range orphans {
			t.Errorf("%s belongs to no registered sample: remove the file", filepath.Join(goldenDir, name))
		}
	})
}

func TestRoundTrip(t *testing.T) {
	type Known struct {
		ID string `json:"id"`
	}
	tests := []struct{ name, text, want string }{
		{"should_fail_when_the_text_has_an_unknown_member", "{\n  \"id\": \"shown\",\n  \"extra\": 1\n}\n", "unknown object member name"},
		{"should_fail_when_the_text_holds_another_value", "{\n  \"id\": \"other\"\n}\n", "decoded = {ID:other}"},
		{"should_fail_when_the_text_has_another_form", "{\"id\":\"shown\"}\n", "encoded again"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := roundTrip([]byte(tt.text), Known{ID: "shown"}); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want one with %q", err, tt.want)
			}
		})
	}
}

func TestUpdateFlag(t *testing.T) {
	t.Run("should_only_compare_when_the_update_flag_is_not_given", func(t *testing.T) {
		if got := flag.Lookup("update").DefValue; got != "false" {
			t.Errorf("-update is %s by default, want false", got)
		}
	})
}

func TestCheckGolden(t *testing.T) {
	const old = "{\n  \"id\": \"old\"\n}\n"
	changed := strings.Replace(old, "old", "new", 1)

	t.Run("should_fail_and_leave_the_file_unchanged_when_output_differs_and_update_is_not_set", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "Known.shown.json")
		writeFile(t, path, old)
		if err := checkGolden(path, []byte(changed), false); err == nil || !strings.Contains(err.Error(), path) {
			t.Errorf("error = %v, want one that names %s", err, path)
		}
		if got := readFile(t, path); got != old {
			t.Errorf("the file holds %q, want it to stay %q", got, old)
		}
	})
	t.Run("should_fail_and_write_nothing_when_the_file_is_missing_and_update_is_not_set", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "Known.shown.json")
		if err := checkGolden(path, []byte(changed), false); err == nil || !strings.Contains(err.Error(), path) {
			t.Errorf("error = %v, want one that names %s", err, path)
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Errorf("stat = %v, want no file", err)
		}
	})
	t.Run("should_pass_when_the_file_holds_the_output", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "Known.shown.json")
		writeFile(t, path, old)
		if err := checkGolden(path, []byte(old), false); err != nil {
			t.Error(err)
		}
	})
	t.Run("should_write_the_file_when_update_is_set", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "Known.shown.json")
		writeFile(t, path, old)
		if err := checkGolden(path, []byte(changed), true); err != nil {
			t.Fatal(err)
		}
		if got := readFile(t, path); got != changed {
			t.Errorf("the file holds %q, want %q", got, changed)
		}
	})
}

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}
