package implementations

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/freebeamer/cli/internal/interfaces"
	"github.com/freebeamer/cli/internal/models"
	"github.com/freebeamer/core/pkg/mhd"
	"github.com/freebeamer/core/pkg/telemetry"
)

// sampler is MonitorService's acquisition loop: read, decode, capture,
// queue, print, wait.
type sampler struct {
	link      interfaces.DiagnosticLink
	options   models.MonitorOptions
	pipeline  *pipeline
	presenter interfaces.MonitorPresenter
	capture   *json.Encoder
	version   int
	session   *telemetry.Session
}

// run reads samples until the count is reached or ctx is cancelled, and
// reports whether it was cancelled.
func (s *sampler) run(ctx context.Context) (interrupted bool, err error) {
	names := make([]string, len(mhd.Fields))
	for i, field := range mhd.Fields {
		names[i] = field.Name
	}
	s.presenter.Header(names)

	count := s.options.Count
	for sample := 0; count == 0 || sample < count; sample++ {
		if ctx.Err() != nil {
			return true, nil
		}
		if err := s.readOne(sample); err != nil {
			return false, err
		}
		if s.options.Interval > 0 && (count == 0 || sample < count-1) {
			select {
			case <-time.After(s.options.Interval):
			case <-ctx.Done():
				return true, nil
			}
		}
	}
	return false, nil
}

func (s *sampler) readOne(sample int) error {
	started := time.Now()
	reply, readErr := s.link.SendDiagnostic(mhd.MonitorRequest, s.options.RequestTimeout)
	elapsed := time.Since(started)
	values, err := mhd.DecodeMonitorReply(reply)
	if readErr != nil {
		err = readErr
	}
	if s.capture != nil {
		record := map[string]any{"type": "exchange", "sequence": sample, "started_at": started.UTC(), "elapsed_ns": elapsed.Nanoseconds(), "request_hex": hex.EncodeToString(mhd.MonitorRequest), "reply_hex": hex.EncodeToString(reply)}
		if err != nil {
			record["error"] = err.Error()
		}
		if captureErr := s.capture.Encode(record); captureErr != nil {
			return fmt.Errorf("mhd monitor: capture: %w", captureErr)
		}
	}
	if err != nil {
		return fmt.Errorf("mhd monitor: read: %w", err)
	}

	now := time.Now()
	s.pipeline.status.RecordAcquired(now)
	reading := telemetry.NewSample(s.options.DeviceID, now, values)
	if s.version == telemetry.ContractVersion {
		sequence := uint64(sample)
		reading.Version = s.version
		reading.Session = s.session
		reading.Sequence = &sequence
	}
	if err := reading.Validate(); err != nil {
		return err
	}
	queued := s.pipeline.push(reading)

	row := models.MonitorRow{Timestamp: now, Values: make([]float64, len(values)), Queued: queued}
	for i, v := range values {
		row.Values[i] = v.Value
	}
	s.presenter.Row(row)
	return nil
}
