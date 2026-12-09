package models

import (
	"errors"
	"math"

	"github.com/freebeamer/core/pkg/types"
)

// MapListEntry is one non-flag parameter of a definition.
type MapListEntry struct {
	Index      int
	Categories []string
	Name       string
}

// MapShowRequest decodes one map from a binary.
type MapShowRequest struct {
	XDFPath string
	BINPath string
	Name    string
}

// MapAxisInfo describes where an axis (or the map's values) is stored
// and how it converts. Address is nil when the data is not embedded.
type MapAxisInfo struct {
	Label   string
	Address *uint64
	Unit    string
	Formula string
}

// MapView is a decoded map ready to display.
type MapView struct {
	Name       string
	Categories []string
	Axes       []MapAxisInfo
	Rows       int
	Columns    int
	Decoded    *types.DecodedTable
}

// MapSetRequest writes one engineering value into a copy of a binary.
// Either Index, or both Row and Column, select the cell; unset ones are -1.
type MapSetRequest struct {
	XDFPath string
	BINPath string
	Map     string
	Row     int
	Column  int
	Index   int
	Value   float64
	Output  string
}

// UsesIndex reports whether the request addresses the map by flat index.
func (r MapSetRequest) UsesIndex() bool { return r.Index >= 0 }

// Validate checks the request is complete and addresses exactly one cell.
func (r MapSetRequest) Validate() error {
	if r.XDFPath == "" || r.BINPath == "" || r.Map == "" || r.Output == "" || math.IsNaN(r.Value) {
		return errors.New("maps set: --xdf, --bin, --map, --value, and --output are required")
	}
	usingCell := r.Row >= 0 || r.Column >= 0
	if r.UsesIndex() == usingCell {
		return errors.New("maps set: specify either --index or both --row and --col")
	}
	if usingCell && (r.Row < 0 || r.Column < 0) {
		return errors.New("maps set: --row and --col must be specified together")
	}
	return nil
}

// MapEditResult is the outcome of a MapSetRequest.
type MapEditResult struct {
	Edit   *types.CalibrationEditResult
	Output string
}
