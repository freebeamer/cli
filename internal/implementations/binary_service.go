package implementations

import (
	"fmt"

	"github.com/freebeamer/cli/internal/interfaces"
	"github.com/freebeamer/cli/internal/models"
	"github.com/freebeamer/core/pkg/binfile"
	"github.com/freebeamer/core/pkg/calibration"
	"github.com/freebeamer/core/pkg/identify"
	"github.com/freebeamer/core/pkg/types"
	"github.com/freebeamer/core/pkg/xdf"
)

// BinaryService diffs, identifies and inspects binaries.
type BinaryService struct {
	Checksums interfaces.ChecksumService
}

var _ interfaces.BinaryService = BinaryService{}

func (BinaryService) Diff(request models.DiffRequest) ([]types.BinaryChange, error) {
	oldImage, err := binfile.Load(request.OldPath)
	if err != nil {
		return nil, err
	}
	newImage, err := binfile.Load(request.NewPath)
	if err != nil {
		return nil, err
	}
	changes, err := binfile.DiffBytes(oldImage.Bytes(), newImage.Bytes())
	if err != nil {
		return nil, err
	}
	if request.XDFPath != "" {
		if _, err := xdf.Load(request.XDFPath); err != nil {
			return nil, err
		}
	}
	return changes, nil
}

func (BinaryService) Identify(path string) (types.ECUIdentity, error) {
	image, err := binfile.Load(path)
	if err != nil {
		return types.ECUIdentity{}, err
	}
	return identify.Identify(image.Bytes()), nil
}

func (s BinaryService) Inspect(xdfPath, binPath string) (models.InspectReport, error) {
	definition, err := xdf.Load(xdfPath)
	if err != nil {
		return models.InspectReport{}, fmt.Errorf("load XDF: %w", err)
	}
	image, err := binfile.Load(binPath)
	if err != nil {
		return models.InspectReport{}, fmt.Errorf("load BIN: %w", err)
	}
	document, err := (xdf.Converter{}).Convert(definition, xdfPath)
	if err != nil {
		return models.InspectReport{}, fmt.Errorf("convert XDF: %w", err)
	}
	decoder, err := calibration.New(document, image)
	if err != nil {
		return models.InspectReport{}, err
	}
	return models.InspectReport{
		ROMSize:          image.Size(),
		ROMSHA256:        image.SHA256(),
		Identity:         identify.Identify(image.Bytes()),
		XDF:              summarizeXDF(definition),
		RegionsFit:       definition.RegionsFit(image.Size()),
		Tables:           len(definition.Tables),
		ValidationErrors: len(decoder.Validate()),
		Checksum:         s.Checksums.Status(image.Bytes()),
	}, nil
}
