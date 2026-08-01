package main

import (
	"errors"
	"testing"
)

func TestGetExitCode(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		wantCode int
	}{
		{
			name:     "nil error",
			err:      nil,
			wantCode: ExitSuccess,
		},
		{
			name:     "config error - must be specified",
			err:      errors.New("either --process or --pid must be specified"),
			wantCode: ExitConfig,
		},
		{
			name:     "config error - invalid",
			err:      errors.New("invalid duration value"),
			wantCode: ExitConfig,
		},
		{
			name:     "process not found",
			err:      errors.New("could not find PID for process 'nginx'"),
			wantCode: ExitProcessNotFound,
		},
		{
			name:     "process does not exist",
			err:      errors.New("process with PID 12345 does not exist"),
			wantCode: ExitProcessNotFound,
		},
		{
			name:     "permission denied",
			err:      errors.New("insufficient permissions for profiling"),
			wantCode: ExitPermission,
		},
		{
			name:     "permission restricts",
			err:      errors.New("system restricts performance monitoring"),
			wantCode: ExitPermission,
		},
		{
			name:     "capture error",
			err:      errors.New("error during capture: perf failed"),
			wantCode: ExitCapture,
		},
		{
			name:     "analysis error",
			err:      errors.New("error generating flamegraph"),
			wantCode: ExitAnalysis,
		},
		{
			name:     "general error",
			err:      errors.New("something went wrong"),
			wantCode: ExitGeneral,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getExitCode(tt.err)
			if got != tt.wantCode {
				t.Errorf("getExitCode(%v) = %d, want %d", tt.err, got, tt.wantCode)
			}
		})
	}
}

func TestExitCodeConstants(t *testing.T) {
	// Verify exit codes follow Unix conventions
	if ExitSuccess != 0 {
		t.Errorf("ExitSuccess = %d, want 0", ExitSuccess)
	}
	
	// Verify all error codes are non-zero
	codes := []int{
		ExitGeneral,
		ExitConfig,
		ExitProcessNotFound,
		ExitPermission,
		ExitCapture,
		ExitAnalysis,
	}
	
	for _, code := range codes {
		if code == 0 {
			t.Errorf("Error code should be non-zero, got %d", code)
		}
		if code < 0 || code > 255 {
			t.Errorf("Exit code %d outside valid range [0-255]", code)
		}
	}
	
	// Verify all codes are unique
	seen := make(map[int]bool)
	for _, code := range codes {
		if seen[code] {
			t.Errorf("Duplicate exit code: %d", code)
		}
		seen[code] = true
	}
}
