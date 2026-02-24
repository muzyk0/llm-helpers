---
name: session-harvest
description: This skill should be used when the user asks to "harvest session knowledge", "extract session insights", "save session learnings to CLAUDE.md", "update project docs from session", "remember what we learned", or at the end of a productive coding session to persist discovered patterns, conventions, and decisions into the appropriate CLAUDE.md files.
---

# Session Harvest - Extract and Persist Session Knowledge

Analyze the current conversation session to identify valuable, reusable knowledge and persist it into the appropriate CLAUDE.md file(s) within the project. This skill is stack-agnostic and adapts to any programming language or framework.

## Core Workflow

### Phase 1: Discovery - Analyze Session Context

Scan the full conversation history for knowledge worth persisting. Focus on these categories:

**Architecture & Patterns**
- Project structure decisions (directory layout, module organization)
- Design patterns adopted or discovered (factory, observer, repository, etc.)
- Architectural boundaries (layers, modules, services)
- Import/export conventions, barrel files, re-export patterns

**Conventions & Style**
- Naming conventions (files, functions, variables, classes, components)
- Code style preferences beyond linter rules
- Comment style, documentation patterns
- Test naming and organization patterns
- Git workflow preferences (branch naming, commit style)

**Technical Decisions**
- Library/framework choices and rationale
- Configuration decisions (build tools, bundlers, linters)
- API design patterns (REST conventions, error formats, auth approach)
- Database schema decisions, migration patterns
- State management approach

**Gotchas & Workarounds**
- Bugs encountered and their root causes
- Non-obvious behavior in dependencies
- Environment-specific issues (OS, runtime version)
- Performance pitfalls discovered
- Security considerations identified

**Project-Specific Rules**
- "Always do X when Y" patterns
- "Never do Z because..." constraints
- Integration points and their requirements
- Deployment considerations

### Phase 2: Target Resolution - Determine CLAUDE.md Placement

Locate existing CLAUDE.md files in the project:

```
Glob pattern: **/CLAUDE.md
```

Apply these placement rules:

| Knowledge Scope | Target File | Example |
|----------------|-------------|---------|
| Project-wide conventions | Root `CLAUDE.md` | "Use snake_case for all Python files" |
| Subpackage-specific | Subfolder `CLAUDE.md` | "All API routes return {data, error} shape" |
| Feature-specific | Nearest parent `CLAUDE.md` | "Auth module uses JWT with refresh tokens" |
| Cross-cutting concerns | Root `CLAUDE.md` | "All errors must include correlation ID" |

**Decision logic:**
1. If knowledge applies to the entire project → root CLAUDE.md
2. If knowledge is scoped to a specific directory/module and a CLAUDE.md exists there → that file
3. If knowledge is scoped to a directory without CLAUDE.md → create one only if 3+ distinct rules apply to that scope; otherwise use nearest parent
4. Never create deeply nested CLAUDE.md files (max 2 levels from project root)

### Phase 3: Deduplication - Avoid Redundancy

Before writing, read all target CLAUDE.md files and check:
- Does this knowledge already exist? → Skip
- Does it partially exist? → Merge/update the existing entry
- Does it contradict existing content? → Flag for user review, do not silently overwrite
- Is it too session-specific (temporary state, in-progress work)? → Skip

### Phase 4: Formatting - Write Clean, Scannable Entries

Follow these formatting rules for CLAUDE.md content:

**Structure template for new sections:**
```markdown
## [Category Name]

- Concise rule or pattern statement
- Another rule with `inline code` for specifics
- Decision: chose X over Y because [rationale]
```

**Writing rules:**
- Use imperative form: "Use X", "Avoid Y", "Run Z before..."
- Keep entries to 1-2 lines maximum
- Include `code references` for file paths and symbols
- Add rationale only when non-obvious (use "because..." suffix)
- Group related items under descriptive headers
- Use bullet lists, not paragraphs

**Section categories to use (pick relevant ones):**
- `## Project Structure` - directory layout, module organization
- `## Conventions` - naming, style, patterns
- `## Architecture` - layers, boundaries, data flow
- `## Development Workflow` - build, test, deploy commands
- `## Dependencies` - key libraries, version constraints, rationale
- `## API Patterns` - request/response shapes, error handling
- `## Testing` - test strategy, naming, coverage rules
- `## Known Issues` - gotchas, workarounds, technical debt
- `## Security` - auth patterns, input validation, secrets handling
- `## Performance` - optimization rules, caching strategy

### Phase 5: Presentation - Show Changes Before Applying

Before writing any files, present a summary to the user:

```
## Session Harvest Summary

### Knowledge Extracted: [N] items

**Root CLAUDE.md** ([M] items):
- [category]: [brief description of what will be added]
- ...

**src/api/CLAUDE.md** ([K] items):
- [category]: [brief description]
- ...

### Skipped:
- [reason]: [what was skipped and why]

### Conflicts:
- [existing rule] vs [new finding] — needs your decision
```

Wait for user confirmation before writing. If the user approves, apply all changes.

## Language & Stack Detection

Detect the project stack from session context and adapt terminology:

| Signal | Stack | Adaptation |
|--------|-------|-----------|
| `package.json`, `.ts`, `.tsx` | Node/TypeScript | Components, hooks, modules |
| `requirements.txt`, `.py` | Python | Packages, modules, decorators |
| `Cargo.toml`, `.rs` | Rust | Crates, traits, modules |
| `go.mod`, `.go` | Go | Packages, interfaces, goroutines |
| `pom.xml`, `.java` | Java | Packages, beans, annotations |
| `Gemfile`, `.rb` | Ruby | Gems, modules, concerns |
| `mix.exs`, `.ex` | Elixir | Applications, contexts, plugs |
| `*.swift`, `Package.swift` | Swift | Modules, protocols, extensions |
| `composer.json`, `.php` | PHP | Namespaces, traits, providers |
| `pubspec.yaml`, `.dart` | Dart/Flutter | Packages, widgets, providers |

Use stack-appropriate terminology in CLAUDE.md entries. For example:
- TypeScript: "Use `zod` schemas for all API input validation"
- Python: "Use `pydantic` models for all request/response schemas"
- Go: "Return `(result, error)` tuples, never panic in library code"

## Quality Filters

**Include only knowledge that is:**
- Reusable across future sessions
- Non-obvious (not inferable from code alone)
- Stable (unlikely to change next week)
- Actionable (tells future Claude what to do or avoid)

**Exclude:**
- Bug fixes for one-time issues
- Temporary workarounds with planned fixes
- Personal preferences not reflected in codebase
- Information already in README, docs, or config files
- Speculative conclusions from reading a single file

## Edge Cases

**No existing CLAUDE.md**: Create a new root CLAUDE.md with a brief project header and extracted knowledge.

**Empty session**: If no harvestable knowledge is found, report: "No new persistent knowledge identified in this session." Do not create empty entries.

**Monorepo**: Respect package boundaries. Each package may have its own CLAUDE.md. Route knowledge to the correct package scope.

**Conflicting information**: When session findings contradict existing CLAUDE.md content, present both versions and ask the user to resolve. Never silently overwrite.

## Boundaries

**Will:**
- Read the full session conversation for knowledge extraction
- Read existing CLAUDE.md files to avoid duplication
- Present a clear summary before making changes
- Create new CLAUDE.md files when justified (3+ scoped rules)
- Update existing CLAUDE.md files with new sections or entries

**Will Not:**
- Write changes without user confirmation
- Remove or modify existing CLAUDE.md entries without flagging
- Add session-specific temporary state
- Create documentation beyond CLAUDE.md (no README, no wiki)
- Infer project conventions from a single code example
- Add entries that duplicate information from config files (tsconfig, eslint, pyproject, etc.)
