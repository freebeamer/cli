package models

import (
	"errors"
	"fmt"
	"time"

	"github.com/freebeamer/core/pkg/enet"
	"github.com/freebeamer/core/pkg/telemetry"
)

// AdapterAddress is the ENET adapter to connect to.
type AdapterAddress struct {
	Host string
	Port int
}

// MonitorOptions configures `mhd monitor`.
type MonitorOptions struct {
	Adapter AdapterAddress

	// Target overrides the diagnostic target address, if set.
	Target      *uint16
	CapturePath string
	Source      uint
	Protocol    enet.Protocol
	HSFZSource  uint
	NoScan      bool

	DialTimeout    time.Duration
	RequestTimeout time.Duration
	Interval       time.Duration
	// Count is the number of samples to read (0 = until interrupted).
	Count int

	DeviceID       string
	UploadEndpoint string
	APIKey         string
	BufferFile     string
	QueueCapacity  int
	BufferMaxBytes int64
	OnSpoolFull    telemetry.OverflowPolicy
	StatusInterval time.Duration
	DrainTimeout   time.Duration
}

// Validate checks every option before anything is dialled or opened.
func (o MonitorOptions) Validate() error {
	if o.Source > 0xffff {
		return errors.New("mhd monitor: source must fit a 16-bit address")
	}
	if o.HSFZSource > 0xff {
		return errors.New("mhd monitor: --hsfz-source must fit one byte")
	}
	if o.DialTimeout <= 0 || o.RequestTimeout <= 0 || o.Interval < 0 || o.Count < 0 {
		return errors.New("mhd monitor: timeouts must be positive; interval and count must be non-negative")
	}
	if o.QueueCapacity < 0 || o.BufferMaxBytes < 0 || o.StatusInterval < 0 || o.DrainTimeout < 0 {
		return errors.New("mhd monitor: --queue-capacity, --buffer-max-bytes, --status-interval, and --drain-timeout must be non-negative")
	}
	if o.OnSpoolFull != telemetry.OverflowDrop && o.OnSpoolFull != telemetry.OverflowStop {
		return fmt.Errorf("mhd monitor: --on-spool-full must be %q or %q, got %q", telemetry.OverflowDrop, telemetry.OverflowStop, o.OnSpoolFull)
	}
	return nil
}

// LinkInfo describes the diagnostic link the adapter search found.
type LinkInfo struct {
	Protocol  enet.Protocol
	Port      int
	Target    uint16
	Responder uint16
	// Scanned reports whether the fallback search was needed.
	Scanned bool
}

// MonitorRow is one decoded sample as printed on stdout.
type MonitorRow struct {
	Timestamp time.Time
	Values    []float64
	Queued    bool
}
