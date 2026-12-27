// Command gents writes the TypeScript types of the wire contract.
package main

import (
	"io"
	"os"

	"github.com/vscarpenter/Signalbox/internal/domain"
)

func main() {
	os.Exit(run(os.Args[1:], domain.WireContract(), os.Stderr))
}

// run is a stub.
func run(args []string, registry domain.WireRegistry, stderr io.Writer) int {
	return 0
}
