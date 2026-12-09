package models

import "github.com/freebeamer/core/pkg/types"

// DiffRequest compares two binaries byte by byte. XDFPath, if set, is
// loaded to check it parses.
type DiffRequest struct {
	OldPath string
	NewPath string
	XDFPath string
}

// InspectReport is what `inspect` reports about an XDF and a binary.
type InspectReport struct {
	ROMSize   uint64
	ROMSHA256 [32]byte
	Identity  types.ECUIdentity
	XDF       XDFSummary
	// RegionsFit reports whether every XDF region fits in the binary.
	RegionsFit       bool
	Tables           int
	ValidationErrors int
	Checksum         ChecksumStatus
}

// ChecksumState is the checksum verdict shown by `inspect`.
type ChecksumState string

const (
	ChecksumUnsupported ChecksumState = "unsupported"
	ChecksumError       ChecksumState = "error"
	ChecksumValid       ChecksumState = "valid"
	ChecksumInvalid     ChecksumState = "invalid"
)

// ChecksumStatus summarises checksum verification for `inspect`.
type ChecksumStatus struct {
	Provider string
	State    ChecksumState
	Regions  int
	Err      error
}

// ChecksumReport is the per-region outcome of checksum verify/fix.
type ChecksumReport struct {
	Provider string
	Results  []types.ChecksumResult
	// Output is the corrected file written by fix (empty for verify).
	Output string
}
