package cli

import (
	"context"
	"fmt"
	"os"
	"runtime"

	"github.com/tamnd/any-cli/kit"
)

// versionCmd is an escape-hatch command: it prints build info rather than
// emitting records, so it does not fit the operation shape. fang also wires
// --version from the App identity; this adds a `version` subcommand and a
// --short form for scripts.
type versionCmd struct{ short bool }

func newVersionCmd() kit.Command {
	v := &versionCmd{}
	return kit.Command{
		Use:   "version",
		Short: "Print version information",
		Args:  kit.NoArgs,
		Flags: v.flags,
		Run:   v.run,
	}
}

func (v *versionCmd) flags(f *kit.FlagSet) {
	f.BoolVar(&v.short, "short", false, "print just the version number")
}

func (v *versionCmd) run(_ context.Context, _ []string) error {
	if v.short {
		_, _ = fmt.Fprintln(os.Stdout, Version)
		return nil
	}
	_, _ = fmt.Fprintf(os.Stdout, "pin %s (commit %s, built %s, %s/%s, %s)\n",
		Version, Commit, Date, runtime.GOOS, runtime.GOARCH, runtime.Version())
	return nil
}
