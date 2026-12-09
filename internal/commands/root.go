// Package commands is the CLI's presentation layer: cobra commands that
// parse flags and arguments, call a service and hand the result to a
// presenter. They depend only on package interfaces.
package commands

import (
	"errors"
	"strings"

	"github.com/freebeamer/cli/internal/interfaces"
	"github.com/spf13/cobra"
)

// NewRootCommand builds the freebeamer command tree.
func NewRootCommand(services interfaces.Services) *cobra.Command {
	root := &cobra.Command{
		Use:   "freebeamer",
		Short: "FreeBeamer experimental calibration CLI",
		// Errors are printed once by main as "error: ...", without usage.
		SilenceErrors: true,
		SilenceUsage:  true,
		Args:          cobra.NoArgs,
		RunE:          requireSubcommand,
	}
	root.CompletionOptions.DisableDefaultCmd = true
	root.AddCommand(
		newXDFCommand(services),
		newA2LCommand(services),
		newMapsCommand(services),
		newMapdefCommand(services),
		newDiffCommand(services),
		newIdentifyCommand(services),
		newInspectCommand(services),
		newChecksumCommand(services),
		newMhdCommand(services),
	)
	// Use strings spell out their flags, as the usage errors quote them.
	disableFlagsInUseLine(root)
	return root
}

func disableFlagsInUseLine(cmd *cobra.Command) {
	cmd.DisableFlagsInUseLine = true
	for _, child := range cmd.Commands() {
		disableFlagsInUseLine(child)
	}
}

// newGroup is a command that only holds subcommands: run on its own, or
// with an unknown subcommand, it fails with its usage.
func newGroup(use, short string) *cobra.Command {
	return &cobra.Command{Use: use, Short: short, RunE: requireSubcommand}
}

func requireSubcommand(cmd *cobra.Command, _ []string) error {
	return errors.New(strings.TrimSpace(cmd.UsageString()))
}

// exactArgs requires n positional arguments, failing with the command's
// usage line.
func exactArgs(n int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) != n {
			return usageLine(cmd)
		}
		return nil
	}
}

func usageLine(cmd *cobra.Command) error {
	return errors.New("usage: " + cmd.UseLine())
}
