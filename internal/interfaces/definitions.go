package interfaces

import "github.com/freebeamer/cli/internal/models"

// DefinitionService reads and converts XDF and A2L definitions.
type DefinitionService interface {
	XDFInfo(path string) (models.XDFSummary, error)
	ConvertXDF(request models.ConvertRequest) (models.ConvertResult, error)
	A2LInfo(path string) (models.A2LSummary, error)
	ConvertA2L(request models.ConvertRequest) (models.ConvertResult, error)
}
