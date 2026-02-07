package symbols

// SymbolStatus represents symbol resolution quality
type SymbolStatus struct {
	UnknownPercentage float64
	TotalSamples      int
	UnknownSamples    int
	HasIssue          bool
	Recommendations   []string
}

// AnalyzeSymbols checks if symbol resolution is poor and provides recommendations
func AnalyzeSymbols(unknownPct float64, processName, distro string) *SymbolStatus {
	status := &SymbolStatus{
		UnknownPercentage: unknownPct,
		HasIssue:          unknownPct > 30.0,
	}

	if !status.HasIssue {
		return status
	}

	// Generate recommendations based on distro and process
	status.Recommendations = generateRecommendations(processName, distro, unknownPct)

	return status
}

func generateRecommendations(processName, distro string, unknownPct float64) []string {
	recommendations := []string{}

	// Add severity context
	if unknownPct > 70.0 {
		recommendations = append(recommendations, 
			"Symbol resolution is severely limited (>70% unknown)")
	} else if unknownPct > 50.0 {
		recommendations = append(recommendations,
			"Symbol resolution is significantly limited (>50% unknown)")
	} else {
		recommendations = append(recommendations,
			"Symbol resolution could be improved (>30% unknown)")
	}
	recommendations = append(recommendations, "")

	// Get debug package name if known
	debugPkg := getDebugPackageName(processName, distro)
	
	if debugPkg != "" {
		recommendations = append(recommendations, "Install debug symbols:")
		recommendations = append(recommendations, getInstallCommand(debugPkg, distro))
		recommendations = append(recommendations, "")
	}

	// Generic advice
	recommendations = append(recommendations, "For custom applications:")
	recommendations = append(recommendations, "  Compile with debug symbols: gcc -g your_program.c")
	recommendations = append(recommendations, "  Or use: CFLAGS=\"-g\" make")
	recommendations = append(recommendations, "")
	
	recommendations = append(recommendations, "For distribution packages:")
	recommendations = append(recommendations, "  Install corresponding -dbg or -dbgsym package")

	return recommendations
}

// getDebugPackageName maps process names to debug package names
func getDebugPackageName(processName, distro string) string {
	// Common process -> package mappings
	mapping := map[string]map[string]string{
		"mariadbd": {
			"ubuntu": "mariadb-server-dbgsym",
			"debian": "mariadb-server-dbgsym",
			"rhel":   "mariadb-server-debuginfo",
			"fedora": "mariadb-server-debuginfo",
			"centos": "mariadb-server-debuginfo",
		},
		"mysqld": {
			"ubuntu": "mysql-server-dbgsym",
			"debian": "mysql-server-dbgsym",
			"rhel":   "mysql-server-debuginfo",
			"fedora": "mysql-server-debuginfo",
		},
		"postgres": {
			"ubuntu": "postgresql-debuginfo",
			"debian": "postgresql-debuginfo",
			"rhel":   "postgresql-debuginfo",
			"fedora": "postgresql-debuginfo",
		},
		"nginx": {
			"ubuntu": "nginx-dbg",
			"debian": "nginx-dbg",
			"rhel":   "nginx-debuginfo",
			"fedora": "nginx-debuginfo",
		},
		"python3": {
			"ubuntu": "python3-dbg",
			"debian": "python3-dbg",
			"rhel":   "python3-debuginfo",
			"fedora": "python3-debuginfo",
		},
	}

	if pkgs, ok := mapping[processName]; ok {
		if pkg, ok := pkgs[distro]; ok {
			return pkg
		}
		// Return first available if exact distro not found
		for _, pkg := range pkgs {
			return pkg
		}
	}

	return ""
}

// getInstallCommand returns the command to install debug symbols for the distro
func getInstallCommand(packageName, distro string) string {
	switch distro {
	case "ubuntu", "debian":
		return "  sudo apt-get install " + packageName
	case "rhel", "centos", "fedora":
		return "  sudo dnf debuginfo-install " + packageName
	case "arch":
		return "  # Debug symbols available via debuginfod (automatic)"
	default:
		return "  # Install " + packageName + " using your package manager"
	}
}
