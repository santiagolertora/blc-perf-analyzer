package symbols

import "testing"

func TestAnalyzeSymbols(t *testing.T) {
	tests := []struct {
		name        string
		unknownPct  float64
		processName string
		distro      string
		wantIssue   bool
		checkWord   string
	}{
		{
			name:        "low unknown percentage",
			unknownPct:  10.0,
			processName: "nginx",
			distro:      "ubuntu",
			wantIssue:   false,
		},
		{
			name:        "high unknown percentage",
			unknownPct:  75.0,
			processName: "mariadbd",
			distro:      "ubuntu",
			wantIssue:   true,
			checkWord:   "severely",
		},
		{
			name:        "medium unknown percentage",
			unknownPct:  40.0,
			processName: "nginx",
			distro:      "debian",
			wantIssue:   true,
			checkWord:   "improved",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status := AnalyzeSymbols(tt.unknownPct, tt.processName, tt.distro)
			
			if status.HasIssue != tt.wantIssue {
				t.Errorf("HasIssue = %v, want %v", status.HasIssue, tt.wantIssue)
			}
			
			if status.UnknownPercentage != tt.unknownPct {
				t.Errorf("UnknownPercentage = %.1f, want %.1f", 
					status.UnknownPercentage, tt.unknownPct)
			}
			
			if tt.wantIssue && tt.checkWord != "" {
				found := false
				for _, rec := range status.Recommendations {
					if contains(rec, tt.checkWord) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected to find %q in recommendations: %v", 
						tt.checkWord, status.Recommendations)
				}
			}
		})
	}
}

func TestGetDebugPackageName(t *testing.T) {
	tests := []struct {
		name        string
		processName string
		distro      string
		want        string
	}{
		{
			name:        "mariadb on ubuntu",
			processName: "mariadbd",
			distro:      "ubuntu",
			want:        "mariadb-server-dbgsym",
		},
		{
			name:        "nginx on debian",
			processName: "nginx",
			distro:      "debian",
			want:        "nginx-dbg",
		},
		{
			name:        "postgres on fedora",
			processName: "postgres",
			distro:      "fedora",
			want:        "postgresql-debuginfo",
		},
		{
			name:        "unknown process",
			processName: "custom-app",
			distro:      "ubuntu",
			want:        "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getDebugPackageName(tt.processName, tt.distro)
			if got != tt.want {
				t.Errorf("getDebugPackageName() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGetInstallCommand(t *testing.T) {
	tests := []struct {
		name    string
		pkg     string
		distro  string
		wantCmd string
	}{
		{
			name:    "ubuntu apt-get",
			pkg:     "nginx-dbg",
			distro:  "ubuntu",
			wantCmd: "apt-get install",
		},
		{
			name:    "fedora dnf",
			pkg:     "nginx-debuginfo",
			distro:  "fedora",
			wantCmd: "dnf debuginfo-install",
		},
		{
			name:    "arch debuginfod",
			pkg:     "nginx",
			distro:  "arch",
			wantCmd: "debuginfod",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getInstallCommand(tt.pkg, tt.distro)
			if !contains(got, tt.wantCmd) {
				t.Errorf("getInstallCommand() = %q, should contain %q", 
					got, tt.wantCmd)
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && findSubstr(s, substr)
}

func findSubstr(s, substr string) bool {
	if len(s) < len(substr) {
		return false
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
