package ghrun

import (
	"context"
	"time"
)

// State says whether GitHub can be asked through gh.
type State string

const (
	StateAbsent          State = "absent" // gh is not installed
	StateUnauthenticated State = "unauthenticated"
	StateReady           State = "ready"
)

// Status is the answer of a probe.
type Status struct {
	State State
	Login Login // the active account, when the state is ready
}

// Login is the name of an account on GitHub. It is empty when GitHub names
// none, and has at most 100 characters and no control or direction character.
type Login string

// Probe looks gh up on the PATH and asks it for the active login on the host of
// repo. The gh that it finds serves all calls until the next probe.
//
// An error means that the probe has no answer, which is not the same as
// StateUnauthenticated. A gh that is too old to know a flag gives one of
// KindFailed.
func (r *Runner) Probe(ctx context.Context, repo Identity) (Status, error) { return Status{}, nil }

// Budget is what is left of the rate limit that the lists and queries count
// against.
type Budget struct {
	Limit, Remaining int // in points
	Reset            time.Time
}

// Budget asks for the rate budget of the active login on the host of repo.
func (r *Runner) Budget(ctx context.Context, repo Identity) (Budget, error) { return Budget{}, nil }
