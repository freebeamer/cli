package implementations

import (
	"fmt"

	"github.com/freebeamer/cli/internal/models"
)

func (p TextPresenter) XDFSummary(summary models.XDFSummary) error {
	fmt.Fprintf(p.Out, "XDF version: %s\n", summary.Version)
	if summary.Region == nil {
		fmt.Fprintln(p.Out, "Binary region: not declared")
	} else {
		fmt.Fprintf(p.Out, "Binary region: 0x%06X-0x%06X\n", summary.Region.Start, summary.Region.End)
	}
	_, err := fmt.Fprintf(p.Out, "Categories: %d\nTables: %d\nFlags: %d\n", summary.Categories, summary.Tables, summary.Flags)
	return err
}

func (p TextPresenter) A2LSummary(summary models.A2LSummary) error {
	fmt.Fprintf(p.Out, "Project: %s\nModule: %s\n", summary.Project, summary.Module)
	_, err := fmt.Fprintf(p.Out, "Compu methods: %d\nRecord layouts: %d\nCharacteristics: %d\nAxis pts: %d\n",
		summary.CompuMethods, summary.RecordLayouts, summary.Characteristics, summary.AxisPts)
	return err
}

func (p TextPresenter) XDFConverted(result models.ConvertResult) error {
	_, err := fmt.Fprintf(p.Out, "Converted %d parameters with %d diagnostics.\nOutput: %s\n", result.Parameters, result.Diagnostics, result.Output)
	return err
}

func (p TextPresenter) A2LConverted(result models.ConvertResult) error {
	_, err := fmt.Fprintf(p.Out, "Converted %d parameters.\nOutput: %s\n", result.Parameters, result.Output)
	return err
}
