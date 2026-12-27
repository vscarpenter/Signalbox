package fakegh

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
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

// command says what the fake takes after a command of gh.
type command struct {
	Number   bool     // one number of a pull request
	Required []string // flags that are there once
	Optional []string
	Fields   []string // what --json can name
}

// pullFields are the members that section 6.3 of tasks/collectors/spec.md asks
// for about a pull request.
var pullFields = strings.Split("number,url,state,isDraft,headRefName,headRefOid,headRepositoryOwner,isCrossRepository,"+
	"author,createdAt,updatedAt,mergedAt,mergedBy,closedAt,statusCheckRollup", ",")

// commands are those of section 6.3 of tasks/collectors/spec.md with their
// flags. The real gh knows more of both, and a call that needs one of them adds
// it here. A flag that ends in "=" has a value.
var commands = map[string]command{
	"auth status": {
		Required: []string{"--hostname=", "--no-refresh", "--json="}, Optional: []string{"--active"}, Fields: []string{"hosts"},
	},
	"api rate_limit": {Required: []string{"--hostname="}},
	"api graphql":    {Required: []string{"--hostname=", "--include"}, Optional: []string{"--raw-field=", "--field="}},
	"pr list": {
		Required: []string{"--repo=", "--json="}, Optional: []string{"--state=", "--search=", "--limit="}, Fields: pullFields,
	},
	"pr view": {Number: true, Required: []string{"--repo=", "--json="}, Fields: pullFields},
}

// refusedTexts may be in no argument. gh takes the first three from the current
// directory. A mutation writes. After "=@" comes the name of a file: gh api reads
// the value of --field= from it, which could be a mutation or a file with a token.
var refusedTexts = []string{"{owner}", "{repo}", "{branch}", "mutation", "=@"}

var numberForm = regexp.MustCompile(`^[1-9][0-9]*$`)

// brokenRule returns the rule of section 6.1 or 6.3 of
// tasks/collectors/spec.md that a call with these arguments breaks, or "".
func brokenRule(args []string) string {
	for _, name := range tokenVariables {
		if _, set := os.LookupEnv(name); set {
			return "the environment has " + name
		}
	}
	for _, text := range refusedTexts {
		if slices.ContainsFunc(args, func(arg string) bool { return strings.Contains(arg, text) }) {
			return text + " in an argument"
		}
	}
	name := strings.Join(args[:min(2, len(args))], " ")
	known, ok := commands[name]
	if !ok {
		return fmt.Sprintf("%q is no command of section 6.3", name)
	}
	flags, numbers := parse(args[2:])
	if known.Number != (len(numbers) == 1) || len(numbers) > 1 {
		return "gh " + name + " without its one number, or with a number that it does not take"
	}
	for _, flag := range slices.Sorted(maps.Keys(flags)) {
		if !slices.Contains(slices.Concat(known.Required, known.Optional), flag) ||
			strings.HasSuffix(flag, "=") && slices.Contains(flags[flag], "") {
			return fmt.Sprintf("gh %s does not take %s, or the value is missing", name, flag)
		}
	}
	for _, flag := range known.Required {
		if len(flags[flag]) != 1 {
			return fmt.Sprintf("gh %s without %s, or with more than one", name, flag)
		}
	}
	return brokenValue(flags, known.Fields)
}

// parse takes apart what comes after a command: the values of each flag, and
// the positive numbers. A word that is neither counts as a flag, which no
// command takes. The short -R counts as --repo=.
func parse(args []string) (flags map[string][]string, numbers []string) {
	flags = map[string][]string{}
	for ; len(args) > 0; args = args[1:] {
		flag, value, found := strings.Cut(args[0], "=")
		short, isShort := strings.CutPrefix(args[0], "-R")
		switch {
		case numberForm.MatchString(args[0]):
			numbers = append(numbers, args[0])
			continue
		case isShort && short == "" && len(args) > 1:
			args = args[1:]
			flag, value = "--repo=", args[0]
		case isShort:
			flag, value = "--repo=", strings.TrimPrefix(short, "=")
		case found:
			flag += "="
		}
		flags[flag] = append(flags[flag], value)
	}
	return flags, numbers
}

// brokenValue looks at the values of --repo= and --json=.
func brokenValue(flags map[string][]string, known []string) string {
	for _, repo := range flags["--repo="] {
		if parts := strings.Split(repo, "/"); len(parts) != 3 || slices.Contains(parts, "") {
			return "--repo= is not a host, an owner and a name"
		}
	}
	for _, fields := range flags["--json="] {
		for field := range strings.SplitSeq(fields, ",") {
			if !slices.Contains(known, field) {
				return fmt.Sprintf("--json= with the unknown field %q", field)
			}
		}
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
