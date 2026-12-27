package datadir

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
)

const (
	// AddressVariable is the environment variable with the address of the daemon,
	// as host:port.
	AddressVariable = "SIGNALBOX_ADDR"
	// DefaultAddress is where the daemon listens unless it is told otherwise.
	DefaultAddress = "127.0.0.1:4310"
)

// ErrBadAddress is the error for an address that is not host:port.
var ErrBadAddress = errors.New("is not host:port with a port from 1 to 65535")

// AddressSource says what supplied an address.
type AddressSource string

// The sources of an address, in the order in which ResolveAddress tries them.
const (
	SourceFlag        AddressSource = "flag"
	SourceEnvironment AddressSource = "environment"
	SourceRuntimeFile AddressSource = "runtime file"
	SourceDefault     AddressSource = "default"
)

// ResolveAddress returns the address of the daemon and what supplied it:
// flagValue, else SIGNALBOX_ADDR, else the runtime file in the data directory
// dir, else DefaultAddress. An empty value counts as not given. A flag or a
// variable that is not host:port is an ErrBadAddress, not a reason to go on.
//
// A command that must reach the daemon of dir and no other calls ReadRuntime.
func ResolveAddress(flagValue, dir string) (string, AddressSource, error) {
	return resolveAddress(flagValue, os.Getenv(AddressVariable), func() (Runtime, error) {
		return ReadRuntime(dir)
	})
}

// resolveAddress is ResolveAddress with its inputs as parameters.
func resolveAddress(flagValue, variable string, readRuntime func() (Runtime, error)) (string, AddressSource, error) {
	if flagValue != "" {
		return given(flagValue, SourceFlag, "the address flag")
	}
	if variable != "" {
		return given(variable, SourceEnvironment, AddressVariable)
	}
	if found, err := readRuntime(); err == nil {
		return found.Address, SourceRuntimeFile, nil
	}
	return DefaultAddress, SourceDefault, nil
}

// given returns an address that a person has set, if it is one. name is what the
// error calls it.
func given(address string, source AddressSource, name string) (string, AddressSource, error) {
	if err := checkAddress(name, address); err != nil {
		return "", "", err
	}
	return address, source, nil
}

func checkAddress(name, address string) error {
	host, port, err := net.SplitHostPort(address)
	number, portErr := strconv.ParseUint(port, 10, 16)
	if err != nil || host == "" || portErr != nil || number == 0 {
		return fmt.Errorf("%s %q %w", name, address, ErrBadAddress)
	}
	return nil
}
