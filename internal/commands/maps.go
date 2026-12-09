package commands

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/freebeamer/cli/internal/interfaces"
	"github.com/freebeamer/cli/internal/models"
	"github.com/spf13/cobra"
)

func newMapsCommand(services interfaces.Services) *cobra.Command {
	group := newGroup("maps", "List, show and edit calibration maps")
	group.AddCommand(newMapsListCommand(services), newMapsShowCommand(services), newMapsSetCommand(services))
	return group
}

func newMapsListCommand(services interfaces.Services) *cobra.Command {
	var xdfPath string
	cmd := &cobra.Command{
		Use:   "list --xdf XDF",
		Short: "List the maps an XDF defines",
		Args:  noArgs("maps list"),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if xdfPath == "" {
				return errors.New("maps list: --xdf is required")
			}
			entries, err := services.Maps().List(xdfPath)
			if err != nil {
				return err
			}
			return services.Presenter(cmd.OutOrStdout()).MapList(entries)
		},
	}
	cmd.Flags().StringVar(&xdfPath, "xdf", "", "path to XDF definition")
	return cmd
}

func newMapsShowCommand(services interfaces.Services) *cobra.Command {
	var request models.MapShowRequest
	cmd := &cobra.Command{
		Use:   "show --xdf XDF --bin BIN --name NAME",
		Short: "Decode one map from a binary",
		Args:  noArgs("maps show"),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if request.XDFPath == "" || request.BINPath == "" || request.Name == "" {
				return errors.New("maps show: --xdf, --bin, and --name are required")
			}
			view, err := services.Maps().Show(request)
			if err != nil {
				return err
			}
			return services.Presenter(cmd.OutOrStdout()).MapView(view)
		},
	}
	cmd.Flags().StringVar(&request.XDFPath, "xdf", "", "path to XDF definition")
	cmd.Flags().StringVar(&request.BINPath, "bin", "", "path to binary image")
	cmd.Flags().StringVar(&request.Name, "name", "", "exact map title")
	return cmd
}

func newMapsSetCommand(services interfaces.Services) *cobra.Command {
	var request models.MapSetRequest
	cmd := &cobra.Command{
		Use:   "set --xdf XDF --bin BIN --map NAME [--row N --col N | --index N] --value VALUE --output OUTPUT",
		Short: "Write one value into a copy of a binary",
		Args:  noArgs("maps set"),
		RunE: func(cmd *cobra.Command, _ []string) error {
			result, err := services.Maps().Set(request)
			if err != nil {
				return err
			}
			return services.Presenter(cmd.OutOrStdout()).MapEdited(result)
		},
	}
	flags := cmd.Flags()
	flags.StringVar(&request.XDFPath, "xdf", "", "path to XDF definition")
	flags.StringVar(&request.BINPath, "bin", "", "path to original binary")
	flags.StringVar(&request.Map, "map", "", "exact map title")
	flags.IntVar(&request.Row, "row", -1, "zero-based row")
	flags.IntVar(&request.Column, "col", -1, "zero-based column")
	flags.IntVar(&request.Index, "index", -1, "zero-based flat index")
	flags.Float64Var(&request.Value, "value", math.NaN(), "engineering value")
	flags.StringVar(&request.Output, "output", "", "new output path")
	return cmd
}

// noArgs rejects positional arguments, naming them in the error.
func noArgs(name string) cobra.PositionalArgs {
	return func(_ *cobra.Command, args []string) error {
		if len(args) != 0 {
			return fmt.Errorf("%s: unexpected arguments: %s", name, strings.Join(args, " "))
		}
		return nil
	}
}
