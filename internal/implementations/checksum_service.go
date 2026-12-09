package implementations

import (
	"errors"

	"github.com/freebeamer/cli/internal/interfaces"
	"github.com/freebeamer/cli/internal/models"
	"github.com/freebeamer/core/pkg/binfile"
	"github.com/freebeamer/core/pkg/checksum"
	"github.com/freebeamer/core/pkg/checksum/bmw/mevd1726"
)

// ChecksumService verifies and corrects checksums with a pkg/checksum
// registry.
type ChecksumService struct {
	Registry *checksum.Registry
}

var _ interfaces.ChecksumService = (*ChecksumService)(nil)

// NewChecksumService registers every checksum provider the CLI supports.
func NewChecksumService() (*ChecksumService, error) {
	registry, err := checksum.NewRegistry(mevd1726.New())
	if err != nil {
		return nil, err
	}
	return &ChecksumService{Registry: registry}, nil
}

// ErrChecksumInvalid is returned by Verify, after the report, when any
// region's checksum does not match.
var ErrChecksumInvalid = errors.New("checksum verification failed")

func (s *ChecksumService) Verify(path string) (models.ChecksumReport, error) {
	image, err := binfile.Load(path)
	if err != nil {
		return models.ChecksumReport{}, err
	}
	provider, results, err := s.Registry.Verify(image.Bytes())
	if err != nil {
		return models.ChecksumReport{}, err
	}
	report := models.ChecksumReport{Provider: provider, Results: results}
	if !checksum.AllValid(results) {
		return report, ErrChecksumInvalid
	}
	return report, nil
}

func (s *ChecksumService) Fix(input, output string) (models.ChecksumReport, error) {
	image, err := binfile.Load(input)
	if err != nil {
		return models.ChecksumReport{}, err
	}
	provider, corrected, results, err := s.Registry.CorrectAndVerify(image.Bytes())
	if err != nil {
		return models.ChecksumReport{}, err
	}
	if uint64(len(corrected)) != image.Size() {
		return models.ChecksumReport{}, errors.New("checksum provider changed binary size")
	}
	if err := image.Write(0, corrected); err != nil {
		return models.ChecksumReport{}, err
	}
	if err := image.SaveAs(output); err != nil {
		return models.ChecksumReport{}, err
	}
	return models.ChecksumReport{Provider: provider, Results: results, Output: output}, nil
}

func (s *ChecksumService) Status(image []byte) models.ChecksumStatus {
	provider, results, err := s.Registry.Verify(image)
	switch {
	case errors.Is(err, checksum.ErrProviderNotFound):
		return models.ChecksumStatus{State: models.ChecksumUnsupported}
	case err != nil:
		return models.ChecksumStatus{Provider: provider, State: models.ChecksumError, Err: err}
	case checksum.AllValid(results):
		return models.ChecksumStatus{Provider: provider, State: models.ChecksumValid, Regions: len(results)}
	default:
		return models.ChecksumStatus{Provider: provider, State: models.ChecksumInvalid, Regions: len(results)}
	}
}
