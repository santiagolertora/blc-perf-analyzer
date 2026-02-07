# Non-Root Profiling Setup

This guide explains how to run blc-perf-analyzer without sudo using Linux capabilities.

## Quick Start

Run the system check:
```bash
blc-perf-analyzer doctor
```

This will show your current configuration and provide remediation steps if needed.

## Why CAP_PERFMON?

Running performance tools with full root access (sudo) is a security risk. Linux kernel 5.8+ introduced CAP_PERFMON, a capability that grants only the permissions needed for profiling, without full system access.

### Benefits:
- Reduced security risk
- No need for sudo in scripts
- Appropriate for production systems
- Audit-friendly (capability is logged)

## Setup Instructions

### Option 1: CAP_PERFMON (Recommended, Kernel 5.8+)

Grant the CAP_PERFMON capability to the binary:

```bash
# Find the binary location
which blc-perf-analyzer

# Grant capability
sudo setcap cap_perfmon=ep /usr/local/bin/blc-perf-analyzer

# Verify
getcap /usr/local/bin/blc-perf-analyzer
# Should output: /usr/local/bin/blc-perf-analyzer cap_perfmon=ep
```

Test without sudo:
```bash
blc-perf-analyzer --process systemd --duration 5
```

### Option 2: Adjust perf_event_paranoid (Less Secure)

If your kernel is older than 5.8 or you cannot use capabilities:

**Temporary (until reboot):**
```bash
sudo sysctl -w kernel.perf_event_paranoid=1
```

**Permanent:**
```bash
echo "kernel.perf_event_paranoid=1" | sudo tee -a /etc/sysctl.conf
sudo sysctl -p
```

### Option 3: CAP_SYS_ADMIN (Not Recommended)

CAP_SYS_ADMIN grants broad system access. Use only if CAP_PERFMON is unavailable:

```bash
sudo setcap cap_sys_admin=ep /usr/local/bin/blc-perf-analyzer
```

## Distribution-Specific Notes

### Ubuntu / Debian

```bash
# Install libcap2-bin for setcap/getcap
sudo apt-get install libcap2-bin

# Grant capability
sudo setcap cap_perfmon=ep $(which blc-perf-analyzer)
```

### RHEL / CentOS / Fedora

```bash
# libcap should be pre-installed
sudo setcap cap_perfmon=ep $(which blc-perf-analyzer)
```

### Arch Linux

```bash
# libcap should be pre-installed
sudo setcap cap_perfmon=ep $(which blc-perf-analyzer)
```

## Verification

Check system configuration:
```bash
blc-perf-analyzer doctor
```

Expected output when correctly configured:
```
System Configuration Check
==========================

Kernel:
  Version: 6.14.0-37-generic
  Supports CAP_PERFMON: true

Current Permissions:
  Running as root: false
  Has CAP_PERFMON: true
  Has CAP_SYS_ADMIN: false

System Settings:
  perf_event_paranoid: 2
  kptr_restrict: 1

Profiling Status:
  Status: OK
  You can run profiling commands without sudo
```

## Troubleshooting

### "Insufficient permissions" Error

Run doctor to diagnose:
```bash
blc-perf-analyzer doctor
```

Follow the remediation steps provided.

### Binary Update Lost Capabilities

Capabilities are attached to the binary file. If you replace the binary (e.g., after an upgrade), you must re-grant capabilities:

```bash
sudo setcap cap_perfmon=ep /usr/local/bin/blc-perf-analyzer
```

### Kernel Doesn't Support CAP_PERFMON

Kernels older than 5.8 don't have CAP_PERFMON. Use Option 2 (perf_event_paranoid) instead.

Check kernel version:
```bash
uname -r
```

### Permission Denied on perf.data

If you see "Permission denied" when accessing `/proc/sys/kernel/perf_event_paranoid`, the file system might be mounted read-only or you're in a container with restricted access.

Use Option 3 (run with sudo) in this case.

## Security Considerations

### CAP_PERFMON Access

CAP_PERFMON allows:
- Reading performance monitoring and observability data
- Profiling system-wide CPU activity
- Accessing kernel symbols

It does NOT allow:
- Modifying system configuration
- Accessing arbitrary memory
- Changing security policies

### Audit Trail

Capability usage is logged in system audit logs:
```bash
sudo ausearch -m CAPSET -ts recent
```

### Production Systems

For production systems:
1. Use CAP_PERFMON (not CAP_SYS_ADMIN)
2. Grant capability only to specific binary path
3. Verify capability with `getcap` after deployment
4. Document in security runbook

## CI/CD Integration

### Docker

In Dockerfile:
```dockerfile
FROM ubuntu:24.04

# Install libcap2-bin
RUN apt-get update && apt-get install -y libcap2-bin linux-tools-generic

# Copy binary
COPY blc-perf-analyzer /usr/local/bin/

# Grant capability
RUN setcap cap_perfmon=ep /usr/local/bin/blc-perf-analyzer

# Run as non-root user
USER appuser
```

### Kubernetes

Capabilities can be set in pod security context:
```yaml
apiVersion: v1
kind: Pod
spec:
  containers:
  - name: profiler
    securityContext:
      capabilities:
        add:
        - PERFMON
```

### Ansible

```yaml
- name: Grant CAP_PERFMON to blc-perf-analyzer
  community.general.capabilities:
    path: /usr/local/bin/blc-perf-analyzer
    capability: cap_perfmon=ep
    state: present
```

## See Also

- [Main README](../README.md) - General usage
- [Linux Capabilities Man Page](https://man7.org/linux/man-pages/man7/capabilities.7.html)
- [Kernel perf_event Documentation](https://www.kernel.org/doc/html/latest/admin-guide/perf-security.html)
