// Command gents writes the TypeScript types of the wire contract, which it takes
// from the registry of internal/domain, or checks that the written file is up to
// date. "make gen" and "make gen-check" run it. It is a tool for the work on this
// repository and not a part of the product.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/vscarpenter/Signalbox/internal/domain"
)

func main() {
	os.Exit(run(os.Args[1:], domain.WireContract(), os.Stderr))
}

// run returns the exit status: 0, or 1 for a failure of any kind. A file that is
// out of date is a failure too.
func run(args []string, registry domain.WireRegistry, stderr io.Writer) int {
	flags := flag.NewFlagSet("gents", flag.ContinueOnError)
	flags.SetOutput(stderr)
	out := flags.String("out", "", "write the types to the file at `path`")
	checked := flags.String("check", "", "fail unless the file at `path` holds what -out would write")
	if err := flags.Parse(args); err != nil {
		return 1 // Parse has printed the error and the usage
	}
	if (*out == "") == (*checked == "") || flags.NArg() > 0 {
		flags.Usage()
		return 1
	}
	action, path := generate, *out
	if *checked != "" {
		action, path = check, *checked
	}
	if err := action(path, registry); err != nil {
		fmt.Fprintln(stderr, "gents:", err)
		return 1
	}
	return 0
}
