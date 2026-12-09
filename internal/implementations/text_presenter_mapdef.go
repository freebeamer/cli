package implementations

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/freebeamer/cli/internal/models"
	"github.com/freebeamer/core/pkg/mapdef"
)

func (p TextPresenter) MapdefValidation(result models.MapdefValidation) error {
	if len(result.Violations) > 0 {
		fmt.Fprintf(p.Out, "Invalid: %d schema violation(s)\n", len(result.Violations))
		for _, violation := range result.Violations {
			fmt.Fprintf(p.Out, "  %s: %s\n", valueOr(violation.Pointer, "/"), violation.Message)
		}
		return nil
	}
	_, err := fmt.Fprintf(p.Out, "Valid: %d parameters\n", result.Parameters)
	return err
}

func (p TextPresenter) MapdefMigrated(result models.MapdefMigration) error {
	_, err := fmt.Fprintf(p.Out, "Migrated %s -> %s\nOutput: %s\n", result.From, result.To, result.Output)
	return err
}

func (p TextPresenter) SharingReview(review mapdef.SharingReview, asJSON bool) error {
	if asJSON {
		encoder := json.NewEncoder(p.Out)
		encoder.SetIndent("", "  ")
		return encoder.Encode(review)
	}
	fmt.Fprintf(p.Out, "Sharing review: %s\n", review.Severity)
	fmt.Fprintf(p.Out, "  redistribution: %s (your own unverified assertion)\n", review.Redistribution)
	fmt.Fprintf(p.Out, "  licence:        %s\n", valueOr(review.License, "—"))
	fmt.Fprintf(p.Out, "  author:         %s\n", valueOr(review.Author, "—"))
	fmt.Fprintf(p.Out, "  source:         %s\n", valueOr(review.Source, "—"))
	fmt.Fprintf(p.Out, "  source sha256:  %s\n", valueOr(review.SourceSHA256, "—"))
	if review.EmbeddedSource != nil {
		fmt.Fprintf(p.Out, "  embedded source: %s, %d bytes — sharing this file shares that source verbatim\n",
			review.EmbeddedSource.Format, review.EmbeddedSource.Bytes)
	} else {
		fmt.Fprintf(p.Out, "  embedded source: none\n")
	}
	if len(review.FreeTextFields) > 0 {
		fmt.Fprintf(p.Out, "  check for personal/vehicle data in: %s\n", strings.Join(review.FreeTextFields, ", "))
	}
	for _, reason := range review.Reasons {
		fmt.Fprintf(p.Out, "  - %s\n", reason)
	}
	_, err := fmt.Fprintln(p.Out, "This is engineering diligence, not legal advice; conversion grants no licence.")
	return err
}

func (p TextPresenter) SourceStripped(result models.MapdefStripResult) error {
	if result.Removed == nil {
		fmt.Fprintf(p.Out, "No embedded source to remove.\nOutput: %s\n", result.Output)
	} else {
		fmt.Fprintf(p.Out, "Removed embedded %s source (%d bytes); sourceSha256 retained.\nOutput: %s\n", result.Removed.Format, result.Removed.Bytes, result.Output)
	}
	_, err := fmt.Fprintln(p.Out, "Stripping does not make this definition shareable; its parameters can still derive from protected source material.")
	return err
}
