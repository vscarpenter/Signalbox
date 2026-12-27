package ghrun

import (
	"errors"
	"regexp"
	"strings"
)

// The forms of section 4.1 of tasks/collectors/spec.md with the caps of its
// section 9. None has a character that means something in a URL, a path or an
// argument of gh.
var (
	hostForm = regexp.MustCompile(`^` + hostLabel + `(\.` + hostLabel + `)*$`)
	nameForm = regexp.MustCompile(`^[A-Za-z0-9._][A-Za-z0-9._-]{0,99}$`)
)

const (
	hostLabel     = `[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?`
	maxHostLength = 253
)

// Identity names a repository on GitHub, as it was pinned when the operator
// registered it. Each one but the zero value comes from NewIdentity and is
// valid. No method of Runner accepts the zero value.
type Identity struct{ host, owner, name string }

// NewIdentity checks the three parts. The host is kept in lower case. The error
// says which part is not valid and does not repeat it: the parts come from a
// URL that can hold a password.
func NewIdentity(host, owner, name string) (Identity, error) {
	switch {
	case len(host) > maxHostLength || !hostForm.MatchString(host):
		return Identity{}, errors.New("ghrun: the host of the repository is not valid")
	case !validName(owner):
		return Identity{}, errors.New("ghrun: the owner of the repository is not valid")
	case !validName(name):
		return Identity{}, errors.New("ghrun: the name of the repository is not valid")
	}
	// Lowered only after the check: a letter outside ASCII, such as the Kelvin
	// sign, can become one inside it.
	return Identity{host: strings.ToLower(host), owner: owner, name: name}, nil
}

func validName(name string) bool { return nameForm.MatchString(name) && name != "." && name != ".." }

// flag names the repository to a command of gh.
func (i Identity) flag() string { return "--repo=" + i.host + "/" + i.owner + "/" + i.name }

func (i Identity) Host() string  { return i.host }
func (i Identity) Owner() string { return i.owner }
func (i Identity) Name() string  { return i.name }
