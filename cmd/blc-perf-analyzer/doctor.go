package main

import (
	"fmt"
	"os"

	"github.com/santiagolertora/blc-perf-analyzer/internal/capabilities"
	"github.com/spf13/cobra"
)

var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Check system configuration for profiling",
	Long: `Check system configuration and permissions for CPU profiling.

Validates:
- Kernel version and CAP_PERFMON support
- Current process capabilities
- perf_event_paranoid setting
- Binary permissions

Provides remediation steps if configuration issues are found.`,
	RunE: runDoctor,
}

func init() {
	rootCmd.AddCommand(doctorCmd)
}

func runDoctor(cmd *cobra.Command, args []string) error {
	status, err := capabilities.Check()
	if err != nil {
		return fmt.Errorf("failed to check capabilities: %w", err)
	}

	fmt.Println("System Configuration Check")
	fmt.Println("==========================")
	fmt.Println()

	// Kernel information
	fmt.Println("Kernel:")
	fmt.Printf("  Version: %s\n", status.KernelVersion)
	fmt.Printf("  Supports CAP_PERFMON: %v\n", status.SupportsCapPerfmon)
	if !status.SupportsCapPerfmon {
		fmt.Println("  Note: CAP_PERFMON requires kernel 5.8 or higher")
	}
	fmt.Println()

	// Current permissions
	fmt.Println("Current Permissions:")
	fmt.Printf("  Running as root: %v\n", status.IsRoot)
	
	if !status.IsRoot {
		fmt.Printf("  Has CAP_PERFMON: %v\n", status.HasCapPerfmon)
		fmt.Printf("  Has CAP_SYS_ADMIN: %v\n", status.HasCapSysAdmin)
	}
	fmt.Println()

	// System settings
	fmt.Println("System Settings:")
	fmt.Printf("  perf_event_paranoid: %d\n", status.PerfEventParanoid)
	fmt.Printf("  kptr_restrict: %d\n", status.KptrRestrict)
	fmt.Println()

	// Overall status
	canProfile := status.CanProfile()
	fmt.Println("Profiling Status:")
	if canProfile {
		fmt.Println("  Status: OK")
		fmt.Println("  You can run profiling commands without sudo")
	} else {
		fmt.Println("  Status: INSUFFICIENT PERMISSIONS")
		fmt.Println("  Profiling requires elevated permissions")
	}
	fmt.Println()

	// Remediation steps
	if !canProfile {
		fmt.Println("Remediation Steps:")
		fmt.Println("==================")
		steps := status.GetRemediationSteps()
		for _, step := range steps {
			fmt.Println(step)
		}
	}

	// Exit code indicates if system is ready
	if !canProfile {
		os.Exit(1)
	}

	return nil
}
