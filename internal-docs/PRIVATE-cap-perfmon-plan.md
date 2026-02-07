# CAP_PERFMON Implementation Plan

## Goal
Enable profiling without root/sudo using Linux capabilities (CAP_PERFMON).
Provide clear guidance when permissions are insufficient.

## Background
Linux kernel 5.8+ introduced CAP_PERFMON capability that allows perf profiling
without full root access. This is safer and more appropriate for production systems.

## Implementation

### 1. Capability Detection
Check if binary has CAP_PERFMON capability:
```go
// Check if current process has CAP_PERFMON
func HasCapPerfmon() bool
```

### 2. Doctor Mode
New subcommand to validate system configuration:
```bash
blc-perf-analyzer doctor
```

Output:
- Kernel version and CAP_PERFMON support
- Current perf_event_paranoid setting
- Binary capabilities status
- Remediation steps if needed

### 3. Enhanced Error Messages
When capture fails due to permissions:
- Detect the specific permission issue
- Provide actionable remediation
- Show distribution-specific commands

### 4. Setup Guide
Per-distribution commands to grant CAP_PERFMON:

**Ubuntu/Debian:**
```bash
sudo setcap cap_perfmon=ep /usr/local/bin/blc-perf-analyzer
```

**RHEL/Fedora:**
```bash
sudo setcap cap_perfmon=ep /usr/local/bin/blc-perf-analyzer
```

**Generic (kernel.perf_event_paranoid):**
```bash
sudo sysctl -w kernel.perf_event_paranoid=2
```

## Files to Create/Modify

1. `internal/capabilities/capabilities.go` - Capability checking
2. `internal/capabilities/capabilities_linux.go` - Linux-specific implementation
3. `internal/capabilities/capabilities_other.go` - Stub for non-Linux
4. `cmd/blc-perf-analyzer/doctor.go` - Doctor subcommand
5. `docs/NON_ROOT_SETUP.md` - Setup guide

## Testing
- Verify detection works with and without CAP_PERFMON
- Test on kernel < 5.8 (fallback behavior)
- Test doctor command output
- Validate setup instructions on Ubuntu 24.04

## Time Estimate
1-2 days for complete implementation and testing.
