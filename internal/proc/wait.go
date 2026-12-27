package proc

import (
	"syscall"
	"time"
	"unsafe"

	"github.com/vscarpenter/Signalbox/internal/clock"
)

// idOfProcess is P_PID, which the package syscall leaves out: waitid then
// waits for the process with the given id. Linux and macOS use one number.
const idOfProcess = 1

// Why waitid returned: CLD_EXITED, CLD_KILLED and CLD_DUMPED are the three ways
// to end, with the numbers 1 to 3 on Linux and macOS.
const firstEnd, lastEnd = 1, 3

// childInfo is siginfo_t. It begins alike on Linux and macOS, for amd64 and
// arm64. The rest is room for what the system writes, at most 128 bytes in all.
type childInfo struct {
	signal, number, reason int32
	_                      [116]byte
}

// awaitEnd returns when the child with this process id has ended. It does not
// collect the child, so until Cmd.Wait does, the id stays taken and names
// neither another process nor another group. An error means that this process
// has no such child, and then the id may be somebody else's.
func awaitEnd(id int) error {
	for {
		var info childInfo
		_, _, errno := syscall.Syscall6(syscall.SYS_WAITID, idOfProcess, uintptr(id),
			uintptr(unsafe.Pointer(&info)), syscall.WEXITED|syscall.WNOWAIT, 0, 0)
		switch {
		case errno == syscall.EINTR:
			continue
		case errno != 0:
			return errno
		case info.reason >= firstEnd && info.reason <= lastEnd:
			return nil
		default:
			// Only macOS comes here: 10.12 let waitid return for a child that was
			// stopped (Go issue 19314). It would do so again at once, hence the
			// pause. No test ran on macOS; this is only built and vetted for it.
			<-clock.System().After(100 * time.Millisecond)
		}
	}
}
