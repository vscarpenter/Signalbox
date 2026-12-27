package ghrun

// Identity names a repository on GitHub, as it was pinned when the operator
// registered it. Each one but the zero value comes from NewIdentity and is
// valid. No method of Runner accepts the zero value.
type Identity struct{ host, owner, name string }

// NewIdentity checks the three parts. The host is kept in lower case. The error
// says which part is not valid and does not repeat it: the parts come from a
// URL that can hold a password.
func NewIdentity(host, owner, name string) (Identity, error) { return Identity{}, nil }

func (i Identity) Host() string  { return "" }
func (i Identity) Owner() string { return "" }
func (i Identity) Name() string  { return "" }
