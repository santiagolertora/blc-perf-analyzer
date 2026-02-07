//go:build linux

package capabilities

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func checkCapabilities() (*Status, error) {
	status := &Status{}
	
	// Check if running as root
	status.IsRoot = os.Getuid() == 0
	
	// Get kernel version
	status.KernelVersion = getKernelVersion()
	
	// Check if kernel supports CAP_PERFMON (5.8+)
	status.SupportsCapPerfmon = kernelSupportsCapPerfmon(status.KernelVersion)
	
	// Check current process capabilities
	if !status.IsRoot {
		status.HasCapPerfmon = hasCapability("cap_perfmon")
		status.HasCapSysAdmin = hasCapability("cap_sys_admin")
	}
	
	// Read perf_event_paranoid
	paranoid, err := readIntFromFile("/proc/sys/kernel/perf_event_paranoid")
	if err != nil {
		// Default to 2 if cannot read
		status.PerfEventParanoid = 2
	} else {
		status.PerfEventParanoid = paranoid
	}
	
	// Read kptr_restrict
	kptr, err := readIntFromFile("/proc/sys/kernel/kptr_restrict")
	if err != nil {
		status.KptrRestrict = 1
	} else {
		status.KptrRestrict = kptr
	}
	
	return status, nil
}

func getKernelVersion() string {
	data, err := os.ReadFile("/proc/version")
	if err != nil {
		return "unknown"
	}
	
	// Parse "Linux version X.Y.Z ..."
	parts := strings.Fields(string(data))
	if len(parts) >= 3 {
		return parts[2]
	}
	
	return "unknown"
}

func kernelSupportsCapPerfmon(version string) bool {
	// CAP_PERFMON was added in kernel 5.8
	parts := strings.Split(version, ".")
	if len(parts) < 2 {
		return false
	}
	
	major, err := strconv.Atoi(parts[0])
	if err != nil {
		return false
	}
	
	minor, err := strconv.Atoi(parts[1])
	if err != nil {
		return false
	}
	
	// 5.8 or higher
	if major > 5 {
		return true
	}
	if major == 5 && minor >= 8 {
		return true
	}
	
	return false
}

func hasCapability(capName string) bool {
	// Use getcap to check if binary has the capability
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	
	cmd := exec.Command("getcap", exe)
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	
	// Check if output contains the capability
	return strings.Contains(string(output), capName)
}

func readIntFromFile(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	
	value, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0, fmt.Errorf("failed to parse integer from %s: %w", path, err)
	}
	
	return value, nil
}
