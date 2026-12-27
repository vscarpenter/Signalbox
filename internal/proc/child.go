package proc

import (
	"os"
	"os/exec"
	"sync"
	"syscall"
)

// child is a started program that leads a process group. Both have the same id,
// which the system can give out again once Cmd.Wait has collected the child. So
// no kill may come after that: it could hit somebody else's process or group.
type child struct {
	cmd *exec.Cmd

	mu     sync.Mutex
	ended  bool // the end of the child was seen
	lost   bool // nobody can say whether the child has ended
	killed bool // kill came before that
}

// killGroup kills every process of the group that the child with this process
// id leads. It is a variable so that a test can look at the moment of the kill.
var killGroup = func(id int) { _ = syscall.Kill(-id, syscall.SIGKILL) }

// endOfChild is awaitEnd. It is a variable so that a test can let it fail.
var endOfChild = awaitEnd

// kill kills the child and its group, unless the end of the child was seen. It
// serves as Cmd.Cancel.
func (c *child) kill() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.ended {
		return os.ErrProcessDone
	}
	if err := c.cmd.Process.Kill(); err != nil {
		return err
	}
	c.killed = true
	// The group too, and not only in finish: a process of it that traces the
	// child holds back the report of its end. A lost child can be collected at
	// this very moment, so only Process.Kill is left then. On Linux it knows
	// whether that has happened. On macOS it can miss it for a moment (Go issue
	// 13987).
	if !c.lost {
		killGroup(c.cmd.Process.Pid)
	}
	return nil
}

// finish waits for the end of the child and kills what is left of its group. It
// comes before Cmd.Wait. When waitid fails, the id may already be somebody
// else's, so the group is left alone from then on.
func (c *child) finish() {
	err := endOfChild(c.cmd.Process.Pid)
	c.mu.Lock()
	c.ended, c.lost = err == nil, err != nil
	c.mu.Unlock()
	if err == nil {
		killGroup(c.cmd.Process.Pid)
	}
}
