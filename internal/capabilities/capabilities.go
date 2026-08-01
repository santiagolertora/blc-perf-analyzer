package capabilities

import "os"

// Capability represents a Linux capability
type Capability string

const (
	CapPerfmon Capability = "cap_perfmon"
	CapSysAdmin Capability = "cap_sys_admin"
)

// Status represents the permission status of the system
type Status struct {
	HasCapPerfmon     bool
	HasCapSysAdmin    bool
	IsRoot            bool
	PerfEventParanoid int
	KptrRestrict      int
	KernelVersion     string
	SupportsCapPerfmon bool
}

// Check returns the current capability status
func Check() (*Status, error) {
	return checkCapabilities()
}

// CanProfile returns true if the current process can run perf profiling
func (s *Status) CanProfile() bool {
	// Root can always profile
	if s.IsRoot {
		return true
	}
	
	// CAP_PERFMON is the preferred way (kernel 5.8+)
	if s.SupportsCapPerfmon && s.HasCapPerfmon {
		return true
	}
	
	// CAP_SYS_ADMIN also works but is less safe
	if s.HasCapSysAdmin {
		return true
	}
	
	// Check perf_event_paranoid setting
	// -1: allow all users
	//  0: allow unprivileged users (deprecated)
	//  1: disallow cpu events for unprivileged
	//  2: disallow kernel profiling for unprivileged (default)
	//  3: disallow all perf events for unprivileged
	if s.PerfEventParanoid <= 1 {
		return true
	}
	
	return false
}

// GetRemediationSteps returns human-readable steps to fix permissions
func (s *Status) GetRemediationSteps() []string {
	if s.CanProfile() {
		return []string{"System is configured correctly for profiling"}
	}
	
	steps := []string{}
	
	// Determine binary path
	exe, err := os.Executable()
	if err != nil {
		exe = "/path/to/blc-perf-analyzer"
	}
	
	// Recommend CAP_PERFMON if supported
	if s.SupportsCapPerfmon {
		steps = append(steps, "Grant CAP_PERFMON capability to the binary:")
		steps = append(steps, "  sudo setcap cap_perfmon=ep "+exe)
		steps = append(steps, "")
		steps = append(steps, "This is the recommended approach for kernel 5.8+")
	} else {
		steps = append(steps, "Kernel does not support CAP_PERFMON (requires 5.8+)")
		steps = append(steps, "")
	}
	
	// Alternative: adjust perf_event_paranoid
	steps = append(steps, "Alternative: Adjust kernel parameters (less secure):")
	steps = append(steps, "  sudo sysctl -w kernel.perf_event_paranoid=1")
	steps = append(steps, "")
	steps = append(steps, "To make permanent, add to /etc/sysctl.conf:")
	steps = append(steps, "  kernel.perf_event_paranoid=1")
	
	// Alternative: run as root
	steps = append(steps, "")
	steps = append(steps, "Or run with sudo:")
	steps = append(steps, "  sudo blc-perf-analyzer ...")
	
	return steps
}
