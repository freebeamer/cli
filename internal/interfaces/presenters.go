package interfaces

import (
	"github.com/freebeamer/cli/internal/models"
	"github.com/freebeamer/core/pkg/mapdef"
	"github.com/freebeamer/core/pkg/telemetry"
	"github.com/freebeamer/core/pkg/types"
)

// DefinitionPresenter renders definition summaries and conversions.
type DefinitionPresenter interface {
	XDFSummary(summary models.XDFSummary) error
	A2LSummary(summary models.A2LSummary) error
	XDFConverted(result models.ConvertResult) error
	A2LConverted(result models.ConvertResult) error
}

// MapPresenter renders calibration maps and edits.
type MapPresenter interface {
	MapList(entries []models.MapListEntry) error
	MapView(view models.MapView) error
	MapEdited(result models.MapEditResult) error
}

// MapdefPresenter renders .mapdef validation, migration and reviews.
type MapdefPresenter interface {
	MapdefValidation(result models.MapdefValidation) error
	MapdefMigrated(result models.MapdefMigration) error
	SharingReview(review mapdef.SharingReview, asJSON bool) error
	SourceStripped(result models.MapdefStripResult) error
}

// BinaryPresenter renders binary analysis.
type BinaryPresenter interface {
	Diff(changes []types.BinaryChange) error
	Identity(identity types.ECUIdentity) error
	Inspection(report models.InspectReport) error
	Checksums(report models.ChecksumReport) error
}

// MonitorPresenter renders `mhd monitor`: CSV rows on stdout, notices and
// periodic status lines on stderr.
type MonitorPresenter interface {
	Notice(message string)
	Header(fieldNames []string)
	Row(row models.MonitorRow)
	Status(snapshot telemetry.StatusSnapshot)
}
