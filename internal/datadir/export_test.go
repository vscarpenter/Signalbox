package datadir

// The tests are in package datadir_test, because homeguard imports this package.
// These are the two functions that take as a parameter what the exported ones
// read from the system.
var (
	OpenAs             = open
	ResolveAddressFrom = resolveAddress
)
