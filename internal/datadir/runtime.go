package datadir

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/vscarpenter/Signalbox/internal/buildinfo"
	"github.com/vscarpenter/Signalbox/internal/private"
)

const (
	runtimeName = "runtime.json"
	// temporaryName is the runtime file while it is written.
	temporaryName = runtimeName + ".tmp"
	// maxRuntimeSize is as much as ReadRuntime reads. A daemon writes far less.
	maxRuntimeSize = 16 << 10

	// timeLayout is the timestamp form of the wire contract, for a time in UTC.
	timeLayout = "2006-01-02T15:04:05.000Z"
)

// ErrNoRuntimeFile is what ReadRuntime returns when it finds no usable file.
var ErrNoRuntimeFile = errors.New("no runtime file")

// ErrBadAddress is the error for an address that is not host:port.
var ErrBadAddress = errors.New("is not host:port with a port from 1 to 65535")

// Runtime is the content of the runtime file. It says how to reach the daemon
// that wrote it, and not that this daemon still runs.
type Runtime struct {
	PID       int    `json:"pid"`       // for a person who looks at the file: no code decides by it
	Address   string `json:"address"`   // host and port of the listener, without a scheme
	StartedAt string `json:"startedAt"` // in the timestamp form of the wire contract
	Version   string `json:"version"`
}

// WriteRuntime tells other commands that the daemon listens on address, which
// has the port that was bound. A reader sees the whole file or none. The error
// is an ErrBadAddress for an address that is not host:port.
func (d *Dir) WriteRuntime(address string) error {
	if err := d.checkHeld(); err != nil {
		return err
	}
	if err := checkAddress("the address of the daemon", address); err != nil {
		return err
	}
	temporary := filepath.Join(d.path, temporaryName)
	content, err := json.Marshal(Runtime{
		PID:       os.Getpid(),
		Address:   address,
		StartedAt: d.startedAt.UTC().Format(timeLayout),
		Version:   buildinfo.Version,
	})
	if err == nil {
		err = writeNew(temporary, append(content, '\n'))
	}
	if err == nil {
		err = os.Rename(temporary, filepath.Join(d.path, runtimeName))
	}
	if err != nil {
		return fmt.Errorf("write the runtime file: %w", errors.Join(err, removeIfPresent(temporary)))
	}
	return nil
}

// RemoveRuntime removes the runtime file. Without one it does nothing, so a
// start that failed half way can call it as well.
func (d *Dir) RemoveRuntime() error {
	if err := d.checkHeld(); err != nil {
		return err
	}
	return errors.Join(
		removeIfPresent(filepath.Join(d.path, runtimeName)),
		removeIfPresent(filepath.Join(d.path, temporaryName)),
	)
}

// checkHeld returns an error after Close. The runtime file can then belong to
// another daemon.
func (d *Dir) checkHeld() error {
	if _, err := d.lock.Stat(); err != nil {
		return fmt.Errorf("the data directory is not held: %w", err)
	}
	return nil
}

// ReadRuntime reads the runtime file in the data directory dir. Every error is
// an ErrNoRuntimeFile: a file that is missing, unreadable or malformed means the
// same to the caller.
//
// A crash leaves the file behind, so only a connection to the address shows that
// a daemon runs. ReadRuntime itself never waits for another program.
func ReadRuntime(dir string) (Runtime, error) {
	var found Runtime
	content, err := readStart(filepath.Join(dir, runtimeName))
	if err == nil {
		err = json.Unmarshal(content, &found)
	}
	if err == nil {
		err = checkAddress("its address", found.Address)
	}
	if err == nil {
		_, err = time.Parse(timeLayout, found.StartedAt)
	}
	if err != nil {
		return Runtime{}, fmt.Errorf("%w: %w", ErrNoRuntimeFile, err)
	}
	return found, nil
}

// readStart returns the first maxRuntimeSize bytes of a regular file. A larger
// object is cut off there, so it counts as malformed.
func readStart(name string) ([]byte, error) {
	// Without O_NONBLOCK the open of a named pipe waits for a program that writes.
	file, err := os.OpenFile(name, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", name)
	}
	return io.ReadAll(io.LimitReader(file, maxRuntimeSize))
}

func checkAddress(name, address string) error {
	host, port, err := net.SplitHostPort(address)
	number, portErr := strconv.ParseUint(port, 10, 16)
	if err != nil || host == "" || portErr != nil || number == 0 {
		return fmt.Errorf("%s %q %w", name, address, ErrBadAddress)
	}
	return nil
}

// writeNew creates a file that only its owner can read, from the first byte on.
func writeNew(name string, content []byte) error {
	file, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, private.FileMode)
	if err != nil {
		return err
	}
	_, err = file.Write(content)
	return errors.Join(err, file.Close())
}

func removeIfPresent(name string) error {
	err := os.Remove(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}
