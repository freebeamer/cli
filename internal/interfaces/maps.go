package interfaces

import "github.com/freebeamer/cli/internal/models"

// MapService lists, decodes and edits calibration maps.
type MapService interface {
	List(xdfPath string) ([]models.MapListEntry, error)
	Show(request models.MapShowRequest) (models.MapView, error)
	// Set writes a modified copy of the binary to request.Output.
	Set(request models.MapSetRequest) (models.MapEditResult, error)
}
