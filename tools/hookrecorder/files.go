package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// sidecar describes one call. It holds the names of environment variables and
// no value, except that of AI_AGENT.
type sidecar struct {
	Arguments       []string `json:"arguments"`
	Event           string   `json:"event"`
	EventSource     string   `json:"event_source"`  // "payload", "argument" or "none"
	ExitCode        int      `json:"exit_code"`     // the planned exit status
	Reply           string   `json:"reply"`         // "used", or why there was none
	PayloadBytes    int64    `json:"payload_bytes"` // as received, before any cut
	Truncated       bool     `json:"truncated"`     // the recording stops at maxPayload
	ClaudeVariables []string `json:"claude_variables"`
	AIAgent         aiAgent  `json:"ai_agent"`
}

// aiAgent is the variable AI_AGENT, which may carry the version of Claude
// Code. That is why its value is recorded.
type aiAgent struct {
	Set   bool   `json:"set"`
	Value string `json:"value"`
}

var (
	errNoRecordDir = errors.New("SIGNALBOX_RECORD_DIR is not set")
	errRefusedDir  = errors.New("not a directory outside every git work tree")
)

// recordDir returns the directory called name with its symbolic links
// resolved. It refuses one inside a git work tree.
func recordDir(name string) (string, error) {
	if name == "" {
		return "", errNoRecordDir
	}
	absolute, err := filepath.Abs(name)
	if err != nil {
		return "", err
	}
	dir, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return "", err
	}
	for level := dir; ; level = filepath.Dir(level) {
		// Any answer but "does not exist" refuses the directory, so a name
		// that is a file is refused here too.
		if _, err := os.Lstat(filepath.Join(level, ".git")); !errors.Is(err, fs.ErrNotExist) {
			return "", errRefusedDir
		}
		if level == filepath.Dir(level) {
			return dir, nil
		}
	}
}

// save writes the payload and its sidecar under the first number that is
// free, so that recorders of the same instant do not overwrite each other.
func save(dir string, at time.Time, payload []byte, meta sidecar) error {
	description, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	for n := 1; ; n++ {
		stem := filepath.Join(dir, fileStem(at, meta.Event, n))
		err := writeNew(stem+".json", payload)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return err
		}
		return writeNew(stem+".meta.json", append(description, '\n'))
	}
}

// fileStem returns the name that the two files of a call share. Of the event
// it keeps the ASCII letters and digits, "_" and "-", so that no event name
// can lead out of the directory.
func fileStem(at time.Time, event string, n int) string {
	const maxEvent = 64
	safe := strings.Map(func(r rune) rune {
		switch {
		case 'a' <= r && r <= 'z', 'A' <= r && r <= 'Z', '0' <= r && r <= '9', r == '_', r == '-':
			return r
		}
		return -1
	}, event)
	if safe == "" {
		safe = unknownEvent
	}
	stamp := at.UTC().Format("20060102T150405.000000Z")
	return fmt.Sprintf("%s-%s-%d", stamp, safe[:min(len(safe), maxEvent)], n)
}

// writeNew creates a file that must not exist yet, with mode 0600 whatever
// the umask is.
func writeNew(name string, data []byte) error {
	file, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	return fill(file, data)
}

// newFile is what fill needs of an os.File, so that a test can make each step
// fail.
type newFile interface {
	io.WriteCloser
	Chmod(mode fs.FileMode) error
}

// fill writes data to a file and closes it. A file whose mode cannot be set
// stays empty, because other people could perhaps read it.
func fill(file newFile, data []byte) error {
	err := file.Chmod(0o600)
	if err == nil {
		_, err = file.Write(data)
	}
	return errors.Join(err, file.Close())
}
