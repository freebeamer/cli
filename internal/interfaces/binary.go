package interfaces

import (
	"github.com/freebeamer/cli/internal/models"
	"github.com/freebeamer/core/pkg/types"
)

// BinaryService analyses calibration binaries.
type BinaryService interface {
	Diff(request models.DiffRequest) ([]types.BinaryChange, error)
	Identify(path string) (types.ECUIdentity, error)
	Inspect(xdfPath, binPath string) (models.InspectReport, error)
}

// ChecksumService verifies and corrects binary checksums.
type ChecksumService interface {
	Verify(path string) (models.ChecksumReport, error)
	// Fix writes a corrected copy of input to output.
	Fix(input, output string) (models.ChecksumReport, error)
	// Status is the non-failing checksum summary used by inspect.
	Status(image []byte) models.ChecksumStatus
}
