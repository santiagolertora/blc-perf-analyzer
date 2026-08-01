package compare

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRun(t *testing.T) {
	// Create temporary test directory
	tmpDir := t.TempDir()
	summaryPath := filepath.Join(tmpDir, "summary.json")

	testData := `{
		"process": "test-proc",
		"pid": 12345,
		"duration": 60,
		"total_samples": 50000,
		"userland_pct": 65.5,
		"kernel_pct": 32.0,
		"unknown_pct": 2.5,
		"thread_count": 8,
		"top_functions": [
			{"name": "func_a", "samples": 10000, "percentage": 20.0},
			{"name": "func_b", "samples": 5000, "percentage": 10.0}
		]
	}`

	if err := os.WriteFile(summaryPath, []byte(testData), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	run, err := LoadRun(tmpDir)
	if err != nil {
		t.Fatalf("LoadRun failed: %v", err)
	}

	if run.ProcessName != "test-proc" {
		t.Errorf("ProcessName = %q, want %q", run.ProcessName, "test-proc")
	}
	if run.TotalSamples != 50000 {
		t.Errorf("TotalSamples = %d, want %d", run.TotalSamples, 50000)
	}
	if len(run.TopFunctions) != 2 {
		t.Errorf("TopFunctions count = %d, want %d", len(run.TopFunctions), 2)
	}
}

func TestLoadRunMissingFile(t *testing.T) {
	tmpDir := t.TempDir()

	_, err := LoadRun(tmpDir)
	if err == nil {
		t.Error("LoadRun should fail with missing summary.json")
	}
}

func TestCompareRuns(t *testing.T) {
	before := &RunData{
		Directory:    "/tmp/before",
		TotalSamples: 50000,
		UserlandPct:  65.0,
		KernelPct:    32.0,
		TopFunctions: []FunctionStat{
			{Name: "func_a", Percentage: 20.0},
			{Name: "func_b", Percentage: 10.0},
			{Name: "func_c", Percentage: 5.0},
		},
	}

	after := &RunData{
		Directory:    "/tmp/after",
		TotalSamples: 45000,
		UserlandPct:  60.0,
		KernelPct:    38.0,
		TopFunctions: []FunctionStat{
			{Name: "func_a", Percentage: 15.0},
			{Name: "func_b", Percentage: 12.0},
			{Name: "func_d", Percentage: 8.0},
		},
	}

	comp := CompareRuns(before, after)

	if comp.SamplesDiff != -5000 {
		t.Errorf("SamplesDiff = %d, want %d", comp.SamplesDiff, -5000)
	}

	expectedPct := -10.0
	if comp.SamplesPct != expectedPct {
		t.Errorf("SamplesPct = %.1f, want %.1f", comp.SamplesPct, expectedPct)
	}

	if comp.UserlandDiff != -5.0 {
		t.Errorf("UserlandDiff = %.1f, want %.1f", comp.UserlandDiff, -5.0)
	}

	if comp.KernelDiff != 6.0 {
		t.Errorf("KernelDiff = %.1f, want %.1f", comp.KernelDiff, 6.0)
	}

	if len(comp.FunctionChanges) != 2 {
		t.Errorf("FunctionChanges count = %d, want %d", len(comp.FunctionChanges), 2)
	}

	if len(comp.NewFunctions) != 1 {
		t.Errorf("NewFunctions count = %d, want %d", len(comp.NewFunctions), 1)
	}
	if comp.NewFunctions[0].Name != "func_d" {
		t.Errorf("NewFunctions[0].Name = %q, want %q", comp.NewFunctions[0].Name, "func_d")
	}

	if len(comp.RemovedFunctions) != 1 {
		t.Errorf("RemovedFunctions count = %d, want %d", len(comp.RemovedFunctions), 1)
	}
	if comp.RemovedFunctions[0].Name != "func_c" {
		t.Errorf("RemovedFunctions[0].Name = %q, want %q", comp.RemovedFunctions[0].Name, "func_c")
	}
}

func TestCompareRunsChangeStatus(t *testing.T) {
	before := &RunData{
		TopFunctions: []FunctionStat{
			{Name: "improved", Percentage: 20.0},
			{Name: "regressed", Percentage: 10.0},
			{Name: "neutral", Percentage: 5.0},
		},
	}

	after := &RunData{
		TopFunctions: []FunctionStat{
			{Name: "improved", Percentage: 10.0},
			{Name: "regressed", Percentage: 20.0},
			{Name: "neutral", Percentage: 5.2},
		},
	}

	comp := CompareRuns(before, after)

	statusMap := make(map[string]ChangeStatus)
	for _, change := range comp.FunctionChanges {
		statusMap[change.Name] = change.Status
	}

	if statusMap["improved"] != StatusImproved {
		t.Errorf("improved status = %v, want %v", statusMap["improved"], StatusImproved)
	}
	if statusMap["regressed"] != StatusRegressed {
		t.Errorf("regressed status = %v, want %v", statusMap["regressed"], StatusRegressed)
	}
	if statusMap["neutral"] != StatusNeutral {
		t.Errorf("neutral status = %v, want %v", statusMap["neutral"], StatusNeutral)
	}
}

func TestTruncateName(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		maxLen int
		want   string
	}{
		{
			name:   "short name",
			input:  "short",
			maxLen: 20,
			want:   "short",
		},
		{
			name:   "exact length",
			input:  "exactlength12345",
			maxLen: 16,
			want:   "exactlength12345",
		},
		{
			name:   "long name with namespace",
			input:  "namespace::subspace::function_name",
			maxLen: 20,
			want:   "...function_name",
		},
		{
			name:   "long name without namespace",
			input:  "very_long_function_name_that_exceeds_limit",
			maxLen: 20,
			want:   "very_long_functio...",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := truncateName(tt.input, tt.maxLen)
			if got != tt.want {
				t.Errorf("truncateName(%q, %d) = %q, want %q",
					tt.input, tt.maxLen, got, tt.want)
			}
			if len(got) > tt.maxLen {
				t.Errorf("truncateName result length %d exceeds maxLen %d",
					len(got), tt.maxLen)
			}
		})
	}
}
