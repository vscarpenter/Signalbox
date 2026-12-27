package ghrun

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/vscarpenter/Signalbox/internal/proc"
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

const maxLoginLength = 100 // characters

// UnmarshalJSON applies section 9 of tasks/collectors/spec.md.
func (l *Login) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	text = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return -1
		}
		return r
	}, text)
	if utf8.RuneCountInString(text) > maxLoginLength {
		text = ""
	}
	*l = Login(text)
	return nil
}

// Probe looks gh up on the PATH and asks it for the active login on the host of
// repo. The gh that it finds serves all calls until the next probe.
//
// An error means that the probe has no answer, which is not the same as
// StateUnauthenticated. A gh that is too old to know a flag gives one of
// KindFailed.
func (r *Runner) Probe(ctx context.Context, repo Identity) (Status, error) {
	const method = "auth status"
	path, err := r.find()
	r.path.Store(path)
	if err != nil {
		return Status{State: StateAbsent}, nil
	}

	var active account
	// Without --no-refresh gh can renew the operator's credential.
	args := []string{"auth", "status", "--active", "--no-refresh", "--hostname=" + repo.host, "--json=hosts"}
	err = r.call(ctx, method, repo, args, func(answer []byte, _ int) (err error) {
		active, err = activeAccount(answer, repo.host)
		return err
	})
	if failure, ok := errors.AsType[*proc.Error](err); ok && failure.Kind == proc.KindToolMissing {
		return Status{State: StateAbsent}, nil // it went away since find
	}
	if err != nil {
		return Status{}, err
	}
	switch active.State {
	case accountReady:
		return Status{State: StateReady, Login: active.Login}, nil
	case accountTimeout:
		return Status{}, &Error{Method: method, Kind: KindFailed, cause: context.DeadlineExceeded}
	}
	return Status{State: StateUnauthenticated}, nil
}

// account is a login that gh knows for a host.
type account struct {
	State  string `json:"state"`
	Active bool   `json:"active"`
	Login  Login  `json:"login"`
}

// The states of an account. The last two mean that the login does not work.
const (
	accountReady   = "success"
	accountTimeout = "timeout" // gh could not ask the host
	accountError   = "error"
	accountExpired = "refresh_expired"
)

// activeAccount returns the active account on host, or the zero value when gh
// has no account there.
func activeAccount(answer []byte, host string) (account, error) {
	var status struct {
		Hosts map[string]jsontext.Value `json:"hosts"`
	}
	if err := decodeObject(answer, &status, "hosts"); err != nil {
		return account{}, err
	}
	var accounts []account
	if found, ok := status.Hosts[host]; ok {
		if err := decode(found, &accounts); err != nil {
			return account{}, err
		}
		if accounts == nil {
			return account{}, errors.New("the accounts of the host are null")
		}
	}
	if len(accounts) == 0 {
		return account{}, nil
	}
	i := slices.IndexFunc(accounts, func(a account) bool { return a.Active })
	if i < 0 {
		return account{}, errors.New("no account is active")
	}
	switch accounts[i].State {
	case accountReady, accountTimeout, accountError, accountExpired:
		return accounts[i], nil
	}
	return account{}, errors.New("the account has an unknown state")
}

// Budget is what is left of the rate limit that the lists and queries count
// against.
type Budget struct {
	Limit, Remaining int // in points
	Reset            time.Time
}

// Budget asks for the rate budget of the active login on the host of repo.
func (r *Runner) Budget(ctx context.Context, repo Identity) (Budget, error) {
	var budget Budget
	args := []string{"api", "rate_limit", "--hostname=" + repo.host}
	err := r.call(ctx, "api rate_limit", repo, args, func(answer []byte, _ int) error {
		var limits struct {
			Resources struct {
				GraphQL struct {
					Limit     *int   `json:"limit"`
					Remaining *int   `json:"remaining"`
					Reset     *int64 `json:"reset"`
				} `json:"graphql"`
			} `json:"resources"`
		}
		if err := decode(answer, &limits); err != nil {
			return err
		}
		found := limits.Resources.GraphQL
		if found.Limit == nil || found.Remaining == nil || found.Reset == nil {
			return errors.New("a figure is missing")
		}
		if *found.Limit <= 0 || *found.Remaining < 0 || *found.Reset <= 0 {
			return errors.New("a figure is too small")
		}
		budget = Budget{Limit: *found.Limit, Remaining: *found.Remaining, Reset: time.Unix(*found.Reset, 0)}
		return nil
	})
	return budget, err
}
