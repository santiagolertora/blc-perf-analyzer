# Branch Management Strategy

## Private Branches (Local Only - DO NOT PUSH)

These branches are for development and testing. Push only when ready for public release.

### Active Private Branches:

1. **private/compare-mode** - Compare two profiling runs
   - Status: In development
   - Base: main
   - DO NOT PUSH until approved

2. **private/cap-perfmon** - Non-root execution (to be created)
   - Status: Not started
   - Base: main
   - DO NOT PUSH until approved

3. **private/symbol-resolution** - Symbol improvements (to be created)
   - Status: Not started
   - Base: main
   - DO NOT PUSH until approved

### Public Branches:

1. **feature/delayed-profiling** - Delayed start feature
   - Status: Complete, tested
   - Ready to merge when decided

### Workflow:

```bash
# Work on private branch
git checkout private/compare-mode
# Make commits freely

# When ready to publish:
git checkout -b feature/compare-mode
git cherry-pick <commits>
git push origin feature/compare-mode

# Or merge everything:
git push origin private/compare-mode:feature/compare-mode
```

### Notes:

- Private branches stay local
- Test everything before making public
- Can rebase/amend freely on private branches
- Public branches (feature/*) are pushed to GitHub
