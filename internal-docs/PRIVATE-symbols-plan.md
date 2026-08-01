# Symbol Resolution Improvements - Implementation Plan

## Goal
Reduce unknown symbols ([unknown]) in profiling results by detecting missing debug symbols
and providing actionable guidance for installation.

## Problem
Stripped binaries (production builds) don't include debug symbols, resulting in many
[unknown] function names in profiling output. This makes analysis difficult.

## Solution
1. Detect high percentage of unknown symbols
2. Identify the binary being profiled
3. Provide distribution-specific commands to install debug symbols
4. Add recommendations to summary output

## Implementation

### 1. Unknown Symbol Detection
Analyze summary.json to calculate unknown percentage:
```go
func DetectMissingSymbols(summary *Summary) *SymbolStatus
```

### 2. Binary Detection
Identify which binaries need debug symbols:
```go
func GetDebugPackageRecommendations(processName string, distro string) []string
```

### 3. Distribution-Specific Commands

**Ubuntu/Debian:**
```bash
# For system packages
sudo apt-get install <package>-dbg

# Or with ddeb repositories
sudo apt-get install <package>-dbgsym
```

**RHEL/Fedora/CentOS:**
```bash
sudo dnf debuginfo-install <package>
```

**Arch:**
```bash
# Debug packages from debuginfod
```

### 4. Enhanced Summary
Add section to summary.txt when unknown symbols > 30%:
```
Symbol Resolution:
  Unknown Functions: 45.2% (high)
  
  Recommendations:
    Install debug symbols for better function names:
      sudo apt-get install mariadb-server-dbgsym
    
    Or compile with debug symbols:
      gcc -g your_program.c
```

## Files to Create/Modify

1. `internal/symbols/symbols.go` - Symbol analysis
2. `internal/symbols/packages.go` - Package name mapping
3. `internal/analysis/analyzer.go` - Modify to include symbol recommendations

## Common Package Mappings

- mariadb/mariadbd -> mariadb-server-dbgsym
- postgres/postgres -> postgresql-debuginfo  
- nginx -> nginx-dbg
- python3.X -> python3.X-dbg

## Testing
- Test with stripped binary (high unknown %)
- Test with debug binary (low unknown %)
- Verify recommendations are correct

## Time Estimate
2-3 hours
