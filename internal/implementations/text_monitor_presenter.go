package implementations

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/freebeamer/cli/internal/interfaces"
	"github.com/freebeamer/cli/internal/models"
	"github.com/freebeamer/core/pkg/telemetry"
)

// TextMonitorPresenter writes `mhd monitor` CSV rows to Out and notices
// and status lines, prefixed "mhd monitor: ", to Err.
type TextMonitorPresenter struct {
	Out io.Writer
	Err io.Writer
}

var _ interfaces.MonitorPresenter = TextMonitorPresenter{}

func (p TextMonitorPresenter) Notice(message string) {
	fmt.Fprintln(p.Err, "mhd monitor: "+message)
}

func (p TextMonitorPresenter) Header(fieldNames []string) {
	fmt.Fprintf(p.Out, "timestamp,%s,queue-status\n", strings.Join(fieldNames, ","))
}

func (p TextMonitorPresenter) Row(row models.MonitorRow) {
	values := make([]string, len(row.Values))
	for i, v := range row.Values {
		values[i] = strconv.FormatFloat(v, 'f', -1, 64)
	}
	status := "queued"
	if !row.Queued {
		status = "queue-dropped"
	}
	fmt.Fprintf(p.Out, "%s,%s,%s\n", row.Timestamp.Format(time.RFC3339Nano), strings.Join(values, ","), status)
}

func (p TextMonitorPresenter) Status(snap telemetry.StatusSnapshot) {
	lastFresh := "never"
	if !snap.LastFreshSampleAt.IsZero() {
		lastFresh = fmt.Sprintf("%s (%s ago)", snap.LastFreshSampleAt.Format(time.RFC3339), time.Since(snap.LastFreshSampleAt).Round(100*time.Millisecond))
	}
	catchup := "-"
	if snap.CatchupInProgress {
		catchup = fmt.Sprintf("%.0f%%", snap.CatchupProgress*100)
	}
	errSuffix := ""
	if snap.LastError != "" {
		errSuffix = fmt.Sprintf(" error=%q", snap.LastError)
	}
	fmt.Fprintf(p.Err, "mhd monitor: rate=%.1fHz queued=%d spooled=%d upload=%s catchup=%s last_fresh=%s dropped_queue=%d dropped_spool=%d%s\n",
		snap.AcquisitionRateHz, snap.QueueDepth, snap.SpoolPending, snap.UploadState, catchup, lastFresh, snap.QueueDropped, snap.SpoolDropped, errSuffix)
}
