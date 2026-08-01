# Compare Mode - Implementation Plan

## Goal
Compare two profiling runs to identify performance differences (regressions or improvements).

## Usage
```bash
blc-perf-analyzer compare <run-before> <run-after>
```

## Implementation Strategy

### 1. New Subcommand Structure
Add `compare` subcommand to CLI:
```go
var compareCmd = &cobra.Command{
    Use:   "compare <run-a> <run-b>",
    Short: "Compare two profiling runs",
    Args:  cobra.ExactArgs(2),
    RunE:  runCompare,
}
```

### 2. Data Loading
- Read summary.json from both directories
- Parse top functions, syscalls, kernel/userland distribution
- Handle missing files gracefully

### 3. Comparison Logic
Create `internal/compare/` package:
- `LoadRun(dir string) (*RunData, error)` - Load analysis results
- `CompareRuns(a, b *RunData) *Comparison` - Compute differences
- `GenerateReport(comp *Comparison, format string)` - Output results

### 4. Metrics to Compare
- Top functions (added, removed, changed percentage)
- Syscall distribution changes
- Kernel vs userland ratio shift
- Total samples difference
- Thread count changes

### 5. Output Formats
- Text (console, human-readable)
- JSON (machine-readable)
- HTML (visual side-by-side)

### 6. Color Coding
- Red: Regression (higher CPU usage)
- Green: Improvement (lower CPU usage)
- Yellow: Neutral/small change
- Gray: No change

## Files to Create
- `internal/compare/compare.go` - Core comparison logic
- `internal/compare/compare_test.go` - Unit tests
- `cmd/blc-perf-analyzer/compare.go` - Subcommand implementation
- `docs/COMPARE_MODE.md` - User documentation

## Example Output
```
Comparison: run-before vs run-after
=====================================

Overall:
  Total Samples: 45,234 → 38,901 (-14.0%) [IMPROVED]
  Duration: 60s → 60s
  Userland: 65.3% → 58.2% (-7.1pp) [IMPROVED]
  Kernel: 32.1% → 39.8% (+7.7pp) [REGRESSED]

Top Function Changes:
  1. pthread_mutex_lock: 15.2% → 8.3% (-45.4%) [IMPROVED]
  2. do_syscall_64: 7.3% → 12.1% (+65.8%) [REGRESSED]
  3. _int_malloc: 8.7% → 9.2% (+5.7%) [NEUTRAL]

New Functions (not in before):
  - new_function: 2.1%

Removed Functions (not in after):
  - old_function: 1.8%
```

## Testing Plan
1. Create two test runs with known differences
2. Verify comparison accuracy
3. Test edge cases (missing files, different durations)
4. Validate output formats

## Time Estimate
2-3 days for complete implementation and testing.
