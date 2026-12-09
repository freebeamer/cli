package implementations

import (
	"context"

	"github.com/freebeamer/cli/internal/interfaces"
	"github.com/freebeamer/cli/internal/models"
	"github.com/freebeamer/core/pkg/enet"
)

// ENETConnector opens diagnostic links with pkg/enet's adapter search.
type ENETConnector struct{}

var _ interfaces.AdapterConnector = ENETConnector{}

func (ENETConnector) Connect(ctx context.Context, host string, options enet.Options) (interfaces.DiagnosticLink, models.LinkInfo, error) {
	link, err := enet.Connect(ctx, host, options)
	if err != nil {
		return nil, models.LinkInfo{}, err
	}
	return link, models.LinkInfo{
		Protocol:  link.Protocol,
		Port:      link.Port,
		Target:    link.Target,
		Responder: link.Responder,
		Scanned:   link.Scanned,
	}, nil
}
