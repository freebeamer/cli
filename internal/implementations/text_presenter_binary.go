package implementations

import (
	"fmt"
	"strings"

	"github.com/freebeamer/cli/internal/models"
	"github.com/freebeamer/core/pkg/types"
)

func (p TextPresenter) Diff(changes []types.BinaryChange) error {
	fmt.Fprintln(p.Out, "OFFSET  ORIGINAL  CURRENT")
	for _, change := range changes {
		fmt.Fprintf(p.Out, "0x%08X  0x%02X      0x%02X\n", change.Offset, change.Original, change.Current)
	}
	_, err := fmt.Fprintf(p.Out, "Changed bytes: %d\n", len(changes))
	return err
}

func (p TextPresenter) Identity(identity types.ECUIdentity) error {
	fmt.Fprintf(p.Out,
		"Manufacturer: %s\nVendor: %s\nECU: %s\nEngine family: %s\nConfidence: %s\n",
		valueOr(identity.Manufacturer, "unknown"),
		valueOr(identity.ECUVendor, "unknown"),
		valueOr(identity.ECUFamily, "unknown"),
		valueOr(identity.Engine, "unknown"),
		identity.Confidence,
	)
	if len(identity.Software) > 0 {
		fmt.Fprintf(p.Out, "Software: %s\n", strings.Join(identity.Software, ", "))
	}
	return nil
}

func (p TextPresenter) Inspection(report models.InspectReport) error {
	out := p.Out
	fmt.Fprintf(out, "ROM:\n  size: %d\n  sha256: %x\n\n", report.ROMSize, report.ROMSHA256)
	fmt.Fprintln(out, "ECU:")
	identity := report.Identity
	if identity.ECUVendor == "" && identity.ECUFamily == "" {
		fmt.Fprintln(out, "  unknown")
	} else {
		fmt.Fprintf(out, "  %s\n", strings.TrimSpace(identity.ECUVendor+" "+identity.ECUFamily))
	}
	if identity.Engine != "" {
		fmt.Fprintf(out, "  %s\n", identity.Engine)
	}
	fmt.Fprintf(out, "  confidence: %s\n\n", identity.Confidence)

	xdf := report.XDF
	fmt.Fprintf(out, "XDF:\n  version: %s\n", xdf.Version)
	if xdf.Region == nil {
		fmt.Fprintln(out, "  region: not declared")
	} else {
		fmt.Fprintf(out, "  region: 0x%06X-0x%06X\n", xdf.Region.Start, xdf.Region.End)
	}
	fmt.Fprintf(out, "  categories: %d\n  tables: %d\n  flags: %d\n\n", xdf.Categories, xdf.Tables, xdf.Flags)

	fmt.Fprintln(out, "Compatibility:")
	fmt.Fprintf(out, "  XDF region fits BIN: %s\n", yesNo(report.RegionsFit))
	fmt.Fprintf(out, "  addressed maps in bounds: %d/%d\n", report.Tables-report.ValidationErrors, report.Tables)
	fmt.Fprintf(out, "  parse errors: 0\n  map validation errors: %d\n\n", report.ValidationErrors)

	fmt.Fprintln(out, "Checksums:")
	status := report.Checksum
	switch status.State {
	case models.ChecksumUnsupported:
		fmt.Fprintln(out, "  provider: none\n  status: unsupported")
	case models.ChecksumError:
		fmt.Fprintf(out, "  provider: %s\n  status: error (%v)\n", status.Provider, status.Err)
	default:
		fmt.Fprintf(out, "  provider: %s\n", status.Provider)
		fmt.Fprintf(out, "  status: %s (%d regions)\n", status.State, status.Regions)
	}
	return nil
}

func (p TextPresenter) Checksums(report models.ChecksumReport) error {
	fmt.Fprintf(p.Out, "Provider: %s\n", report.Provider)
	fmt.Fprintln(p.Out, "NAME  REGION  STORAGE  STORED  CALCULATED  STATUS")
	for _, result := range report.Results {
		status := "invalid"
		if result.Valid {
			status = "valid"
		}
		fmt.Fprintf(p.Out, "%s  0x%X-0x%X  0x%X  0x%X  0x%X  %s\n", result.Name, result.RegionStart, result.RegionEnd, result.StorageOffset, result.Stored, result.Calculated, status)
	}
	if report.Output != "" {
		fmt.Fprintf(p.Out, "Output: %s\n", report.Output)
	}
	return nil
}
