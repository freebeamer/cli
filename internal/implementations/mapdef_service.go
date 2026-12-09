package implementations

import (
	"errors"

	"github.com/freebeamer/cli/internal/interfaces"
	"github.com/freebeamer/cli/internal/models"
	"github.com/freebeamer/core/pkg/mapdef"
)

// MapdefService works on .mapdef files with pkg/mapdef.
type MapdefService struct{}

var _ interfaces.MapdefService = MapdefService{}

// Validate opens a .mapdef file and collects every Draft 2020-12 schema
// failure, located by JSON Pointer, before the file is accepted anywhere
// else in FreeBeamer.
func (MapdefService) Validate(path string) (models.MapdefValidation, error) {
	document, err := mapdef.Load(path)
	if err != nil {
		var violations mapdef.SchemaErrors
		errors.As(err, &violations)
		return models.MapdefValidation{Violations: violations}, err
	}
	return models.MapdefValidation{Parameters: len(document.Parameters)}, nil
}

// Migrate upgrades a .mapdef to the current version and writes the result
// to a new file. It never overwrites the input or an existing output.
func (MapdefService) Migrate(input, output string) (models.MapdefMigration, error) {
	document, err := mapdef.Load(input)
	if err != nil {
		return models.MapdefMigration{}, err
	}
	from := document.FormatVersion
	migrated, err := mapdef.Migrate(document)
	if err != nil {
		return models.MapdefMigration{}, err
	}
	if err := mapdef.Save(output, migrated); err != nil {
		return models.MapdefMigration{}, err
	}
	return models.MapdefMigration{From: from, To: migrated.FormatVersion, Output: output}, nil
}

// Review reports what sharing a .mapdef would disclose. This is
// engineering diligence, not legal advice.
func (MapdefService) Review(path string) (mapdef.SharingReview, error) {
	document, err := mapdef.Load(path)
	if err != nil {
		return mapdef.SharingReview{}, err
	}
	return mapdef.ReviewForSharing(document), nil
}

// StripSource writes a new .mapdef with every embedded verbatim source
// removed, keeping provenance.sourceSha256 and recording the removal.
// The original, from which the source stays recoverable, is preserved.
func (MapdefService) StripSource(input, output string) (models.MapdefStripResult, error) {
	document, err := mapdef.Load(input)
	if err != nil {
		return models.MapdefStripResult{}, err
	}
	before := mapdef.ReviewForSharing(document).EmbeddedSource
	stripped, err := mapdef.StripSource(document)
	if err != nil {
		return models.MapdefStripResult{}, err
	}
	if err := mapdef.Save(output, stripped); err != nil {
		return models.MapdefStripResult{}, err
	}
	return models.MapdefStripResult{Removed: before, Output: output}, nil
}
