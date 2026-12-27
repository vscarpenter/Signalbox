// Command hookrecorder records what Claude Code sends to a hook. It is a
// development aid and not part of the signalbox binary.
//
// A person registers it as the command of a hook. Each call reads one payload
// from stdin and writes two files with mode 0600 into the directory that
// SIGNALBOX_RECORD_DIR names:
//
//	<utc-time>-<event>-<n>.json       the payload, byte for byte
//	<utc-time>-<event>-<n>.meta.json  how the call was made, see sidecar
//
// The tool does nothing when the variable is unset. The directory has to
// exist, and one inside a git work tree is refused, because a raw payload can
// hold secrets. A failed recording can leave a payload, even a complete one,
// whose sidecar is missing, empty or does not parse: do not use such a payload.
//
// A payload is cut after 32 MiB. What is left is normally not valid JSON, so
// the event is the first argument, or "unknown". A cut payload gets no reply.
//
// The tool prints nothing and exits 0, whatever goes wrong: that leaves the
// call to Claude Code's own permission flow. The one exception is a prepared
// reply for the event of the payload, in the JSON file SIGNALBOX_RECORD_REPLY
// names, a regular file of at most 1 MiB. All three fields are required:
//
//	{"event": "PreToolUse", "stdout": "text", "exit_code": 2}
package main

import (
	"encoding/json"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/vscarpenter/Signalbox/internal/clock"
)

// maxPayload is how much of a payload is recorded: 32 MiB.
const maxPayload = 32 << 20

func main() {
	// Once a program has asked for SIGPIPE, a write to a stdout whose reader
	// has gone fails with an error. Otherwise it ends the process.
	signal.Notify(make(chan os.Signal, 1), syscall.SIGPIPE)

	// The argument vector can be empty, without even the program name.
	args := os.Args[min(1, len(os.Args)):]
	os.Exit(run(args, os.Environ(), os.Stdin, os.Stdout, clock.System()))
}

// run handles one hook call and returns the exit status.
func run(args []string, environ environment, stdin io.Reader, stdout io.Writer, clk clock.Clock) (code int) {
	// The Go runtime exits with 2 after a panic, and Claude Code reads 2 from
	// a hook as "block".
	defer func() {
		if recover() != nil {
			code = 0
		}
	}()
	prepared, err := record(args, environ, stdin, clk)
	if err != nil {
		return 0
	}
	if _, err := io.WriteString(stdout, prepared.stdout); err != nil {
		return 0
	}
	return prepared.exitCode
}

// record writes the two files of one call and returns the reply to give. An
// error means that nothing may be printed.
func record(args []string, environ environment, stdin io.Reader, clk clock.Clock) (reply, error) {
	dir, err := recordDir(environ.value("SIGNALBOX_RECORD_DIR"))
	if err != nil {
		return reply{}, err
	}
	started := clk.Now()
	payload, size, err := readPayload(stdin)
	if err != nil {
		return reply{}, err
	}
	truncated := size > int64(len(payload))
	event, source := eventOf(payload, args)
	prepared, note := prepareReply(environ.value(replyVariable), event, source, truncated)
	agent, agentSet := environ.lookup("AI_AGENT")
	return prepared, save(dir, started, payload, sidecar{
		Arguments:       append([]string{}, args...),
		Event:           event,
		EventSource:     source,
		ExitCode:        prepared.exitCode,
		Reply:           note,
		PayloadBytes:    size,
		Truncated:       truncated,
		ClaudeVariables: environ.namesWithPrefix("CLAUDE"),
		AIAgent:         aiAgent{Set: agentSet, Value: agent},
	})
}

// readPayload returns the first maxPayload bytes of stdin and its full size. It
// stops at the first end-of-input, because on a terminal the next read waits.
func readPayload(stdin io.Reader) (payload []byte, size int64, err error) {
	payload, err = io.ReadAll(io.LimitReader(stdin, maxPayload))
	if err != nil || len(payload) < maxPayload {
		return payload, int64(len(payload)), err
	}
	rest, err := io.Copy(io.Discard, stdin)
	return payload, maxPayload + rest, err
}

// unknownEvent stands in for an event name that is missing or cannot be used
// in a file name.
const unknownEvent = "unknown"

// The places that the name of an event can come from.
const (
	fromPayload  = "payload"
	fromArgument = "argument"
	fromNowhere  = "none"
)

// eventOf returns the event that the payload names, else the first argument,
// and says which of them it was.
func eventOf(payload []byte, args []string) (event, source string) {
	if event := eventInPayload(payload); event != "" {
		return event, fromPayload
	}
	if len(args) > 0 && args[0] != "" {
		return args[0], fromArgument
	}
	return unknownEvent, fromNowhere
}

// eventInPayload returns the hook_event_name of a JSON object, or "".
func eventInPayload(payload []byte) string {
	// A map and not a struct, whose field would match the key in any case.
	var fields map[string]json.RawMessage
	if json.Unmarshal(payload, &fields) != nil {
		return ""
	}
	var event string
	if json.Unmarshal(fields["hook_event_name"], &event) != nil {
		return ""
	}
	return event
}
