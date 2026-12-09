package implementations

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/freebeamer/cli/internal/interfaces"
	"github.com/freebeamer/cli/internal/models"
	"github.com/freebeamer/core/pkg/telemetry"
)

// pipeline is the delivery side of `mhd monitor`: queue -> spool ->
// uploader, plus the status reporter.
type pipeline struct {
	uploader       *telemetry.Uploader
	spool          *telemetry.Spool
	queue          *telemetry.AcquisitionQueue
	status         *telemetry.Status
	service        *telemetry.UploaderService
	presenter      interfaces.MonitorPresenter
	statusInterval time.Duration
}

func newPipeline(options models.MonitorOptions, presenter interfaces.MonitorPresenter) (*pipeline, error) {
	destinationID := telemetry.DestinationID(options.UploadEndpoint, options.APIKey)
	spoolPath, notice, err := telemetry.ResolveSpoolPath(options.BufferFile, destinationID)
	if err != nil {
		return nil, fmt.Errorf("mhd monitor: spool: %w", err)
	}
	if notice != "" {
		presenter.Notice(notice)
	}
	uploader := &telemetry.Uploader{Endpoint: options.UploadEndpoint, APIKey: options.APIKey, BufferPath: spoolPath}
	spool := &telemetry.Spool{Path: spoolPath, MaxBytes: options.BufferMaxBytes, OnFull: options.OnSpoolFull}
	status := telemetry.NewStatus()
	return &pipeline{
		uploader:       uploader,
		spool:          spool,
		queue:          telemetry.NewAcquisitionQueue(options.QueueCapacity),
		status:         status,
		service:        &telemetry.UploaderService{Uploader: uploader, Spool: spool, Status: status, Interval: options.Interval},
		presenter:      presenter,
		statusInterval: options.StatusInterval,
	}, nil
}

// start runs the spool writer, the uploader and (if enabled) the status
// reporter until ctx is cancelled; wg tracks them.
func (p *pipeline) start(ctx context.Context, wg *sync.WaitGroup) {
	wg.Add(2)
	go p.runSpoolWriter(ctx, wg)
	go func() {
		defer wg.Done()
		p.service.Run(ctx)
	}()
	if p.statusInterval > 0 {
		wg.Add(1)
		go p.runStatusReporter(ctx, wg)
	}
}

// push queues a sample without blocking and reports whether it fit.
func (p *pipeline) push(sample telemetry.Sample) bool {
	queued := p.queue.Push(sample)
	p.status.SetQueue(p.queue.Depth(), p.queue.OverflowCount())
	return queued
}

// runSpoolWriter drains the queue into the spool until ctx is cancelled,
// then drains whatever is still queued one last time (non-blocking), so a
// clean shutdown doesn't lose samples already accepted into the queue.
func (p *pipeline) runSpoolWriter(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	appendSample := func(sample telemetry.Sample) {
		if err := p.spool.Append(sample); err != nil {
			p.status.SetError(fmt.Sprintf("spool: %v", err))
		}
		p.status.SetSpool(p.pending(), p.spool.DroppedCount())
		p.queue.MarkHandled()
	}
	for {
		select {
		case <-ctx.Done():
			for {
				select {
				case sample := <-p.queue.C():
					appendSample(sample)
				default:
					return
				}
			}
		case sample := <-p.queue.C():
			appendSample(sample)
		}
	}
}

func (p *pipeline) pending() int {
	pending, err := p.spool.Pending()
	if err != nil {
		return -1
	}
	return pending
}

func (p *pipeline) runStatusReporter(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	ticker := time.NewTicker(p.statusInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.presenter.Status(p.status.Snapshot())
		}
	}
}

// waitForDrain polls until the queue is fully drained and the spool is
// empty, timeout elapses, or ctx is cancelled — giving a finite (--count)
// run a real chance to deliver before exiting, without hanging against an
// unreachable relay. It checks queue.Drained(), not Depth() == 0: the
// channel can read empty the instant its value is handed to the spool
// writer, before that sample is on disk (see AcquisitionQueue.Drained).
func (p *pipeline) waitForDrain(ctx context.Context, timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		pending, err := p.spool.Pending()
		if (err != nil || pending == 0) && p.queue.Drained() {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(20 * time.Millisecond):
		}
	}
}
