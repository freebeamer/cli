package commands

import (
	"errors"

	"github.com/freebeamer/cli/internal/interfaces"
	"github.com/freebeamer/cli/internal/models"
	"github.com/spf13/cobra"
)

func newDiffCommand(services interfaces.Services) *cobra.Command {
	var request models.DiffRequest
	cmd := &cobra.Command{
		Use:   "diff [--xdf XDF] OLD NEW",
		Short: "List the bytes that differ between two binaries",
		Args:  exactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			request.OldPath, request.NewPath = args[0], args[1]
			changes, err := services.Binaries().Diff(request)
			if err != nil {
				return err
			}
			return services.Presenter(cmd.OutOrStdout()).Diff(changes)
		},
	}
	cmd.Flags().StringVar(&request.XDFPath, "xdf", "", "optional XDF definition")
	return cmd
}

func newIdentifyCommand(services interfaces.Services) *cobra.Command {
	return &cobra.Command{
		Use:   "identify BIN",
		Short: "Identify the ECU a binary belongs to",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			identity, err := services.Binaries().Identify(args[0])
			if err != nil {
				return err
			}
			return services.Presenter(cmd.OutOrStdout()).Identity(identity)
		},
	}
}

func newInspectCommand(services interfaces.Services) *cobra.Command {
	var xdfPath, binPath string
	cmd := &cobra.Command{
		Use:   "inspect --xdf XDF --bin BIN",
		Short: "Check an XDF and a binary against each other",
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) != 0 {
				return errors.New("inspect: --xdf and --bin are required")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			if xdfPath == "" || binPath == "" {
				return errors.New("inspect: --xdf and --bin are required")
			}
			report, err := services.Binaries().Inspect(xdfPath, binPath)
			if err != nil {
				return err
			}
			return services.Presenter(cmd.OutOrStdout()).Inspection(report)
		},
	}
	cmd.Flags().StringVar(&xdfPath, "xdf", "", "path to XDF definition")
	cmd.Flags().StringVar(&binPath, "bin", "", "path to binary")
	return cmd
}

func newChecksumCommand(services interfaces.Services) *cobra.Command {
	group := newGroup("checksum", "Verify and correct binary checksums")
	var output string
	fix := &cobra.Command{
		Use:   "fix BIN --output OUTPUT",
		Short: "Write a copy of a binary with corrected checksums",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if output == "" {
				return usageLine(cmd)
			}
			report, err := services.Checksums().Fix(args[0], output)
			if err != nil {
				return err
			}
			return services.Presenter(cmd.OutOrStdout()).Checksums(report)
		},
	}
	fix.Flags().StringVar(&output, "output", "", "new output path")
	group.AddCommand(&cobra.Command{
		Use:   "verify BIN",
		Short: "Verify a binary's checksums",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			report, err := services.Checksums().Verify(args[0])
			if report.Provider != "" {
				services.Presenter(cmd.OutOrStdout()).Checksums(report)
			}
			return err
		},
	}, fix)
	return group
}
