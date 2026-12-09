package models

import "github.com/freebeamer/core/pkg/mapdef"

// MapdefValidation is the outcome of validating a .mapdef file.
type MapdefValidation struct {
	Parameters int
	// Violations are the schema failures, if the file failed the schema.
	Violations mapdef.SchemaErrors
}

// MapdefMigration is the outcome of migrating a .mapdef file.
type MapdefMigration struct {
	From   string
	To     string
	Output string
}

// MapdefReviewRequest reviews a .mapdef for sharing.
type MapdefReviewRequest struct {
	Input            string
	RequireShareable bool
	JSON             bool
}

// MapdefStripResult is the outcome of removing embedded source.
type MapdefStripResult struct {
	// Removed is the source that was embedded, or nil if there was none.
	Removed *mapdef.EmbeddedSource
	Output  string
}
