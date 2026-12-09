package commands

import (
	"github.com/freebeamer/cli/internal/interfaces"
	"github.com/freebeamer/cli/internal/models"
	"github.com/spf13/cobra"
)

func newXDFCommand(services interfaces.Services) *cobra.Command {
	group := newGroup("xdf", "Read and convert TunerPro XDF definitions")
	group.AddCommand(
		&cobra.Command{
			Use:   "info XDF",
			Short: "Summarise an XDF definition",
			Args:  exactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				summary, err := services.Definitions().XDFInfo(args[0])
				if err != nil {
					return err
				}
				return services.Presenter(cmd.OutOrStdout()).XDFSummary(summary)
			},
		},
		newConvertCommand("convert XDF --output DEFINITION.mapdef [--author NAME] [--license SPDX] [--source-url URL]", "Convert an XDF definition to .mapdef",
			"record this author in provenance (overrides the XDF header)",
			func(cmd *cobra.Command, request models.ConvertRequest) error {
				result, err := services.Definitions().ConvertXDF(request)
				if err != nil {
					return err
				}
				return services.Presenter(cmd.OutOrStdout()).XDFConverted(result)
			}),
	)
	return group
}

func newA2LCommand(services interfaces.Services) *cobra.Command {
	group := newGroup("a2l", "Read and convert ASAM A2L definitions")
	group.AddCommand(
		&cobra.Command{
			Use:   "info A2L",
			Short: "Summarise an A2L definition",
			Args:  exactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				summary, err := services.Definitions().A2LInfo(args[0])
				if err != nil {
					return err
				}
				return services.Presenter(cmd.OutOrStdout()).A2LSummary(summary)
			},
		},
		newConvertCommand("convert A2L --output DEFINITION.mapdef [--author NAME] [--license SPDX] [--source-url URL]", "Convert an A2L definition to .mapdef",
			"record this author in provenance",
			func(cmd *cobra.Command, request models.ConvertRequest) error {
				result, err := services.Definitions().ConvertA2L(request)
				if err != nil {
					return err
				}
				return services.Presenter(cmd.OutOrStdout()).A2LConverted(result)
			}),
	)
	return group
}

// newConvertCommand is the shared shape of `xdf convert` and `a2l convert`.
func newConvertCommand(use, short, authorHelp string, convert func(*cobra.Command, models.ConvertRequest) error) *cobra.Command {
	var request models.ConvertRequest
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			request.Input = args[0]
			if request.Output == "" {
				return usageLine(cmd)
			}
			return convert(cmd, request)
		},
	}
	flags := cmd.Flags()
	flags.StringVar(&request.Output, "output", "", "output .mapdef path (must not exist)")
	flags.StringVar(&request.Provenance.Author, "author", "", authorHelp)
	flags.StringVar(&request.Provenance.License, "license", "", "record this licence in provenance (e.g. an SPDX id, or unknown)")
	flags.StringVar(&request.Provenance.SourceURL, "source-url", "", "record where the source came from in provenance")
	return cmd
}
