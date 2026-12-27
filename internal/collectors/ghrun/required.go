package ghrun

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"net/textproto"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/vscarpenter/Signalbox/internal/gitparse"
)

// RequiredAnswer is the answer of RequiredChecks.
type RequiredAnswer struct {
	// RetryAfter is how long GitHub asks to wait before the next call, or 0. It
	// is set beside an error too.
	RetryAfter time.Duration
	// Pulls has an entry for each pull request, by number, that GitHub answered
	// for in full. One that it does not find, that has no commit, or that has more
	// than 100 checks, is missing here, and then nobody knows what it requires.
	// So is one without checks when gh ended with a failure, when the status is
	// not 200, or when the answer holds an error, about whatever it is: GitHub
	// says null for checks that it could not read, too.
	Pulls map[int]RequiredChecks
}

// RequiredChecks says for the checks of one pull request whether GitHub
// requires them. A required check that did not report may not be among them, so
// an empty list says that no check has reported, and not that none ever has to.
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
	const method = "api graphql"
	refuse := func(cause error) (RequiredAnswer, error) {
		return RequiredAnswer{}, &Error{Method: method, Kind: KindRefused, cause: cause}
	}
	switch {
	case len(numbers) == 0 || len(numbers) > r.options.RequiredQueryPulls:
		return refuse(errors.New("there are no pull requests or too many for one query"))
	case slices.Min(numbers) <= 0:
		return refuse(errNumber)
	}
	args := []string{"api", "graphql", "--hostname=" + repo.host, "--include",
		"--raw-field=query=" + requiredQuery(len(numbers)),
		"--raw-field=owner=" + repo.owner, "--raw-field=name=" + repo.name}
	for i, number := range numbers {
		args = append(args, fmt.Sprintf("--field=pr%d=%d", i, number))
	}

	var answer RequiredAnswer
	err := r.call(ctx, method, repo, args, func(output []byte, exitCode int) error {
		ok, header, body, err := splitHeader(output)
		if err != nil {
			return err
		}
		answer.RetryAfter = seconds(header.Get("Retry-After"))
		answer.Pulls, err = requiredPulls(body, numbers, exitCode == 0 && ok)
		return err
	})
	return answer, err
}

// requiredQuery is the query for a number of pull requests. Their numbers, the
// owner and the name travel as variables.
func requiredQuery(pulls int) string {
	var variables, aliases strings.Builder
	for i := range pulls {
		fmt.Fprintf(&variables, ", $pr%d: Int!", i)
		fmt.Fprintf(&aliases, requiredPullQuery, i)
	}
	return "query($owner: String!, $name: String!" + variables.String() + ") {\n" +
		"  repository(owner: $owner, name: $name) {" + aliases.String() + "\n  }\n}"
}

const requiredPullQuery = `
    p%[1]d: pullRequest(number: $pr%[1]d) {
      headRefOid
      commits(last: 1) { nodes { commit { statusCheckRollup { contexts(first: 100) {
        pageInfo { hasNextPage }
        nodes {
          __typename
          ... on CheckRun { name isRequired(pullRequestNumber: $pr%[1]d) }
          ... on StatusContext { context isRequired(pullRequestNumber: $pr%[1]d) }
        }
      } } } } }
    }`

// splitHeader takes apart what "gh api --include" prints: a status line, the
// headers, an empty line and the body. ok says that the status is 200.
func splitHeader(output []byte) (ok bool, header textproto.MIMEHeader, body []byte, err error) {
	rest := bufio.NewReader(bytes.NewReader(output))
	reader := textproto.NewReader(rest)
	line, err := reader.ReadLine()
	if err != nil {
		return false, nil, nil, errors.New("there is no answer")
	}
	words := strings.Fields(line) // as in "HTTP/2.0 200 OK"
	ok = len(words) > 1 && strings.HasPrefix(line, "HTTP/") && words[1] == "200"
	header, err = reader.ReadMIMEHeader()
	if err != nil {
		return false, nil, nil, errors.New("the headers cannot be read") // the message of textproto quotes them
	}
	body, err = io.ReadAll(rest)
	return ok, header, body, err
}

// seconds reads a header with a whole number of seconds. It returns 0 for
// anything else, such as the date that the header can also hold.
func seconds(value string) time.Duration {
	count, err := strconv.ParseUint(value, 10, 31)
	if err != nil {
		return 0
	}
	return time.Duration(count) * time.Second
}

// requiredPulls reads the body of an answer to requiredQuery. succeeded says that
// neither gh nor the status told of a failure.
func requiredPulls(body []byte, numbers []int, succeeded bool) (map[int]RequiredChecks, error) {
	var answer struct {
		Data struct {
			Repository map[string]jsontext.Value `json:"repository"`
		} `json:"data"`
		Errors []jsontext.Value `json:"errors"`
	}
	if err := decode(body, &answer); err != nil {
		return nil, err
	}
	// Without this nobody knows whether "no check" means that GitHub has none. The
	// path in an error is not looked at, because nothing vouches for it.
	complete := succeeded && len(answer.Errors) == 0
	pulls := make(map[int]RequiredChecks, len(numbers))
	for i, number := range numbers {
		value, ok := answer.Data.Repository[fmt.Sprintf("p%d", i)]
		if !ok {
			return nil, errors.New("a pull request is missing")
		}
		if isNull(value) {
			continue
		}
		pull, whole, err := requiredPull(value)
		if err != nil {
			return nil, err
		}
		if whole && (complete || len(pull.Checks) > 0) {
			pulls[number] = pull
		}
	}
	return pulls, nil
}

// requiredPull reads the answer for one pull request. It reports false when
// there are more checks than the answer has, or no commit whose checks it has.
func requiredPull(data []byte) (pull RequiredChecks, whole bool, err error) {
	var found struct {
		HeadCommit string `json:"headRefOid"`
		Commits    struct {
			Nodes []struct {
				Commit struct {
					Rollup jsontext.Value `json:"statusCheckRollup"`
				} `json:"commit"`
			} `json:"nodes"`
		} `json:"commits"`
	}
	if err := decode(data, &found); err != nil {
		return RequiredChecks{}, false, err
	}
	if !gitparse.ValidObjectID(found.HeadCommit) || found.Commits.Nodes == nil {
		return RequiredChecks{}, false, errors.New("a pull request has no valid head commit or no list of commits")
	}
	if len(found.Commits.Nodes) > 1 {
		return RequiredChecks{}, false, errors.New("a pull request has more commits than were asked for")
	}
	pull.HeadCommit = found.HeadCommit
	if len(found.Commits.Nodes) == 0 {
		return pull, false, nil // the head commit can have checks all the same
	}
	rollup := found.Commits.Nodes[0].Commit.Rollup
	if isNull(rollup) { // one that is missing is not null, and no JSON either
		return pull, true, nil
	}
	pull.Checks, whole, err = requiredContexts(rollup)
	return pull, whole, err
}

func requiredContexts(rollup []byte) (checks []RequiredCheck, whole bool, err error) {
	var found struct {
		Contexts struct {
			PageInfo struct {
				HasNextPage *bool `json:"hasNextPage"`
			} `json:"pageInfo"`
			Nodes []struct {
				Kind     CheckKind `json:"__typename"`
				Name     string    `json:"name"`
				Context  string    `json:"context"`
				Required *bool     `json:"isRequired"`
			} `json:"nodes"`
		} `json:"contexts"`
	}
	if err := decode(rollup, &found); err != nil {
		return nil, false, err
	}
	more, nodes := found.Contexts.PageInfo.HasNextPage, found.Contexts.Nodes
	if more == nil || nodes == nil {
		return nil, false, errors.New("the checks of a commit are missing")
	}
	for _, node := range nodes {
		name := node.Kind.nameOf(node.Name, node.Context)
		if name == "" || node.Required == nil {
			return nil, false, errors.New("a check has an unknown kind, no name or no flag")
		}
		checks = append(checks, RequiredCheck{Name: name, Required: *node.Required})
	}
	return checks, !*more, nil
}
