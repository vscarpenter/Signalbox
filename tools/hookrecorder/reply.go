package main

import (
	"encoding/json"
	"io"
	"os"
)

const replyVariable = "SIGNALBOX_RECORD_REPLY"

// maxReply is how large the reply file may be: 1 MiB.
const maxReply = 1 << 20

// reply is what the tool prints and the status it exits with. The zero value
// is the silent answer.
type reply struct {
	stdout   string
	exitCode int
}

// What the sidecar says about the reply. No note may hold the text of an
// error, because that names the path of the file, which is the value of an
// environment variable.
const (
	replyUsed       = "used"
	replyNotSet     = "none: " + replyVariable + " is not set"
	replyUnreadable = "ignored: the reply file cannot be read"
	replyMalformed  = "ignored: the reply file is malformed"
	replyCut        = "ignored: the payload was cut"
	replyOtherEvent = "ignored: the payload does not name the event of the reply"
)

// readReply returns the text of a regular file of at most maxReply bytes. It
// opens nothing else, because a FIFO can block for ever and a device can have
// no end, and either would cost the recording.
func readReply(name string) (text []byte, ok bool) {
	info, err := os.Stat(name)
	if err != nil || !info.Mode().IsRegular() {
		return nil, false
	}
	file, err := os.Open(name)
	if err != nil {
		return nil, false
	}
	defer file.Close()
	text, err = io.ReadAll(io.LimitReader(file, maxReply+1))
	return text, err == nil && len(text) <= maxReply
}

// prepareReply returns the reply in the file called name when the payload is
// complete and names the event that the reply is for, and the silent answer
// otherwise. The note says which of the two it was, and why.
func prepareReply(name, event, eventSource string, truncated bool) (prepared reply, note string) {
	if name == "" {
		return reply{}, replyNotSet
	}
	text, ok := readReply(name)
	if !ok {
		return reply{}, replyUnreadable
	}
	// Pointers tell a field that is missing from one that is empty or 0. A
	// misspelled field is then an error and not a silent exit 0.
	var file struct {
		Event    *string `json:"event"`
		Stdout   *string `json:"stdout"`
		ExitCode *int    `json:"exit_code"`
	}
	if json.Unmarshal(text, &file) != nil || file.Event == nil || file.Stdout == nil || file.ExitCode == nil {
		return reply{}, replyMalformed
	}
	if *file.ExitCode < 0 || *file.ExitCode > 255 {
		return reply{}, replyMalformed
	}
	if truncated {
		return reply{}, replyCut
	}
	if eventSource != fromPayload || event != *file.Event {
		return reply{}, replyOtherEvent
	}
	return reply{stdout: *file.Stdout, exitCode: *file.ExitCode}, replyUsed
}
