package models

// ProvenanceOverrides are convert-time provenance values. Empty fields
// leave the converter's own values in place.
type ProvenanceOverrides struct {
	Author    string
	License   string
	SourceURL string
}

// ConvertRequest converts an XDF or A2L definition into a new .mapdef.
type ConvertRequest struct {
	Input      string
	Output     string
	Provenance ProvenanceOverrides
}

// ConvertResult summarises a conversion.
type ConvertResult struct {
	Parameters  int
	Diagnostics int
	Output      string
}

// AddressRange is an inclusive [Start, End] address range.
type AddressRange struct {
	Start uint64
	End   uint64
}

// XDFSummary is what `xdf info` reports about an XDF definition.
type XDFSummary struct {
	Version string
	// Region is the first declared binary region, or nil if none is.
	Region     *AddressRange
	Categories int
	Tables     int
	Flags      int
}

// A2LSummary is what `a2l info` reports about an A2L definition.
type A2LSummary struct {
	Project         string
	Module          string
	CompuMethods    int
	RecordLayouts   int
	Characteristics int
	AxisPts         int
}
