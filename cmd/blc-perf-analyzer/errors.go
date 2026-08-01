package main

import (
	"fmt"
	"os"
	"strings"
)

// Exit codes for automation
const (
	ExitSuccess        = 0
	ExitGeneral        = 1
	ExitConfig         = 2
	ExitProcessNotFound = 3
	ExitPermission     = 4
	ExitCapture        = 5
	ExitAnalysis       = 6
)

// getExitCode determines exit code from error
func getExitCode(err error) int {
	if err == nil {
		return ExitSuccess
	}

	errMsg := err.Error()
	errLower := strings.ToLower(errMsg)

	// Configuration errors
	if strings.Contains(errLower, "must be specified") ||
		strings.Contains(errLower, "invalid") ||
		strings.Contains(errLower, "cannot be") ||
		strings.Contains(errLower, "expects") {
		return ExitConfig
	}

	// Process not found
	if strings.Contains(errLower, "could not find pid") ||
		strings.Contains(errLower, "process") && strings.Contains(errLower, "not found") ||
		strings.Contains(errLower, "does not exist") {
		return ExitProcessNotFound
	}

	// Permission errors
	if strings.Contains(errLower, "permission") ||
		strings.Contains(errLower, "insufficient") ||
		strings.Contains(errLower, "restricts") ||
		strings.Contains(errLower, "access denied") {
		return ExitPermission
	}

	// Capture errors
	if strings.Contains(errLower, "error during capture") ||
		strings.Contains(errLower, "error running perf") ||
		strings.Contains(errLower, "capture failed") {
		return ExitCapture
	}

	// Analysis errors
	if strings.Contains(errLower, "error generating") ||
		strings.Contains(errLower, "analysis failed") ||
		strings.Contains(errLower, "error processing") {
		return ExitAnalysis
	}

	return ExitGeneral
}

// exitWithCode exits with appropriate code based on error
func exitWithCode(err error) {
	if err == nil {
		return
	}

	code := getExitCode(err)
	fmt.Fprintln(os.Stderr, err)
	os.Exit(code)
}
