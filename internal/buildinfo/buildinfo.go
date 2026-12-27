// Package buildinfo holds the values that a build stamps into the binary.
package buildinfo

// Version is the Signalbox version. It is "dev" unless set at link time with
//
//	-ldflags "-X github.com/vscarpenter/Signalbox/internal/buildinfo.Version=<version>"
//
// It is a variable and not a constant because the linker can only set
// variables.
var Version = "dev"
