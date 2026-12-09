package implementations

import (
	"github.com/freebeamer/cli/internal/interfaces"
	"github.com/freebeamer/cli/internal/models"
	"github.com/freebeamer/core/pkg/binfile"
	"github.com/freebeamer/core/pkg/calibration"
	"github.com/freebeamer/core/pkg/types"
	"github.com/freebeamer/core/pkg/xdf"
)

// MapService decodes and edits maps with pkg/calibration.
type MapService struct{}

var _ interfaces.MapService = MapService{}

func (MapService) List(xdfPath string) ([]models.MapListEntry, error) {
	definition, err := xdf.ImportMapDefinition(xdfPath)
	if err != nil {
		return nil, err
	}
	var entries []models.MapListEntry
	for index, parameter := range definition.Parameters {
		if parameter.Kind == "flag" {
			continue
		}
		entries = append(entries, models.MapListEntry{
			Index:      index,
			Categories: definition.CategoryNames(parameter.Categories),
			Name:       parameter.Name,
		})
	}
	return entries, nil
}

func (MapService) Show(request models.MapShowRequest) (models.MapView, error) {
	definition, image, parameter, err := openMap(request.XDFPath, request.BINPath, request.Name)
	if err != nil {
		return models.MapView{}, err
	}
	decoder, err := calibration.New(definition, image)
	if err != nil {
		return models.MapView{}, err
	}
	decoded, err := decoder.DecodeParameter(*parameter)
	if err != nil {
		return models.MapView{}, err
	}
	view := models.MapView{
		Name:       parameter.Name,
		Categories: definition.CategoryNames(parameter.Categories),
		Axes: []models.MapAxisInfo{
			axisInfo("X", parameter.Axes["x"]),
			axisInfo("Y", parameter.Axes["y"]),
			{Label: "Z", Address: parameter.Layout.Address, Unit: parameter.Unit, Formula: parameter.Conversion.Expression},
		},
		Rows:    len(decoded.Z),
		Decoded: decoded,
	}
	if view.Rows > 0 {
		view.Columns = len(decoded.Z[0])
	}
	return view, nil
}

func (MapService) Set(request models.MapSetRequest) (models.MapEditResult, error) {
	if err := request.Validate(); err != nil {
		return models.MapEditResult{}, err
	}
	definition, image, parameter, err := openMap(request.XDFPath, request.BINPath, request.Map)
	if err != nil {
		return models.MapEditResult{}, err
	}
	decoder, err := calibration.New(definition, image)
	if err != nil {
		return models.MapEditResult{}, err
	}
	var edit *types.CalibrationEditResult
	if request.UsesIndex() {
		edit, err = decoder.SetIndex(*parameter, request.Index, request.Value)
	} else {
		edit, err = decoder.SetCell(*parameter, request.Row, request.Column, request.Value)
	}
	if err != nil {
		return models.MapEditResult{}, err
	}
	if err := image.SaveAs(request.Output); err != nil {
		return models.MapEditResult{}, err
	}
	return models.MapEditResult{Edit: edit, Output: request.Output}, nil
}

func openMap(xdfPath, binPath, name string) (*types.MapDefinition, *binfile.Image, *types.MapParameter, error) {
	definition, err := xdf.ImportMapDefinition(xdfPath)
	if err != nil {
		return nil, nil, nil, err
	}
	image, err := binfile.Load(binPath)
	if err != nil {
		return nil, nil, nil, err
	}
	parameter, err := calibration.FindParameter(definition, name)
	if err != nil {
		return nil, nil, nil, err
	}
	return definition, image, parameter, nil
}

func axisInfo(label string, axis types.MapAxis) models.MapAxisInfo {
	info := models.MapAxisInfo{Label: label, Unit: axis.Unit, Formula: axis.Conversion.Expression}
	if axis.Layout != nil {
		info.Address = axis.Layout.Address
	}
	return info
}
