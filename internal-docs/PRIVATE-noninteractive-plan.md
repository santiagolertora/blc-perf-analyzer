# Non-Interactive Mode Enhancements - Implementation Plan

## Goal
Improve automation support with structured exit codes and machine-readable error output.

## Exit Code Structure

Standard Unix convention:
- 0: Success
- 1: General error
- 2: Configuration error (missing/invalid flags)
- 3: Process not found
- 4: Permission denied
- 5: Capture failed
- 6: Analysis failed

## Implementation

### 1. Error Types
Create typed errors in each module:
```go
type ErrorCode int

const (
    ErrSuccess ErrorCode = 0
    ErrGeneral ErrorCode = 1
    ErrConfig  ErrorCode = 2
    // ...
)
```

### 2. Error Wrapping
Wrap errors with codes:
```go
func WrapError(err error, code ErrorCode) error
```

### 3. Main Exit Handler
In main.go, convert errors to exit codes:
```go
func getExitCode(err error) int
```

### 4. JSON Error Output
Optional --json-errors flag:
```json
{
  "success": false,
  "error": "process not found",
  "error_code": 3,
  "details": "could not find process 'nginx'"
}
```

## Files to Modify
- `cmd/blc-perf-analyzer/main.go` - Exit code handling
- `cmd/blc-perf-analyzer/errors.go` - Error code definitions

## Testing
- Verify correct exit codes for each error type
- Test with shell scripts (check $?)

## Time Estimate
1-2 hours
