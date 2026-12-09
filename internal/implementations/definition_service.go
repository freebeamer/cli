package implementations

import (
	"strings"

	"github.com/freebeamer/cli/internal/interfaces"
	"github.com/freebeamer/cli/internal/models"
	"github.com/freebeamer/core/pkg/a2l"
	"github.com/freebeamer/core/pkg/mapdef"
	"github.com/freebeamer/core/pkg/types"
	"github.com/freebeamer/core/pkg/xdf"
)

// DefinitionService reads and converts XDF and A2L files with pkg/xdf
// and pkg/a2l.
type DefinitionService struct{}

var _ interfaces.DefinitionService = DefinitionService{}

func (DefinitionService) XDFInfo(path string) (models.XDFSummary, error) {
	definition, err := xdf.Load(path)
	if err != nil {
		return models.XDFSummary{}, err
	}
	return summarizeXDF(definition), nil
}

func (DefinitionService) ConvertXDF(request models.ConvertRequest) (models.ConvertResult, error) {
	definition, err := xdf.Load(request.Input)
	if err != nil {
		return models.ConvertResult{}, err
	}
	document, err := (xdf.Converter{}).Convert(definition, request.Input)
	if err != nil {
		return models.ConvertResult{}, err
	}
	return saveConverted(document, request)
}

func (DefinitionService) A2LInfo(path string) (models.A2LSummary, error) {
	definition, err := a2l.Load(path)
	if err != nil {
		return models.A2LSummary{}, err
	}
	module := definition.Project.Module
	return models.A2LSummary{
		Project:         definition.Project.Name,
		Module:          module.Name,
		CompuMethods:    len(module.CompuMethods),
		RecordLayouts:   len(module.RecordLayouts),
		Characteristics: len(module.Characteristics),
		AxisPts:         len(module.AxisPts),
	}, nil
}

func (DefinitionService) ConvertA2L(request models.ConvertRequest) (models.ConvertResult, error) {
	definition, err := a2l.Load(request.Input)
	if err != nil {
		return models.ConvertResult{}, err
	}
	document, err := (a2l.Converter{}).Convert(definition, request.Input)
	if err != nil {
		return models.ConvertResult{}, err
	}
	return saveConverted(document, request)
}

func saveConverted(document *types.MapDefinition, request models.ConvertRequest) (models.ConvertResult, error) {
	applyProvenance(&document.Provenance, request.Provenance)
	if err := mapdef.Save(request.Output, document); err != nil {
		return models.ConvertResult{}, err
	}
	return models.ConvertResult{
		Parameters:  len(document.Parameters),
		Diagnostics: len(document.ImportDiagnostics),
		Output:      request.Output,
	}, nil
}

// applyProvenance overrides a converted document's provenance from
// convert-time flags. Empty values leave the converter's own values in
// place; nothing is ever inferred from the file or where it came from.
func applyProvenance(provenance *types.MapProvenance, overrides models.ProvenanceOverrides) {
	if strings.TrimSpace(overrides.Author) != "" {
		provenance.Author = overrides.Author
	}
	if strings.TrimSpace(overrides.License) != "" {
		provenance.License = overrides.License
	}
	if strings.TrimSpace(overrides.SourceURL) != "" {
		provenance.Source = overrides.SourceURL
	}
}

func summarizeXDF(definition *types.XDFDefinition) models.XDFSummary {
	summary := models.XDFSummary{
		Version:    definition.Version,
		Categories: len(definition.Categories),
		Tables:     len(definition.Tables),
		Flags:      len(definition.Flags),
	}
	if len(definition.Header.Regions) > 0 {
		region := definition.Header.Regions[0]
		summary.Region = &models.AddressRange{Start: region.Start, End: region.End()}
	}
	return summary
}
