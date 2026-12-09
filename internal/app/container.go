// Package app is the composition root: the only place concrete
// implementations are chosen and wired to the interfaces the commands use.
package app

import (
	"io"

	"github.com/freebeamer/cli/internal/implementations"
	"github.com/freebeamer/cli/internal/interfaces"
)

// Container holds the CLI's services.
type Container struct {
	definitions interfaces.DefinitionService
	maps        interfaces.MapService
	mapdefs     interfaces.MapdefService
	binaries    interfaces.BinaryService
	checksums   interfaces.ChecksumService
	monitor     interfaces.MonitorService
}

var _ interfaces.Services = (*Container)(nil)

// NewContainer wires the production implementations.
func NewContainer() (*Container, error) {
	checksums, err := implementations.NewChecksumService()
	if err != nil {
		return nil, err
	}
	return &Container{
		definitions: implementations.DefinitionService{},
		maps:        implementations.MapService{},
		mapdefs:     implementations.MapdefService{},
		binaries:    implementations.BinaryService{Checksums: checksums},
		checksums:   checksums,
		monitor:     implementations.MonitorService{Connector: implementations.ENETConnector{}},
	}, nil
}

func (c *Container) Definitions() interfaces.DefinitionService { return c.definitions }
func (c *Container) Maps() interfaces.MapService               { return c.maps }
func (c *Container) Mapdefs() interfaces.MapdefService         { return c.mapdefs }
func (c *Container) Binaries() interfaces.BinaryService        { return c.binaries }
func (c *Container) Checksums() interfaces.ChecksumService     { return c.checksums }
func (c *Container) Monitor() interfaces.MonitorService        { return c.monitor }

func (c *Container) Presenter(out io.Writer) interfaces.Presenter {
	return implementations.TextPresenter{Out: out}
}

func (c *Container) MonitorPresenter(out, errOut io.Writer) interfaces.MonitorPresenter {
	return implementations.TextMonitorPresenter{Out: out, Err: errOut}
}
