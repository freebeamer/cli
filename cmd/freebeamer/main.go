// Command freebeamer is the FreeBeamer experimental calibration CLI. The
// commands live in internal/commands; this file only wires and runs them.
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/freebeamer/cli/internal/app"
	"github.com/freebeamer/cli/internal/commands"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

// run executes one command line against the production services.
func run(args []string, stdout, stderr io.Writer) error {
	container, err := app.NewContainer()
	if err != nil {
		return err
	}
	root := commands.NewRootCommand(container)
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)
	return root.ExecuteContext(context.Background())
}
