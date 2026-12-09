package interfaces

import "io"

// Presenter renders every non-streaming command result.
type Presenter interface {
	DefinitionPresenter
	MapPresenter
	MapdefPresenter
	BinaryPresenter
}

// Services is what the commands depend on: the use cases, and presenters
// bound to the command's output streams.
type Services interface {
	Definitions() DefinitionService
	Maps() MapService
	Mapdefs() MapdefService
	Binaries() BinaryService
	Checksums() ChecksumService
	Monitor() MonitorService
	Presenter(out io.Writer) Presenter
	MonitorPresenter(out, errOut io.Writer) MonitorPresenter
}
