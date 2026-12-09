package commands

import (
	"fmt"
	"strings"

	"github.com/freebeamer/cli/internal/interfaces"
	"github.com/freebeamer/cli/internal/models"
	"github.com/spf13/cobra"
)

func newMapdefCommand(services interfaces.Services) *cobra.Command {
	group := newGroup("mapdef", "Validate, migrate and review .mapdef definitions")
	group.AddCommand(
		newMapdefValidateCommand(services),
		newMapdefMigrateCommand(services),
		newMapdefReviewCommand(services),
		newMapdefStripSourceCommand(services),
	)
	return group
}

func newMapdefValidateCommand(services interfaces.Services) *cobra.Command {
	return &cobra.Command{
		Use:   "validate DEFINITION.mapdef",
		Short: "Check a .mapdef against its schema",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := services.Mapdefs().Validate(args[0])
			presenter := services.Presenter(cmd.OutOrStdout())
			if err != nil {
				if len(result.Violations) > 0 {
					presenter.MapdefValidation(result)
				}
				return err
			}
			return presenter.MapdefValidation(result)
		},
	}
}

func newMapdefMigrateCommand(services interfaces.Services) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "migrate DEFINITION.mapdef --output OUTPUT.mapdef",
		Short: "Upgrade a .mapdef to the current version, into a new file",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if output == "" {
				return usageLine(cmd)
			}
			result, err := services.Mapdefs().Migrate(args[0], output)
			if err != nil {
				return err
			}
			return services.Presenter(cmd.OutOrStdout()).MapdefMigrated(result)
		},
	}
	cmd.Flags().StringVar(&output, "output", "", "new .mapdef path to write (must not exist)")
	return cmd
}

// newMapdefReviewCommand reports what sharing a .mapdef would disclose —
// author, licence, source digest, the user's own redistribution
// assertion, embedded verbatim source and free-text fields that may hold
// personal or vehicle data. With --require-shareable it fails unless the
// review is "ok". This is engineering diligence, not legal advice.
func newMapdefReviewCommand(services interfaces.Services) *cobra.Command {
	var request models.MapdefReviewRequest
	cmd := &cobra.Command{
		Use:   "review DEFINITION.mapdef [--require-shareable] [--json]",
		Short: "Report what sharing a .mapdef would disclose",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			request.Input = args[0]
			review, err := services.Mapdefs().Review(request.Input)
			if err != nil {
				return err
			}
			if err := services.Presenter(cmd.OutOrStdout()).SharingReview(review, request.JSON); err != nil {
				return err
			}
			if request.RequireShareable && review.Severity != "ok" {
				return fmt.Errorf("not shareable: %s", strings.Join(review.Reasons, "; "))
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&request.RequireShareable, "require-shareable", false, "exit non-zero unless the review is ok")
	cmd.Flags().BoolVar(&request.JSON, "json", false, "print the review as JSON")
	return cmd
}

func newMapdefStripSourceCommand(services interfaces.Services) *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "strip-source DEFINITION.mapdef --output OUTPUT.mapdef",
		Short: "Write a copy without embedded verbatim source",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if output == "" {
				return usageLine(cmd)
			}
			result, err := services.Mapdefs().StripSource(args[0], output)
			if err != nil {
				return err
			}
			return services.Presenter(cmd.OutOrStdout()).SourceStripped(result)
		},
	}
	cmd.Flags().StringVar(&output, "output", "", "new .mapdef path to write (must not exist)")
	return cmd
}
