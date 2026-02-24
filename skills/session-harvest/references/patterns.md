# Session Harvest - Knowledge Extraction Patterns

## Pattern: Architecture Discovery

When session involves structural changes or discussions about project layout:

```
Signals:
- "mkdir", "create directory", file creation in new paths
- Discussion about where to place code
- Refactoring file locations
- Import path changes

Extract:
- Directory purpose and boundaries
- Module responsibility assignments
- Dependency direction rules (who imports whom)
```

## Pattern: Convention Establishment

When session reveals or establishes coding conventions:

```
Signals:
- Renaming operations (indicates naming convention)
- Code review feedback about style
- Consistent patterns applied across multiple files
- Explicit "we should always..." statements

Extract:
- Naming rules with examples
- File organization patterns
- Code structure templates
```

## Pattern: Debugging Insights

When session involves debugging that reveals non-obvious behavior:

```
Signals:
- Multiple investigation steps before finding root cause
- "I didn't expect this" or surprise moments
- Workarounds for framework/library quirks
- Environment-specific behavior

Extract:
- Root cause description (not the symptom)
- Which file/module/config is affected
- The fix or workaround and WHY it works
- Prevention strategy for future
```

## Pattern: Dependency Decisions

When session involves choosing or configuring dependencies:

```
Signals:
- "npm install", "pip install", "cargo add"
- Comparing library options
- Configuration of new tools
- Migration between libraries

Extract:
- Which library and why (over alternatives)
- Critical configuration choices
- Known limitations or gotchas
- Version constraints if any
```

## Pattern: API Contract Definition

When session involves API design or integration:

```
Signals:
- Route creation or modification
- Request/response shape discussion
- Error handling patterns
- Authentication/authorization setup

Extract:
- Response shape conventions
- Error format standards
- Auth patterns and token handling
- Pagination, filtering conventions
```

## Pattern: Test Strategy

When session involves writing or organizing tests:

```
Signals:
- Test file creation
- Discussion about what to test
- Mocking strategy decisions
- CI/CD test configuration

Extract:
- Test file naming and location rules
- What to unit test vs integration test
- Mocking conventions
- Required coverage thresholds
```

## Anti-Patterns: What NOT to Harvest

### Transient State
```
BAD:  "Currently debugging issue in auth.ts line 45"
BAD:  "TODO: fix the login timeout - WIP"
GOOD: "Auth token refresh must handle race conditions - use mutex pattern"
```

### Over-Specific
```
BAD:  "Changed variable name from 'x' to 'count' on line 23 of utils.ts"
GOOD: "Use descriptive variable names; avoid single-letter names outside loops"
```

### Duplicating Config
```
BAD:  "TypeScript strict mode is enabled" (already in tsconfig.json)
GOOD: "When adding new modules, ensure strict null checks pass before PR"
```

### Unverified Assumptions
```
BAD:  "The database probably doesn't handle concurrent writes well"
GOOD: "PostgreSQL advisory locks required for inventory deduction - tested under load"
```

## CLAUDE.md Size Management

Target sizes:
- Root CLAUDE.md: 50-150 lines (essential project-wide rules)
- Subfolder CLAUDE.md: 20-60 lines (scoped module rules)

When a CLAUDE.md exceeds target size:
1. Review for outdated entries (ask user to confirm removal)
2. Check if entries can be consolidated
3. Consider splitting into subfolder CLAUDE.md files
4. Never let a single CLAUDE.md exceed 200 lines
