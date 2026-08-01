package compare

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// GenerateTextReport creates a human-readable comparison report
func GenerateTextReport(comp *Comparison, w io.Writer) error {
	var buf bytes.Buffer

	buf.WriteString("Performance Comparison Report\n")
	buf.WriteString("=============================\n\n")

	buf.WriteString(fmt.Sprintf("Before: %s\n", comp.Before.Directory))
	buf.WriteString(fmt.Sprintf("After:  %s\n\n", comp.After.Directory))

	// Overall metrics
	buf.WriteString("Overall Metrics:\n")
	buf.WriteString(fmt.Sprintf("  Total Samples: %d → %d (%+.1f%%)",
		comp.Before.TotalSamples, comp.After.TotalSamples, comp.SamplesPct))
	
	if comp.SamplesPct < -5.0 {
		buf.WriteString(" [IMPROVED]\n")
	} else if comp.SamplesPct > 5.0 {
		buf.WriteString(" [REGRESSED]\n")
	} else {
		buf.WriteString("\n")
	}

	buf.WriteString(fmt.Sprintf("  Duration: %ds → %ds\n",
		comp.Before.Duration, comp.After.Duration))
	
	buf.WriteString(fmt.Sprintf("  Userland: %.1f%% → %.1f%% (%+.1fpp)",
		comp.Before.UserlandPct, comp.After.UserlandPct, comp.UserlandDiff))
	
	if comp.UserlandDiff < -5.0 {
		buf.WriteString(" [IMPROVED]\n")
	} else if comp.UserlandDiff > 5.0 {
		buf.WriteString(" [REGRESSED]\n")
	} else {
		buf.WriteString("\n")
	}

	buf.WriteString(fmt.Sprintf("  Kernel: %.1f%% → %.1f%% (%+.1fpp)",
		comp.Before.KernelPct, comp.After.KernelPct, comp.KernelDiff))
	
	if comp.KernelDiff < -5.0 {
		buf.WriteString(" [IMPROVED]\n")
	} else if comp.KernelDiff > 5.0 {
		buf.WriteString(" [REGRESSED]\n")
	} else {
		buf.WriteString("\n")
	}

	// Function changes
	if len(comp.FunctionChanges) > 0 {
		buf.WriteString("\nTop Function Changes:\n")
		
		maxShow := 15
		if len(comp.FunctionChanges) < maxShow {
			maxShow = len(comp.FunctionChanges)
		}

		for i := 0; i < maxShow; i++ {
			change := comp.FunctionChanges[i]
			buf.WriteString(fmt.Sprintf("  %2d. %-40s %6.2f%% → %6.2f%% (%+.1f%%)",
				i+1, truncateName(change.Name, 40),
				change.BeforePct, change.AfterPct, change.PercentChange))

			switch change.Status {
			case StatusImproved:
				buf.WriteString(" [IMPROVED]\n")
			case StatusRegressed:
				buf.WriteString(" [REGRESSED]\n")
			default:
				buf.WriteString("\n")
			}
		}
	}

	// New functions
	if len(comp.NewFunctions) > 0 {
		buf.WriteString("\nNew Functions (not in before):\n")
		maxNew := 10
		if len(comp.NewFunctions) < maxNew {
			maxNew = len(comp.NewFunctions)
		}
		for i := 0; i < maxNew; i++ {
			f := comp.NewFunctions[i]
			buf.WriteString(fmt.Sprintf("  - %-40s %6.2f%%\n",
				truncateName(f.Name, 40), f.Percentage))
		}
	}

	// Removed functions
	if len(comp.RemovedFunctions) > 0 {
		buf.WriteString("\nRemoved Functions (not in after):\n")
		maxRem := 10
		if len(comp.RemovedFunctions) < maxRem {
			maxRem = len(comp.RemovedFunctions)
		}
		for i := 0; i < maxRem; i++ {
			f := comp.RemovedFunctions[i]
			buf.WriteString(fmt.Sprintf("  - %-40s %6.2f%%\n",
				truncateName(f.Name, 40), f.Percentage))
		}
	}

	_, err := w.Write(buf.Bytes())
	return err
}

// GenerateJSONReport creates a machine-readable comparison report
func GenerateJSONReport(comp *Comparison, w io.Writer) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(comp)
}

// truncateName shortens function names to fit display width
func truncateName(name string, maxLen int) string {
	if len(name) <= maxLen {
		return name
	}
	
	// Try to keep function name readable by truncating middle
	if strings.Contains(name, "::") {
		parts := strings.Split(name, "::")
		if len(parts) > 1 {
			lastPart := parts[len(parts)-1]
			if len(lastPart) < maxLen-3 {
				return "..." + lastPart
			}
		}
	}
	
	return name[:maxLen-3] + "..."
}
