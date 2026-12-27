package ghrun

import (
	"context"
	"time"
)

// RequiredAnswer is the answer of RequiredChecks.
type RequiredAnswer struct {
	// RetryAfter is how long GitHub asks to wait before the next call, or 0. It
	// is set beside an error too.
	RetryAfter time.Duration
	// Pulls has an entry for each pull request, by number, that GitHub answered
	// for in full. One that it does not find, or that has more than 100 checks,
	// is missing here, and then nobody knows what it requires.
	Pulls map[int]RequiredChecks
}

// RequiredChecks says for the checks of one pull request whether GitHub
// requires them. A required check that did not report may not be among them.
type RequiredChecks struct {
	HeadCommit string // a full object id
	Checks     []RequiredCheck
}

// RequiredCheck is a check by its name, as GitHub sent it.
type RequiredCheck struct {
	Name     string
	Required bool
}

// RequiredChecks asks which checks of these pull requests of repo are required,
// for at most RequiredQueryPulls in one call.
func (r *Runner) RequiredChecks(ctx context.Context, repo Identity, numbers []int) (RequiredAnswer, error) {
	return RequiredAnswer{}, nil
}

// requiredQuery is the query for a number of pull requests. Their numbers, the
// owner and the name travel as variables.
func requiredQuery(pulls int) string { return "" }
