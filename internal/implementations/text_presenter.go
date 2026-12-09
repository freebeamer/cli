package implementations

import (
	"io"
	"strconv"
	"strings"

	"github.com/freebeamer/cli/internal/interfaces"
)

// TextPresenter renders command results as the CLI's plain-text output.
type TextPresenter struct {
	Out io.Writer
}

var (
	_ interfaces.DefinitionPresenter = TextPresenter{}
	_ interfaces.MapPresenter        = TextPresenter{}
	_ interfaces.MapdefPresenter     = TextPresenter{}
	_ interfaces.BinaryPresenter     = TextPresenter{}
)

// formatRaw prints a stored raw value without exponent notation, so an
// integer raw reads exactly as the stored integer (16909060, not
// 1.690906e+07) and a float32/float64 raw prints its shortest exact form.
func formatRaw(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func formatRawList(values []float64) string {
	formatted := make([]string, len(values))
	for i, value := range values {
		formatted[i] = formatRaw(value)
	}
	return "[" + strings.Join(formatted, " ") + "]"
}

func valueOr(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func yesNo(value bool) string {
	if value {
		return "yes"
	}
	return "no"
}
