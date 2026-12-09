package commands

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"time"

	"github.com/freebeamer/cli/internal/interfaces"
	"github.com/freebeamer/cli/internal/models"
	"github.com/freebeamer/core/pkg/enet"
	"github.com/freebeamer/core/pkg/telemetry"
	"github.com/spf13/cobra"
)

func newMhdCommand(services interfaces.Services) *cobra.Command {
	group := newGroup("mhd", "Live data through an MHD (or compatible) ENET adapter")
	group.AddCommand(newMhdMonitorCommand(services))
	return group
}

// monitorFlags are the raw `mhd monitor` flag values; toOptions parses
// the ones that need more than a flag type into models.MonitorOptions.
type monitorFlags struct {
	options     models.MonitorOptions
	target      string
	protocol    string
	onSpoolFull string
}

func newMhdMonitorCommand(services interfaces.Services) *cobra.Command {
	var f monitorFlags
	cmd := &cobra.Command{
		Use:   "monitor [flags] HOST[:PORT]",
		Short: "Stream live data from the car as CSV and deliver it to a relay",
		Long: "Connects to the car through an ENET adapter (HSFZ on 6801 by default, " +
			"auto-detecting the protocol and searching other ports if needed), reads the " +
			"monitor exchange repeatedly and writes one CSV row per sample to stdout. " +
			"Samples are spooled to --buffer-file and uploaded to --upload-endpoint in the background.",
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			options, err := f.toOptions(args[0])
			if err != nil {
				return err
			}
			parent := cmd.Context()
			if parent == nil {
				parent = context.Background()
			}
			ctx, stop := signal.NotifyContext(parent, os.Interrupt)
			defer stop()
			presenter := services.MonitorPresenter(cmd.OutOrStdout(), cmd.ErrOrStderr())
			return services.Monitor().Run(ctx, options, presenter)
		},
	}
	o := &f.options
	flags := cmd.Flags()
	flags.StringVar(&f.target, "target", "", "diagnostic target override (decimal or 0x-prefixed; requires vehicle evidence)")
	flags.StringVar(&o.CapturePath, "capture-file", "", "new private JSONL file for raw monitor replies and request timing")
	flags.UintVar(&o.Source, "source", 0x0E00, "this client's own DoIP logical source address")
	flags.StringVar(&f.protocol, "protocol", "auto", "diagnostic protocol: auto (detect), hsfz (BMW F-series ENET, port 6801) or doip (ISO 13400)")
	flags.UintVar(&o.HSFZSource, "hsfz-source", 0xF4, "this client's own HSFZ tester address")
	flags.BoolVar(&o.NoScan, "no-scan", false, "only try the given/default port; don't fall back to scanning the adapter's other ports")
	flags.DurationVar(&o.DialTimeout, "dial-timeout", 2*time.Second, "TCP dial timeout")
	flags.DurationVar(&o.RequestTimeout, "timeout", time.Second, "per-request timeout")
	flags.DurationVar(&o.Interval, "interval", 100*time.Millisecond, "delay between samples")
	flags.IntVar(&o.Count, "count", 0, "number of samples to read (0 = run until interrupted)")
	flags.StringVar(&o.DeviceID, "device-id", defaultDeviceID(), "identifies this device to the relay API")
	flags.StringVar(&o.UploadEndpoint, "upload-endpoint", "", "relay API URL to POST samples to (empty = buffer only)")
	flags.StringVar(&o.APIKey, "api-key", "", "client API key for --upload-endpoint (defaults to $FREEBEAMER_RELAY_API_KEY)")
	flags.StringVar(&o.BufferFile, "buffer-file", "mhd-buffer.jsonl", "local file to buffer samples in when the relay API isn't reachable")
	flags.IntVar(&o.QueueCapacity, "queue-capacity", telemetry.DefaultQueueCapacity, "capacity of the in-memory acquisition queue between reads and the durable spool")
	flags.Int64Var(&o.BufferMaxBytes, "buffer-max-bytes", telemetry.DefaultSpoolMaxBytes, "maximum size in bytes of the on-disk buffer/spool file")
	flags.StringVar(&f.onSpoolFull, "on-spool-full", string(telemetry.OverflowDrop), "behavior once --buffer-max-bytes is reached: drop (drop new samples, keep recording, count the drops) or stop (stop recording)")
	flags.DurationVar(&o.StatusInterval, "status-interval", 5*time.Second, "how often to print a delivery status line to stderr (0 disables it)")
	flags.DurationVar(&o.DrainTimeout, "drain-timeout", 10*time.Second, "on normal completion (--count reached, not interrupted), how long to wait for the spool to finish delivering before exiting")
	return cmd
}

func (f monitorFlags) toOptions(address string) (models.MonitorOptions, error) {
	options := f.options
	if options.APIKey == "" {
		// Read here, not as the flag default, so --help never prints it.
		options.APIKey = os.Getenv("FREEBEAMER_RELAY_API_KEY")
	}
	options.OnSpoolFull = telemetry.OverflowPolicy(f.onSpoolFull)
	protocol, err := enet.ParseProtocol(f.protocol)
	if err != nil {
		return options, fmt.Errorf("mhd monitor: %w", err)
	}
	options.Protocol = protocol
	if f.target != "" {
		target, err := strconv.ParseUint(f.target, 0, 16)
		if err != nil {
			return options, fmt.Errorf("mhd monitor: invalid target: %w", err)
		}
		value := uint16(target)
		options.Target = &value
	}
	if err := options.Validate(); err != nil {
		return options, err
	}
	adapter, err := models.ParseAdapterAddress(address)
	if err != nil {
		return options, fmt.Errorf("mhd monitor: %w", err)
	}
	options.Adapter = adapter
	return options, nil
}

// defaultDeviceID falls back to the machine's hostname, so samples are
// attributable to a device even when --device-id isn't set explicitly.
func defaultDeviceID() string {
	hostname, err := os.Hostname()
	if err != nil {
		return ""
	}
	return hostname
}
