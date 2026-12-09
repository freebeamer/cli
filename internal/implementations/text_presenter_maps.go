package implementations

import (
	"fmt"
	"strings"
	"text/tabwriter"

	"github.com/freebeamer/cli/internal/models"
)

func (p TextPresenter) MapList(entries []models.MapListEntry) error {
	writer := tabwriter.NewWriter(p.Out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(writer, "INDEX\tCATEGORY\tTITLE")
	for _, entry := range entries {
		fmt.Fprintf(writer, "%d\t%s\t%s\n", entry.Index, strings.Join(entry.Categories, ", "), entry.Name)
	}
	return writer.Flush()
}

func (p TextPresenter) MapView(view models.MapView) error {
	fmt.Fprintf(p.Out, "Title: %s\nCategory: %s\n", view.Name, strings.Join(view.Categories, ", "))
	for _, axis := range view.Axes {
		address := "not embedded"
		if axis.Address != nil {
			address = fmt.Sprintf("0x%X", *axis.Address)
		}
		fmt.Fprintf(p.Out, "%s axis: address=%s units=%q formula=%q\n", axis.Label, address, axis.Unit, axis.Formula)
	}
	decoded := view.Decoded
	fmt.Fprintf(p.Out, "Dimensions: %dx%d\n", view.Rows, view.Columns)
	fmt.Fprintf(p.Out, "X raw: %v\nX decoded: %v\nY raw: %v\nY decoded: %v\n", formatRawList(decoded.Raw.X), decoded.X, formatRawList(decoded.Raw.Y), decoded.Y)
	fmt.Fprintln(p.Out, "Z raw:")
	for _, row := range decoded.Raw.Z {
		fmt.Fprintln(p.Out, formatRawList(row))
	}
	fmt.Fprintln(p.Out, "Z decoded:")
	for _, row := range decoded.Z {
		fmt.Fprintln(p.Out, row)
	}
	return nil
}

func (p TextPresenter) MapEdited(result models.MapEditResult) error {
	edit := result.Edit
	_, err := fmt.Fprintf(p.Out, "requested: %g\nencoded:   %g\nraw:       %s\noffset:    0x%X\noutput:    %s\n",
		edit.Requested, edit.Actual, formatRaw(edit.Raw), edit.Offset, result.Output)
	return err
}
