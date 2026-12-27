package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/vscarpenter/Signalbox/internal/domain"
)

func TestOut(t *testing.T) {
	t.Run("should_replace_the_file_when_out_is_given", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "api.ts")
		for _, old := range []string{"", strings.Repeat("old text\n", 100)} {
			if old != "" {
				writeFile(t, path, old)
			}
			if status, message := call(smallContract(), "-out", path); status != 0 || message != "" {
				t.Fatalf("exit status %d, message %q, want 0 and none", status, message)
			}
			wantOnlyFile(t, path, smallContractFile)
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != 0o644 {
			t.Errorf("mode = %o, want 644", got)
		}
	})
	t.Run("should_keep_the_old_text_for_a_reader_when_the_file_is_replaced", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "api.ts")
		writeFile(t, path, "old text\n")
		reader, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		defer reader.Close()
		// The new file is made beside the old one, so the run needs no other directory.
		t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))
		if status, message := call(smallContract(), "-out", path); status != 0 {
			t.Fatalf("exit status %d, message %q, want 0", status, message)
		}
		if got, err := io.ReadAll(reader); err != nil || string(got) != "old text\n" {
			t.Errorf("the reader gets %q, %v, want the old text", got, err)
		}
		wantOnlyFile(t, path, smallContractFile)
	})
}

func TestFailedOut(t *testing.T) {
	t.Run("should_leave_existing_file_unchanged_when_generation_fails", func(t *testing.T) {
		type Priced struct {
			Price float64 `json:"price"`
		}
		path := filepath.Join(t.TempDir(), "api.ts")
		writeFile(t, path, "old text\n")
		status, message := call(registryOf(reflect.TypeFor[Priced]()), "-out", path)
		if status != 1 || !strings.Contains(message, "Priced.Price") {
			t.Errorf("exit status %d, message %q, want 1 and one that names Priced.Price", status, message)
		}
		wantOnlyFile(t, path, "old text\n")
	})
	t.Run("should_leave_no_temporary_file_when_the_path_cannot_be_replaced", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "api.ts")
		if err := os.Mkdir(path, 0o755); err != nil {
			t.Fatal(err)
		}
		status, message := call(smallContract(), "-out", path)
		if status != 1 {
			t.Errorf("exit status %d, want 1", status)
		}
		// The message names the temporary file as well. The pattern in .gitignore has to match it.
		wantParts(t, message, path, "/.api.ts.", ".tmp ")
		wantNoOtherFile(t, path)
	})
}

// TestFailedWrite gives fillAndRename a file that it cannot write to, which has
// the effect of a full disk.
func TestFailedWrite(t *testing.T) {
	// openFiles returns a path with an old file, and a temporary file beside it that is open for reading.
	openFiles := func(t *testing.T) (path string, temp *os.File) {
		path = filepath.Join(t.TempDir(), "api.ts")
		writeFile(t, path, "old text\n")
		writeFile(t, path+".tmp", "")
		temp, err := os.Open(path + ".tmp")
		if err != nil {
			t.Fatal(err)
		}
		return path, temp
	}
	t.Run("should_keep_the_old_file_when_the_temporary_file_cannot_be_written", func(t *testing.T) {
		path, temp := openFiles(t)
		if err := fillAndRename(temp, []byte("new text\n"), path); err == nil {
			t.Error("error = nil, want one")
		}
		wantOnlyFile(t, path, "old text\n")
	})
	t.Run("should_report_each_error_when_the_temporary_file_is_closed", func(t *testing.T) {
		path, temp := openFiles(t)
		temp.Close()
		err := fillAndRename(temp, []byte("new text\n"), path)
		if err == nil {
			t.Fatal("error = nil, want one")
		}
		wantParts(t, err.Error(), "write "+temp.Name(), "chmod "+temp.Name(), "close "+temp.Name())
		wantOnlyFile(t, path, "old text\n")
	})
}

func TestCheck(t *testing.T) {
	t.Run("should_report_no_drift_when_committed_file_matches_the_real_registry", func(t *testing.T) {
		if err := check("../../../web/src/types/api.ts", domain.WireContract()); err != nil {
			t.Error(err)
		}
	})
	t.Run("should_fail_gen_check_when_a_go_field_is_added_without_regenerating", func(t *testing.T) {
		before := domain.WireRegistry{Structs: []domain.WireStruct{{Type: reflect.TypeFor[Owner]()}}}
		type Owner struct {
			Name string  `json:"name"`
			Team *string `json:"team"`
		}
		after := domain.WireRegistry{Structs: []domain.WireStruct{{Type: reflect.TypeFor[Owner]()}}}
		path := filepath.Join(t.TempDir(), "api.ts")
		committed := generated(t, before)
		writeFile(t, path, committed)

		if status, message := call(before, "-check", path); status != 0 || message != "" {
			t.Errorf("before: exit status %d, message %q, want 0 and none", status, message)
		}
		status, message := call(after, "-check", path)
		if status != 1 {
			t.Errorf("after: exit status %d, want 1", status)
		}
		wantParts(t, message, path, "line 6", `"}"`, `"  team: string | null;"`, `run "make gen"`)
		if drift, ok := errors.AsType[*driftError](check(path, after)); !ok || drift.line != 6 {
			t.Errorf("drift = %+v, want one at line 6", drift)
		}
		wantOnlyFile(t, path, committed)
	})
	t.Run("should_fail_gen_check_when_the_file_is_missing", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "api.ts")
		if status, message := call(smallContract(), "-check", path); status != 1 || !strings.Contains(message, path) {
			t.Errorf("exit status %d, message %q, want 1 and one that names %s", status, message, path)
		}
		wantEmpty(t, dir)
	})
	t.Run("should_leave_no_temporary_file_when_the_check_ends", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "api.ts")
		writeFile(t, path, "old text\n")
		temporary := t.TempDir()
		t.Setenv("TMPDIR", temporary)
		unsupported := registryOf(reflect.TypeFor[[]Owner]())
		for _, registry := range []domain.WireRegistry{smallContract(), unsupported} {
			if err := check(path, registry); err == nil {
				t.Error("error = nil, want one")
			}
			wantEmpty(t, temporary)
		}
		wantOnlyFile(t, path, "old text\n")
	})
}

func TestDriftMessage(t *testing.T) {
	t.Run("should_name_the_first_differing_line_when_files_differ", func(t *testing.T) {
		for _, test := range []struct{ name, committed, generated, want string }{
			{"changed", "a\nb\nc\n", "a\nx\ny\n", `at line 2: the file has "b", the Go types give "x"`},
			{"file ends early", "a\n", "a\nb\n", `at line 2: the file has "", the Go types give "b"`},
			{"file goes on", "a\nb\n", "a\n", `at line 2: the file has "b", the Go types give ""`},
			{"no newline at the end", "a\nb", "a\nb\n", `at line 3: the file has no such line, the Go types give ""`},
			{"one newline too many", "a\n\n", "a\n", `at line 3: the file has "", the Go types give no such line`},
			{"other line ends", "a\r\nb\r\n", "a\nb\n", `at line 1: the file has "a\r", the Go types give "a"`},
			{"empty", "", "a\n", `at line 1: the file has "", the Go types give "a"`},
		} {
			err := compare("api.ts", []byte(test.committed), []byte(test.generated))
			if err == nil || !strings.Contains(err.Error(), "api.ts differs from the Go types "+test.want+";") {
				t.Errorf("%s: error %v, want one that holds %s", test.name, err, test.want)
			}
		}
		if err := compare("api.ts", []byte("a\nb\n"), []byte("a\nb\n")); err != nil {
			t.Errorf("equal files: %v", err)
		}
	})
}

// wantOnlyFile checks the content of a file, and that its directory holds nothing else.
func wantOnlyFile(t *testing.T, path, content string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != content {
		t.Errorf("%s holds\n%s\nwant\n%s", path, got, content)
	}
	wantNoOtherFile(t, path)
}

func wantNoOtherFile(t *testing.T, path string) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != filepath.Base(path) {
		t.Errorf("the directory holds %v, want only %s", entries, filepath.Base(path))
	}
}

func wantEmpty(t *testing.T, dir string) {
	t.Helper()
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Errorf("the directory holds %v, %v, want nothing", entries, err)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
