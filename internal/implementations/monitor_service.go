package implementations

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/freebeamer/cli/internal/interfaces"
	"github.com/freebeamer/cli/internal/models"
	"github.com/freebeamer/core/pkg/enet"
	"github.com/freebeamer/core/pkg/telemetry"
)

// MonitorService connects to the car through an ENET adapter, repeatedly
// issues the MHD monitor exchange and hands each sample to the relay
// pipeline (see docs/mhd-live-monitor-v0-plan.md).
//
// Acquisition (reading the adapter) is decoupled from delivery (uploading
// to the relay) — see docs/live-data-and-vehicle-mapping-plan.md's
// Phase 3 section: a slow or unreachable relay must never stall the next
// scheduled read. The sample loop (monitor_sampler.go) only pushes into
// an in-memory telemetry.AcquisitionQueue; background stages
// (monitor_pipeline.go) move the queue into an on-disk telemetry.Spool
// and upload the spool with retry/backoff, and a periodic status line
// reports progress.
type MonitorService struct {
	Connector interfaces.AdapterConnector
}

var _ interfaces.MonitorService = MonitorService{}

// Run returns when options.Count samples were read (after waiting up to
// options.DrainTimeout for delivery), or when ctx is cancelled.
func (s MonitorService) Run(ctx context.Context, options models.MonitorOptions, presenter interfaces.MonitorPresenter) error {
	if err := options.Validate(); err != nil {
		return err
	}
	capture, closeCapture, err := openCapture(options.CapturePath)
	if err != nil {
		return err
	}
	defer closeCapture()

	pipeline, err := newPipeline(options, presenter)
	if err != nil {
		return err
	}
	version, negotiationErr := pipeline.uploader.Negotiate()
	if negotiationErr != nil {
		version = telemetry.ContractVersion
		presenter.Notice("relay capabilities unavailable; preserving v2 identity and buffering until support is verified")
	}
	presenter.Notice(fmt.Sprintf("telemetry version %d", version))
	session, err := telemetry.NewSession()
	if err != nil {
		return err
	}

	link, info, err := s.Connector.Connect(context.Background(), options.Adapter.Host, connectOptions(options, presenter))
	if err != nil {
		return fmt.Errorf("mhd monitor: %w", err)
	}
	defer link.Close()
	if info.Scanned {
		presenter.Notice(fmt.Sprintf("adapter found by fallback scan on port %d; pass HOST:%d next time to skip the scan", info.Port, info.Port))
	}
	presenter.Notice(fmt.Sprintf("%s on port %d, diagnostic target 0x%04X (vehicle compatibility unverified)", info.Protocol, info.Port, info.Target))
	if capture != nil {
		record := map[string]any{"type": "routing", "format_version": 1, "timestamp": time.Now().UTC(), "protocol": string(info.Protocol), "port": info.Port, "source": options.Source, "responder": info.Responder, "target": info.Target, "target_override": options.Target != nil}
		if err := capture.Encode(record); err != nil {
			return fmt.Errorf("mhd monitor: capture: %w", err)
		}
	}

	background, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	defer func() {
		cancel()
		wg.Wait()
	}()
	pipeline.start(background, &wg)

	sampler := sampler{
		link:      link,
		options:   options,
		pipeline:  pipeline,
		presenter: presenter,
		capture:   capture,
		version:   version,
		session:   &session,
	}
	interrupted, err := sampler.run(ctx)
	if err != nil {
		return err
	}
	if !interrupted && options.DrainTimeout > 0 {
		pipeline.waitForDrain(ctx, options.DrainTimeout)
	}
	return nil
}

func connectOptions(options models.MonitorOptions, presenter interfaces.MonitorPresenter) enet.Options {
	return enet.Options{
		Port:         options.Adapter.Port,
		Protocol:     options.Protocol,
		DoIPSource:   uint16(options.Source),
		HSFZSource:   byte(options.HSFZSource),
		Target:       options.Target,
		DialTimeout:  options.DialTimeout,
		ProbeTimeout: options.RequestTimeout,
		NoScan:       options.NoScan,
		Log:          presenter.Notice,
	}
}

// openCapture creates the private JSONL capture file; it refuses to
// overwrite an existing one.
func openCapture(path string) (*json.Encoder, func(), error) {
	if path == "" {
		return nil, func() {}, nil
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, nil, fmt.Errorf("mhd monitor: capture: %w", err)
	}
	return json.NewEncoder(file), func() { file.Close() }, nil
}
