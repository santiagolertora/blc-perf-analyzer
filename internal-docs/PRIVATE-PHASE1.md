# PRIVATE - Phase 1 Roadmap

Do not commit this file. Local planning only.

## Compare Mode
**Status:** Not started
**Priority:** High

Delta analysis between two profiling runs.

```bash
blc-perf-analyzer compare run-before/ run-after/
```

Features:
- Top functions delta
- Syscall changes
- Kernel/userland distribution shifts
- JSON diff output
- HTML report with side-by-side comparison

Implementation:
- New `compare` subcommand
- Parser for existing result directories
- Diff algorithm for function lists
- Percentage change calculations
- Color-coded output (red = regression, green = improvement)

## Non-root CAP_PERFMON
**Status:** Not started
**Priority:** High

Enable profiling without sudo using Linux capabilities.

Features:
- Doctor mode to validate system permissions
- Guide for setting up CAP_PERFMON
- Fallback messaging if permissions insufficient
- Documentation per distro

Implementation:
- Check for CAP_PERFMON capability
- Provide setup instructions
- Graceful degradation

## Symbol Resolution Improvements
**Status:** Not started
**Priority:** Medium

Better handling of stripped binaries and missing debug symbols.

Features:
- Automatic detection of missing symbols
- Installation guide per distro (Ubuntu, Debian, RHEL, etc.)
- Symbol server support (optional)
- Fallback to addr2line

Implementation:
- Count unknown symbols in results
- Detect distro
- Generate specific installation command
- Add to summary recommendations
