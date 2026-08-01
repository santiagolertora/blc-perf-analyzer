package capabilities

import "testing"

func TestStatusCanProfile(t *testing.T) {
	tests := []struct {
		name   string
		status *Status
		want   bool
	}{
		{
			name: "root can always profile",
			status: &Status{
				IsRoot: true,
			},
			want: true,
		},
		{
			name: "cap_perfmon on supported kernel",
			status: &Status{
				HasCapPerfmon:      true,
				SupportsCapPerfmon: true,
				PerfEventParanoid:  2,
			},
			want: true,
		},
		{
			name: "cap_sys_admin works",
			status: &Status{
				HasCapSysAdmin:    true,
				PerfEventParanoid: 2,
			},
			want: true,
		},
		{
			name: "perf_event_paranoid -1",
			status: &Status{
				PerfEventParanoid: -1,
			},
			want: true,
		},
		{
			name: "perf_event_paranoid 1",
			status: &Status{
				PerfEventParanoid: 1,
			},
			want: true,
		},
		{
			name: "no permissions",
			status: &Status{
				PerfEventParanoid: 2,
			},
			want: false,
		},
		{
			name: "cap_perfmon but kernel doesn't support",
			status: &Status{
				HasCapPerfmon:      true,
				SupportsCapPerfmon: false,
				PerfEventParanoid:  2,
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.status.CanProfile()
			if got != tt.want {
				t.Errorf("CanProfile() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetRemediationSteps(t *testing.T) {
	tests := []struct {
		name       string
		status     *Status
		wantSteps  bool
		checkWords []string
	}{
		{
			name: "already can profile",
			status: &Status{
				IsRoot: true,
			},
			wantSteps:  true, // GetRemediationSteps always returns at least one line
			checkWords: []string{"configured correctly"},
		},
		{
			name: "needs cap_perfmon on supported kernel",
			status: &Status{
				SupportsCapPerfmon: true,
				PerfEventParanoid:  2,
			},
			wantSteps:  true,
			checkWords: []string{"CAP_PERFMON", "setcap"},
		},
		{
			name: "kernel doesn't support cap_perfmon",
			status: &Status{
				SupportsCapPerfmon: false,
				PerfEventParanoid:  2,
			},
			wantSteps:  true,
			checkWords: []string{"does not support", "5.8+"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			steps := tt.status.GetRemediationSteps()
			
			if len(steps) == 0 && tt.wantSteps {
				t.Error("expected remediation steps but got none")
			}
			
			if len(steps) > 0 && !tt.wantSteps {
				t.Error("expected no remediation steps but got some")
			}
			
			// Check for expected words in steps
			allText := ""
			for _, step := range steps {
				allText += step + " "
			}
			
			for _, word := range tt.checkWords {
				found := false
				for _, step := range steps {
					if contains(step, word) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected to find %q in remediation steps, got: %v", word, steps)
				}
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && 
		(s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || 
		findSubstr(s, substr)))
}

func findSubstr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
