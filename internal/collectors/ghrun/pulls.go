package ghrun

import (
	"context"
	"time"
)

// PullRequest is what each answer says about a pull request. The texts are as
// GitHub sent them: whoever stores, logs or shows one applies section 9 of
// tasks/collectors/spec.md first. That includes the link, which can lead
// anywhere.
type PullRequest struct {
	Number          int       `json:"number"`
	URL             string    `json:"url"`
	HeadBranch      string    `json:"headRefName"`
	HeadCommit      string    `json:"headRefOid"` // a full object id
	HeadOwner       Account   `json:"headRepositoryOwner"`
	CrossRepository bool      `json:"isCrossRepository"` // it comes from a fork
	Draft           bool      `json:"isDraft"`
	Author          Account   `json:"author"`
	CreatedAt       time.Time `json:"createdAt"`
}

// Account is a person, an organization or an app. An app has a login such as
// "app/name".
type Account struct {
	Login Login `json:"login"`
}

// OpenPullRequest is an entry of the open list.
type OpenPullRequest struct {
	PullRequest
	Checks []Check `json:"statusCheckRollup"`
}

// MergedPullRequest is an entry of the merged list, which asks for no checks.
type MergedPullRequest struct {
	PullRequest
	UpdatedAt time.Time `json:"updatedAt"`
	MergedAt  time.Time `json:"mergedAt"`
	MergedBy  Account   `json:"mergedBy"`
}

// PullRequestDetail is a pull request that was read by its number.
type PullRequestDetail struct {
	PullRequest
	State    PullRequestState `json:"state"`
	MergedAt time.Time        `json:"mergedAt"` // zero unless it was merged
	MergedBy Account          `json:"mergedBy"`
	ClosedAt time.Time        `json:"closedAt"` // zero while it is open
	Checks   []Check          `json:"statusCheckRollup"`
}

// PullRequestState is a state as GitHub names it.
type PullRequestState string

const (
	PullRequestOpen   PullRequestState = "OPEN"
	PullRequestClosed PullRequestState = "CLOSED" // without a merge
	PullRequestMerged PullRequestState = "MERGED"
)

// Check is a run of a check, or a commit status, which a service outside of
// GitHub sets. What its states mean is not decided here.
type Check struct {
	Kind       CheckKind
	Name       string // the context of a commit status
	Workflow   string // of a check run, if it has one
	Status     string // of a check run, such as "COMPLETED"
	Conclusion string // of a check run, empty until it is completed
	State      string // of a commit status, such as "PENDING"
	URL        string
	StartedAt  time.Time
	// CompletedAt is zero for a check run that goes on and for a commit status.
	CompletedAt time.Time
}

// CheckKind is the name that GitHub gives to a type of check.
type CheckKind string

const (
	CheckRun     CheckKind = "CheckRun"
	CommitStatus CheckKind = "StatusContext"
)

// OpenPullRequests lists the open pull requests of repo, at most OpenListLimit.
func (r *Runner) OpenPullRequests(ctx context.Context, repo Identity) ([]OpenPullRequest, error) {
	return nil, nil
}

// MergedPullRequests lists the merged pull requests of repo, at most
// MergedListLimit. It asks for the last update first and does not check that
// GitHub did so.
func (r *Runner) MergedPullRequests(ctx context.Context, repo Identity) ([]MergedPullRequest, error) {
	return nil, nil
}

// PullRequest reads the pull request of repo with this number.
func (r *Runner) PullRequest(ctx context.Context, repo Identity, number int) (PullRequestDetail, error) {
	return PullRequestDetail{}, nil
}
