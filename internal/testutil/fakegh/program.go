package fakegh

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/vscarpenter/Signalbox/internal/clock"
)

// tokenVariables are those from which gh would take a credential.
var tokenVariables = []string{"GH_TOKEN", "GITHUB_TOKEN", "GH_ENTERPRISE_TOKEN", "GITHUB_ENTERPRISE_TOKEN"}

// refusedExit is the exit code of a refused call. The real gh does not use it.
const refusedExit = 96

// hangTime ends a fake that hangs and that nobody killed.
const hangTime = time.Minute

// init makes a test binary that is started under the name gh act as the fake. A
// call in the TestMain of each package would do as well, but a package that
// forgot it would run all its tests again for each call of gh.
func init() {
	if filepath.Base(os.Args[0]) == programName {
		// Not os.Exit: with the race detector it can wait for a second first.
		syscall.Exit(program(rootOf(os.Args[0]), os.Args[1:]))
	}
}

// rootOf returns the directory of the Fake whose program has this path.
func rootOf(path string) string { return filepath.Dir(filepath.Dir(path)) }

// program records the call, answers it and returns the exit code.
func program(root string, args []string) int {
	call := Call{Args: args, Variables: variableNames(), Refused: brokenRule(args)}
	answer, err := answerFor(root, args)
	if call.Refused == "" && err != nil {
		call.Refused = err.Error()
	}
	call.Dir, _ = os.Getwd()
	if err := record(root, call); err != nil {
		call.Refused = err.Error()
	}
	if call.Refused != "" {
		fmt.Fprintln(os.Stderr, "fakegh:", call.Refused)
		return refusedExit
	}
	if answer.Hangs {
		<-clock.System().After(hangTime)
	}
	fmt.Fprint(os.Stdout, answer.Stdout)
	fmt.Fprint(os.Stderr, answer.Stderr)
	return answer.ExitCode
}

func variableNames() []string {
	var names []string
	for _, variable := range os.Environ() {
		name, _, _ := strings.Cut(variable, "=")
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

// brokenRule returns the rule of section 6.1 of tasks/collectors/spec.md that a
// call with these arguments breaks, or "".
func brokenRule(args []string) string {
	has := func(prefixes ...string) bool {
		return slices.ContainsFunc(args, func(arg string) bool {
			return slices.ContainsFunc(prefixes, func(prefix string) bool { return strings.HasPrefix(arg, prefix) })
		})
	}
	for _, name := range tokenVariables {
		if _, set := os.LookupEnv(name); set {
			return "the environment has " + name
		}
	}
	command := append(slices.Clone(args), "")[0]
	switch {
	case command == "pr" && !has("--repo=", "-R"):
		return "gh pr without --repo=, or -R for short"
	case (command == "api" || command == "auth") && !has("--hostname="):
		return "gh " + command + " without --hostname="
	case command == "api" && has("--repo=", "-R"):
		return "gh api does not know -R"
	}
	return ""
}

// scripted is an answer with the words that a call has to have.
type scripted struct {
	Words  []string
	Answer Answer
}

// answerFor returns the last answer that fits, first from those that the test
// set and then from those of a healthy gh.
func answerFor(root string, args []string) (Answer, error) {
	set, err := readAnswers(root)
	if err != nil {
		return Answer{}, err
	}
	for _, candidate := range slices.Backward(append(healthy(args), set...)) {
		if !slices.ContainsFunc(candidate.Words, func(word string) bool { return !slices.Contains(args, word) }) {
			return candidate.Answer, nil
		}
	}
	return Answer{}, fmt.Errorf("no answer for %q", args)
}

// healthy has an answer to each command of section 6.3 of
// tasks/collectors/spec.md. The one about the login names the host asked for.
func healthy(args []string) []scripted {
	host := ""
	for _, arg := range args {
		if value, found := strings.CutPrefix(arg, "--hostname="); found {
			host = value
		}
	}
	return []scripted{
		{[]string{"auth", "status"}, Answer{Stdout: AuthStatus(host, "success", Operator)}},
		{[]string{"api", "rate_limit"}, Answer{Stdout: Canned("rate_limit.json")}},
		{[]string{"pr", "list", "--state=open"}, Answer{Stdout: Canned("open_pull_requests.json")}},
		{[]string{"pr", "list", "--state=merged"}, Answer{Stdout: Canned("merged_pull_requests.json")}},
		{[]string{"pr", "view"}, Answer{Stdout: Canned("pull_request.json")}},
		{[]string{"api", "graphql"}, Answer{Stdout: WithHeaders(Canned("required_checks.json"))}},
	}
}

func answersFile(root string) string { return filepath.Join(root, "answers.json") }

func readAnswers(root string) ([]scripted, error) {
	data, err := os.ReadFile(answersFile(root))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var set []scripted
	err = json.Unmarshal(data, &set)
	return set, err
}

func callsFile(root string) string { return filepath.Join(root, "calls.jsonl") }

// record adds a line to the file of calls. One write that appends stays whole
// beside those of other processes.
func record(root string, call Call) error {
	line, err := json.Marshal(call)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(callsFile(root), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = file.Write(append(line, '\n'))
	return errors.Join(err, file.Close())
}
