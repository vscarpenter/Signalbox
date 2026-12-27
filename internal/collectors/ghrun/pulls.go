package ghrun

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/vscarpenter/Signalbox/internal/gitparse"
)

// The members that each command asks for. All of them have to be in the answer.
const (
	openFields = "number,url,headRefName,headRefOid,headRepositoryOwner,isCrossRepository,isDraft,author,createdAt," +
		"statusCheckRollup"
	mergedFields = "number,url,headRefName,headRefOid,headRepositoryOwner,isCrossRepository,isDraft,author,createdAt," +
		"updatedAt,mergedAt,mergedBy"
	detailFields = "number,url,state,isDraft,headRefName,headRefOid,headRepositoryOwner,isCrossRepository,author," +
		"createdAt,mergedAt,mergedBy,closedAt,statusCheckRollup"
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

// validate refuses what cannot be a pull request.
func (p PullRequest) validate() error {
	switch {
	case p.Number <= 0:
		return errors.New("a number of a pull request is not positive")
	case p.HeadBranch == "":
		return errors.New("a pull request has no branch")
	case !gitparse.ValidObjectID(p.HeadCommit):
		return errors.New("a pull request has no valid head commit")
	case p.CreatedAt.IsZero():
		return errors.New("a pull request has no creation time")
	}
	return nil
}

// Account is a person, an organization or an app. An app has a login such as
// "app/name".
type Account struct {
	Login Login `json:"login"`
}

// OpenPullRequest is an entry of the open list.
type OpenPullRequest struct {
	PullRequest
	// Checks has at most 100 entries, because gh asks GitHub for no more. A list
	// of 100 can be a cut one, and nothing else says so.
	Checks []Check `json:"statusCheckRollup"`
}

// MergedPullRequest is an entry of the merged list, which asks for no checks.
type MergedPullRequest struct {
	PullRequest
	UpdatedAt time.Time `json:"updatedAt"`
	MergedAt  time.Time `json:"mergedAt"`
	MergedBy  Account   `json:"mergedBy"`
}

func (p MergedPullRequest) validate() error {
	if p.UpdatedAt.IsZero() || p.MergedAt.IsZero() {
		return errors.New("a merged pull request has no time of its merge or update")
	}
	return p.PullRequest.validate()
}

// PullRequestDetail is a pull request that was read by its number.
type PullRequestDetail struct {
	PullRequest
	State    PullRequestState `json:"state"`
	MergedAt time.Time        `json:"mergedAt"` // zero unless it was merged
	MergedBy Account          `json:"mergedBy"`
	ClosedAt time.Time        `json:"closedAt"` // zero while it is open
	// Checks can be a cut list, as in OpenPullRequest.
	Checks []Check `json:"statusCheckRollup"`
}

// PullRequestState is a state as GitHub names it.
type PullRequestState string

const (
	PullRequestOpen   PullRequestState = "OPEN"
	PullRequestClosed PullRequestState = "CLOSED" // without a merge
	PullRequestMerged PullRequestState = "MERGED"
)

func (p PullRequestDetail) validate() error {
	switch p.State {
	case PullRequestOpen, PullRequestClosed, PullRequestMerged:
	default:
		return errors.New("a pull request has an unknown state")
	}
	if merged := p.State == PullRequestMerged; merged == p.MergedAt.IsZero() {
		return errors.New("the state of a pull request does not match its merge time")
	}
	return p.PullRequest.validate()
}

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

// checkStates are the members of each kind of check that say how it stands. All
// of them have to be in the answer: without one the check would read as unknown
// for ever, and nobody would see that the name of the member is wrong.
var checkStates = map[CheckKind][]string{
	CheckRun:     {"status", "conclusion", "startedAt"},
	CommitStatus: {"state"},
}

// UnmarshalJSON reads both kinds of check. Another kind, or a check without a
// name, is an error, because a check that is left out could be a failed one.
func (c *Check) UnmarshalJSON(data []byte) error {
	var found struct {
		Kind        CheckKind `json:"__typename"`
		Name        string    `json:"name"`
		Context     string    `json:"context"`
		Workflow    string    `json:"workflowName"`
		Status      string    `json:"status"`
		Conclusion  string    `json:"conclusion"`
		State       string    `json:"state"`
		DetailsURL  string    `json:"detailsUrl"`
		TargetURL   string    `json:"targetUrl"`
		StartedAt   time.Time `json:"startedAt"`
		CompletedAt time.Time `json:"completedAt"`
	}
	if err := json.Unmarshal(data, &found); err != nil {
		return err
	}
	name := found.Kind.nameOf(found.Name, found.Context)
	if name == "" {
		return errors.New("a check has an unknown kind or no name")
	}
	if err := decodeObject(data, &found, checkStates[found.Kind]...); err != nil {
		return err
	}
	*c = Check{Kind: found.Kind, Name: name, StartedAt: found.StartedAt}
	if found.Kind == CommitStatus {
		c.State, c.URL = found.State, found.TargetURL
		return nil
	}
	c.Workflow, c.Status, c.Conclusion = found.Workflow, found.Status, found.Conclusion
	c.URL, c.CompletedAt = found.DetailsURL, found.CompletedAt
	return nil
}

// nameOf picks the member that names a check of this kind. It returns "" for an
// unknown kind.
func (k CheckKind) nameOf(name, context string) string {
	switch k {
	case CheckRun:
		return name
	case CommitStatus:
		return context
	}
	return ""
}

// flag names the repository to gh pr.
func (i Identity) flag() string { return "--repo=" + i.host + "/" + i.owner + "/" + i.name }

// OpenPullRequests lists the open pull requests of repo, at most OpenListLimit.
func (r *Runner) OpenPullRequests(ctx context.Context, repo Identity) (list []OpenPullRequest, err error) {
	args := []string{"pr", "list", repo.flag(), "--state=open",
		"--limit=" + strconv.Itoa(r.options.OpenListLimit), "--json=" + openFields}
	err = r.call(ctx, "pr list", repo, args, func(answer []byte, exitCode int) error {
		found, err := decodeList[OpenPullRequest](answer, openFields)
		if err != nil {
			return err
		}
		// One without checks is not left out, because that would say that it is closed.
		unchecked := func(p OpenPullRequest) bool { return len(p.Checks) == 0 }
		if exitCode != 0 && (len(found) == 0 || slices.ContainsFunc(found, unchecked)) {
			return errNothing
		}
		list = found
		return nil
	})
	return list, err
}

// MergedPullRequests lists the merged pull requests of repo, at most
// MergedListLimit. It asks for the last update first and does not check that
// GitHub did so.
func (r *Runner) MergedPullRequests(ctx context.Context, repo Identity) (list []MergedPullRequest, err error) {
	args := []string{"pr", "list", repo.flag(), "--state=merged", "--search=sort:updated-desc",
		"--limit=" + strconv.Itoa(r.options.MergedListLimit), "--json=" + mergedFields}
	err = r.call(ctx, "pr list", repo, args, func(answer []byte, exitCode int) error {
		found, err := decodeList[MergedPullRequest](answer, mergedFields)
		if err != nil {
			return err
		}
		// A list below its limit says that there is no other merge.
		if exitCode != 0 && len(found) < r.options.MergedListLimit {
			return errNothing
		}
		list = found
		return nil
	})
	return list, err
}

// PullRequest reads the pull request of repo with this number.
func (r *Runner) PullRequest(ctx context.Context, repo Identity, number int) (PullRequestDetail, error) {
	const method = "pr view"
	if number <= 0 {
		return PullRequestDetail{}, &Error{Method: method, Kind: KindRefused, cause: errNumber}
	}
	args := []string{"pr", "view", strconv.Itoa(number), repo.flag(), "--json=" + detailFields}
	var pull PullRequestDetail
	err := r.call(ctx, method, repo, args, func(answer []byte, exitCode int) (err error) {
		pull, err = decodePull[PullRequestDetail](answer, detailFields)
		switch {
		case err != nil:
			return err
		case pull.Number != number:
			return errors.New("the answer is about another pull request")
		case exitCode != 0 && len(pull.Checks) == 0:
			return errNothing
		}
		return nil
	})
	if err != nil {
		return PullRequestDetail{}, err
	}
	return pull, nil
}

var errNumber = errors.New("the number of a pull request has to be positive")

// errNothing refuses an answer that says that something is not there, from a gh
// that ended with a failure: it may not have been able to look. The caller sees
// the exit code in place of this text.
var errNothing = errors.New("gh failed, so nobody knows that there is no more")

// decodeList reads a list of pull requests. One that is not valid makes the
// whole list unreadable: a list that lacks it would say that it is closed.
func decodeList[T interface{ validate() error }](answer []byte, fields string) ([]T, error) {
	var items []jsontext.Value
	if err := decode(answer, &items); err != nil {
		return nil, err
	}
	if items == nil {
		return nil, errors.New("there is no list")
	}
	list := make([]T, len(items))
	for i, item := range items {
		var err error
		if list[i], err = decodePull[T](item, fields); err != nil {
			return nil, err
		}
	}
	return list, nil
}

func decodePull[T interface{ validate() error }](data []byte, fields string) (T, error) {
	var pull T
	if err := decodeObject(data, &pull, strings.Split(fields, ",")...); err != nil {
		return pull, err
	}
	return pull, pull.validate()
}
