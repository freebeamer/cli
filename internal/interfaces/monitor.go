package interfaces

import (
	"context"
	"time"

	"github.com/freebeamer/cli/internal/models"
	"github.com/freebeamer/core/pkg/enet"
)

// MonitorService runs `mhd monitor`: it reads live data from the car
// until ctx is cancelled (an interrupt) or the requested count is
// reached, and delivers it to the relay.
type MonitorService interface {
	Run(ctx context.Context, options models.MonitorOptions, presenter MonitorPresenter) error
}

// DiagnosticLink is an open diagnostic connection to the car.
type DiagnosticLink interface {
	SendDiagnostic(request []byte, timeout time.Duration) ([]byte, error)
	Close() error
}

// AdapterConnector finds and opens a diagnostic link on an ENET adapter.
type AdapterConnector interface {
	Connect(ctx context.Context, host string, options enet.Options) (DiagnosticLink, models.LinkInfo, error)
}
