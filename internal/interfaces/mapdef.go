package interfaces

import (
	"github.com/freebeamer/cli/internal/models"
	"github.com/freebeamer/core/pkg/mapdef"
)

// MapdefService validates, migrates and reviews .mapdef files. Writes
// never overwrite an existing path.
type MapdefService interface {
	// Validate returns the schema violations alongside the error when
	// the file fails the schema.
	Validate(path string) (models.MapdefValidation, error)
	Migrate(input, output string) (models.MapdefMigration, error)
	Review(path string) (mapdef.SharingReview, error)
	StripSource(input, output string) (models.MapdefStripResult, error)
}
