# UpsilonBattle Development Guide

## What is ATD?

**ATD (Atomic Traceable Documentation)** is a development governance system that ensures your code, documentation, and tests stay perfectly synchronized. It's the single source of truth for "what should this system do?" and "does this implementation match the requirements?"

Think of ATD as your **project's constitution**—it defines the rules that everyone (humans and AI agents) must follow when working on UpsilonBattle.

### Core Philosophy

| Principle | Description |
|---|---|
| **Documentation First** | Every feature starts with a `.atom.md` file, not code |
| **Atomicity** | Each atom describes exactly ONE rule or concept—no "and" or "also" allowed |
| **Bidirectional Links** | Documentation links to code via `@spec-link [[atom_id]]`; code links back via `@test-link [[atom_id]]` |
| **Co-evolution** | Documentation and code evolve together; neither is subordinate |
| **Self-Sufficiency** | A document explains itself; it never points a reader at another document to finish the thought |

### Self-Sufficiency Rule (No Narrative Cross-Document Links)

> [!IMPORTANT]
> **No document — in code, in ATD atoms, or anywhere else — may mention or point
> to a failure report, an issue/ticket, an incident write-up, another
> architectural document, or any other adjacent document to explain itself.**
> Every document (a `.atom.md` atom, a code comment, a design note, anything)
> must stand entirely on its own: a reader who has never seen any other file
> must be able to fully understand it from its own content alone.

**Why**: A comment or atom that says "see the failure report for why" or
"per incident I-1" creates a dependency on something that can move, get
deleted, get renamed, or simply never be read by the next person or agent
looking at the code. It also lets the document itself stay vague, because
the real explanation lives elsewhere. Self-sufficient documents don't rot
this way — the reasoning is captured once, in full, at the point where it's
needed.

**What this means in practice:**
- A code comment explaining *why* some logic exists must contain that
  reasoning directly — never "see docs/whatever.md" or "see the 2026-09-20
  failure report."
- An `.atom.md` file's `intent`/`logic` must be readable and complete without
  opening any other atom, failure report, or design doc.
- A regression test's doc comment must describe the bug/behavior it pins
  in its own words, not by naming the report that originally surfaced it.

**The only permitted cross-document link is a structural hard link between
documents that are explicitly organized as index → subject** — e.g. an index
or table-of-contents file linking down to the documents it enumerates (`docs/`
index → individual atoms, a README → its subsections' files). That is a
navigation aid over a known hierarchy, not a narrative reference explaining
*why* something is the way it is. If explaining something requires pointing
elsewhere, that's a sign the explanation needs to be written into the
document itself, not linked out.

### The Power Model

```
Business Need
     ↓
Design Solution (Architecture)
     ↓  
Code Implementation
     ↓
Test Verification
```

Every layer validates the one below it:
- **Business**: "Does this meet the user need?"
- **Architecture**: "Is this the right technical approach?"  
- **Implementation**: "Did we build it correctly?"

---

## ATD Structure for UpsilonBattle

### Project Configuration
- **Docs Path**: `docs/`
- **Code Paths**: `upsilonapi/`, `upsilonbattle/`, `battleui/`, `upsiloncli/`
- **ATD Tools**: Located at `/home/bastien/work/atd/` (accessed via MCP)

### Type System

| Type | Layer | Purpose | Examples |
|---|---|---|---|
| **CONTRACT** | BUSINESS | **Unique**; project-wide mandatory rules | `contract_atd` |
| **VISION** | BUSINESS | **Unique**; project-wide scope/philosophy | `vision_atd` |
| **REQUIREMENT** | BUSINESS | High-level business constraints | `req_matchmaking` |
| **USER_STORY** | BUSINESS | "As a [role], I want [X]" (synonym: `USECASE`, `WORKFLOW`) | `us_player_join_match` |
| **RULE** | BUSINESS / ARCHITECTURE | Single business or technical constraint | `rule_password_policy` |
| **DOMAIN** | BUSINESS | Narrative context, "The Why" | `domain_combat_philosophy` |
| **MODULE** | ARCHITECTURE | High-level grouping / service boundary | `module_frontend` |
| **SERVICE** | ARCHITECTURE | Command surface / service orchestration (CLI subcommand, MCP tool wrapper, provider) | `service_atd_serve` |
| **API** | ARCHITECTURE | Interface contracts (endpoints, RPC) | `api_auth_login` |
| **ENTITY** | ARCHITECTURE | Data models and state structures | `entity_player` |
| **UI** | ARCHITECTURE | Screen or interaction flow | `ui_match_lobby` |
| **SPECIFICATION** | ARCHITECTURE | Config schema, data schema, or interface specification | `specification_atd_config` |
| **MECHANIC** | IMPLEMENTATION | Algorithms and procedural logic | `mech_initiative` |

### Layer System (3 Tiers)

| Layer | Responsibility | Examples | Link Expectations |
|---|---|---|---|
| **BUSINESS** | Business requirements | User stories, rules | **No code links** (children link down) |
| **ARCHITECTURE** | System design & APIs | API contracts, UI components | **Links both ways** (to code + from business) |
| **IMPLEMENTATION** | Algorithms & logic | Mechanics, validation | **Only code links** (links up to architecture) |

---

## Workspace & Multi-Project Workflow

### When Working in a Multi-Project Environment

**As an AI agent**, you may operate in a workspace containing multiple related projects. Each project has its own `.atd` configuration and `docs/` folder, but all are accessible from a single workspace root.

### Agent Responsibilities for Workspace Operations

1. **ALWAYS check the active project context** before performing any ATD operations
2. **Use workspace-aware MCP tools** when available
3. **Switch context explicitly** when moving between projects
4. **Maintain awareness of cross-project dependencies**

### Workspace MCP Tool Workflow

```python
# Step 1: Check if you're in a workspace
# Call atd_workspace_list to see available projects
workspace_projects = mcp__atd__atd_workspace_list()

# Step 2: Identify the correct project for the task
# Look at file paths, @spec-link tags, or ask the user

# Step 3: Switch to the correct project context
mcp__atd__atd_workspace_use(project="upsilonbattle")

# Step 4: Perform ATD operations on the active project
# All subsequent atd_* calls operate on upsilonbattle/docs/
mcp__atd__atd_search(query="combat mechanics", scope="all")

# Step 5: If working on a different project, switch again
mcp__atd__atd_workspace_use(project="battleui")
```

### Determining the Active Project

When the user gives you a task, determine the correct project by:

1. **File path analysis**: If the task mentions `upsilonapi/` → use `upsilonapi` project
2. **@spec-link context**: If you see `@spec-link [[api_auth_login]]` → find which project owns this atom
3. **Module reference**: If the task mentions "Battle Engine" → use `upsilonbattle` project
4. **Explicit user direction**: User may specify "in the API project" or "for the UI"

**When uncertain, ask the user** which project to work on.

### Cross-Project Atom References

When creating atoms that reference other projects:

```markdown
---
id: ui_login_form
parents:
  - [[upsilonapi:api_auth_login]]  # Cross-project reference
---
```

The `project:` prefix tells ATD to look in a different project's docs folder.

### Best Practices for Agents

✅ **DO:**
- Always call `atd_workspace_list` at the start of a workspace task
- Switch project context explicitly before making changes
- Verify the active project with `atd_config(list=true)` if unsure
- Use cross-project references for shared logic

❌ **DON'T:**
- Assume you're working on the correct project without checking
- Create atoms in the wrong project's docs folder
- Ignore workspace context in monorepo environments
- Fail to switch context when moving between modules

---

## Development Workflow at UpsilonBattle

### Phase 1: Discovery & Planning 📋
**Question**: "What do we need to build?"

1. **Explore Existing Documentation**
   ```bash
   # Find atoms related to your feature idea
   mcp__atd__atd_search(query="user authentication", scope="all")
   ```

2. **Review Dependencies**
   ```bash
   # See what atoms depend on what
   mcp__atd__atd_trace(atom="uc_player_login")
   ```

3. **Check Implementation Status**
   ```bash
   # Verify if already implemented
   mcp__atd__atd_stats()
   ```

**Decision Point**: Create new DRAFT atoms or proceed with existing architecture?

> [!IMPORTANT]
> **The "No Parent, No Code" Rule**: If the user asks to implement a feature or mechanic, you MUST first execute `atd_search`. If no parent BUSINESS or ARCHITECTURE atom exists for this feature, **STOP**. Do not write code. Do not write the IMPLEMENTATION atom. You must first propose the missing BUSINESS/ARCHITECTURE atoms to the user and ask for their approval to create them.

### Phase 2: Specification 📝
**Question**: "How should this work?"

1. **Create/Update Atoms**
   ```bash
   # Create new atom with proper structure
   mcp__atd__atd_update(
     file="docs/new_feature.atom.md",
     set=["id=new_auth_flow", "type=REQUIREMENT", "layer=BUSINESS", "status=DRAFT"],
     intent="To provide secure session management",
     logic="The system must handle JWT tokens with 15-minute expiration"
   )
   ```

2. **Establish Dependencies**
   ```bash
   # Link to parent atoms
   mcp__atd__atd_weave()
   ```

3. **Define Technical Interface**
   - **API Endpoints**: What endpoints will this expose?
   - **Data Models**: What entities are involved?
   - **UI Components**: What screens need updating?

**Decision Point**: Architecture design complete and ready for implementation?

### Phase 3: Implementation 💻
**Question**: "Did we build it correctly?"

1. **Investigation Phase**
   ```bash
   # MANDATORY: Get vertical context before modifying any code
   mcp__atd__atd_trace(atom="your_atom_id", summary=true)
   ```

2. **Write Code with Traceability**
   ```go
   // Add @spec-link tags directly to implementation
   // @spec-link [[mech_action_economy_action_cost_rules]]
   func (gs *GameState) Attack(msg *message.Message, req rulermethods.ControllerAttack) {
       // implementation
   }
   ```

2. **Link Code to Architecture**
   - Place `@spec-link [[api_auth_login]]` above controller methods
   - Place `@spec-link [[ui_login_form]]` above Vue components
   - **Use specific atoms**: Not generic ones

3. **Follow Existing Patterns**
   - Copy structure from similar implementations
   - Use established error handling patterns
   - Follow existing authentication/authorization flows

**Decision Point**: Implementation complete and tests passing?

### Phase 4: Verification & Testing ✅
**Question**: "Does this actually work?"

1. **Manual Testing**
   - Test the feature manually via `upsiloncli`
   - Verify all user flows work end-to-end

2. **Create Tests with Traceability**
   ```go
   // Add @test-link tags
   // @test-link [[uc_player_login]]
   func TestPlayerLogin(t *testing.T) {
       // test implementation
   }
   ```

3. **Verify Documentation Coverage**
   ```bash
   # Check if implementation has proper @spec-link coverage
   mcp__atd__atd_trace(atom="mech_action_economy_action_cost_rules")
   ```

4. **Update Atom Status**
   ```bash
   # Mark atom as stable once implemented
   mcp__atd__atd_update(
     file="docs/mech_action_economy_action_cost_rules.atom.md",
     set=["status=STABLE"]
   )
   ```

**Decision Point**: Ready for production?

---

## ATD Tool Usage Guide

### For Feature Development

#### Finding Documentation
```bash
# Find atoms by type
mcp__atd__atd_query(field="type", search="MECHANIC")

# Find atoms by layer
mcp__atd__atd_query(field="layer", search="ARCHITECTURE")

# Semantic search
mcp__atd__atd_search(query="turn timer implementation", scope="all")
```

#### Creating New Atoms
```bash
# Create new atom (agent: Architect mode)
mcp__atd__atd_update(
  file="docs/feature_name.atom.md",
  set=["id=feature_name", "type=MECHANIC", "layer=IMPLEMENTATION", "status=DRAFT"],
  intent="To implement X functionality",
  logic="The algorithm must process Y when Z happens"
)

# Set dependencies (agent: Architect mode)
mcp__atd__atd_weave()
```

#### Checking Coverage
```bash
# Check what's implemented
mcp__atd__atd_stats()

# Check specific atom coverage
mcp__atd__atd_trace(atom="your_feature_atom")
```

### For Bug Fixing

#### Finding Related Atoms
```bash
# Search for atoms related to bug area
mcp__atd__atd_search(query="authentication error handling", scope="all")

# Trace dependencies
mcp__atd__atd_trace(atom="req_security_authorization")
```

#### Understanding Impact
```bash
# Check blast radius before changing
mcp__atd__atd_crawl()

# Find all code using the atom
grep -r "@spec-link \[\[atom_name\]\]" --include="*.go"
```

#### Updating Code & Docs
```bash
# Fix implementation
# (make code changes)

# Update atom if behavior changed
mcp__atd__atd_update(
  file="docs/affected_atom.atom.md",
  set=["logic=New behavior after fix", "status=STABLE"]
)
```

### For Code Review

#### Checking Compliance
```bash
# Check impl/test link coverage
mcp__atd__atd_check()

# Add semantic LLM compliance check per @spec-link
mcp__atd__atd_check(semantic=true)

# Check if new code violates existing atoms
mcp__atd__atd_audit()
```

#### Finding Orphans
```bash
# Find atoms with no implementation
mcp__atd__atd_crawl(gaps=true)

# Check if removed code has orphaned atoms
mcp__atd__atd_lint()
```

---

## Common Patterns & Best Practices

### DO ✅

**1. Always start with ATD**
- Never implement without first creating/updating documentation
- Use `atd_query` to find related atoms before starting

**2. Be specific with @spec-link placement**
```go
// GOOD: Specific function
// @spec-link [[mech_combat_standard_attack_computation]]
func computeDamage(attacker, defender) int {
    return max(1, attacker.attack - defender.defense)
}

// BAD: File-level tag
// @spec-link [[mech_combat_standard_attack_computation]]
package combat
```

**3. Use appropriate atom types**
- **Rules**: Single business constraints (`rule_password_policy`)
- **Mechanics**: Complex algorithms (`mech_initiative`)
- **APIs**: Interface contracts (`api_auth_login`)

**4. Update atom status progressively**
- DRAFT → REVIEW → STABLE
- Update status after implementation, after testing, and after review

**5. Weave dependencies after creating atoms**
```bash
# Always run after creating new atoms
mcp__atd__atd_weave()
```

### DON'T ❌

**1. Don't skip documentation for "simple" features**
- Even "add a button" needs ATD coverage
- Future you will thank yourself for the traceability

**2. Don't use file-level @spec-link tags**
- Place tags directly above the specific function/class being implemented
- File-level tags make it impossible to trace what code implements what

**3. Don't create overly broad atoms**
- "And" in intent = split into multiple atoms
- One atom = one state-changing rule

**4. Don't ignore atom status**
- DRAFT means "not ready yet"
- STABLE means "production-ready"
- Don't implement DRAFT atoms without reviewing

**5. Don't break existing @spec-link chains**
- When refactoring, maintain existing links
- If you need to change an atom, update it rather than creating new ones

**6. Don't reference failure reports, issues, or other documents to explain something**
- No "see the failure report," "per incident X," or "see docs/other.md" in
  code comments, atoms, or any other document
- Write the actual reasoning into the document itself (see Self-Sufficiency
  Rule above) — the only allowed cross-document link is a structural
  index → subject one

---

## Project-Specific Conventions

### Naming Patterns
- **Authentication**: `uc_auth_*` for use cases, `api_auth_*` for endpoints
- **Matchmaking**: `uc_matchmaking`, `api_matchmaking`
- **Combat**: `uc_combat_turn`, `mech_*`
- **Progression**: `uc_progression_*`, `rule_progression`
- **Characters**: `uc_player_registration`, `us_character_reroll`
- **UI**: `ui_*` (components, screens, flows)

### Atom Status Workflow
```
1. Developer creates DRAFT atom
2. Developer implements feature
3. Developer writes tests with @test-link
4. Developer requests review
5. Architect changes status to REVIEW
6. Developer approves and changes to STABLE
```

### File Organization
```
docs/
├── business/           # Requirements, user stories, rules, domain context
├── architecture/       # APIs, entities, modules, UI flows
└── implementation/     # Mechanics, algorithms, validation rules
```

---

## Getting Started with ATD

### First Time Setup
```bash
# 1. Initialize ATD in your project
cd /home/bastien/work/upsilon/projbackend
atd init

# 2. Verify configuration
cat .atd
```

### Daily Development Workflow
```bash
# 1. Check what you're working on
git status

# 2. Find related documentation
mcp__atd__atd_search(query="current task")

# 3. Plan your approach
# (Create atoms? Update existing? Link to code?)

# 4. Execute the workflow
# (Follow the phases: Discovery → Specification → Implementation → Verification)
```

---

## Troubleshooting Common Issues

### "Atom not found" errors
**Cause**: Typo in @spec-link tag or atom not created yet  
**Solution**: 
```bash
# Verify atom exists
mcp__atd__atd_query(field="id", search="your_atom_id")

# Check spelling in existing atoms
mcp__atd__atd_query(field="id", search="partial_match")
```

### "No code links found" in atd_trace
**Cause**: @spec-link tags not placed in code or ATD index out of date  
**Solution**:
```bash
# Rebuild ATD index
atd_index --force

# Verify links exist
grep -r "@spec-link \[\[atom_name\]\]" --include="*.go"
```

### Circular dependency errors
**Cause**: Atom A depends on B, B depends on A  
**Solution**:
```bash
# Check for circular dependencies
mcp__atd__atd_lint()

# Fix by removing one dependency
mcp__atd__atd_update(
  file="docs/atom_a.atom.md",
  set=["dependents=[]"]  # Remove circular reference
)
```

---

## Integration with CI/CD

### Pre-Commit Checks
```bash
# 1. Check coverage of atoms you're changing
mcp__atd__atd_trace(atom="atom_youre_modifying")

# 2. Verify tests exist
grep -r "@test-link \[\[atom_youre_modifying\]\]" tests/

# 3. Check for broken links
mcp__atd__atd_lint()
```

### Post-Commit Updates
```bash
# 1. If implementation added, mark atom STABLE
mcp__atd__atd_update(
  file="docs/implemented_feature.atom.md",
  set=["status=STABLE"]
)

# 2. If tests added, verify coverage
mcp__atd__atd_test_links(atom="implemented_feature")
```

---

## Verifying Changes to the ATD Toolkit Itself (`atd/`)

The ATD toolkit's Go code lives in **two separate Go modules**: `atd/` (module
`atd-tools`) and the nested `atd/cmd/atd/` (module `atd`, its own `go.mod`).
`go build ./...` / `go test ./...` run from `atd/` **only cover the first
module** — the nested CLI module is invisible to them, `go.work` or not. This
already shipped a five-error compile break in `cmd/atd` behind a "verified
green" build.

**Trap:** a shallow module search from the repo root misses the nested one.
`atd/cmd/atd/go.mod` is 4 path components below the repo root, so
`find . -maxdepth 3 -name go.mod` (or any similarly shallow `find`/`ls`)
returns only the root module and looks like confirmation that "there's only
one `go.mod`." It isn't — an agent drew exactly that false conclusion during
the 2026-09-18 congruence fix. Use `find . -name go.mod` (no depth cap) or
`cat go.work` to check module count, never a depth-limited search.

> [!IMPORTANT]
> **"Green" means `make -C atd verify`, nothing less.** That target builds,
> vets, and tests **both modules**, then asserts the working tree is
> unchanged (the W-1 tripwire — a test run must never leave stray diffs, see
> incident I-1). Partial verification — `go build ./...` from `atd/` alone,
> or testing only one module — is **forbidden** as a basis for calling
> anything green, for humans and agents alike. Use `make -C atd verify-race`
> for the race-enabled variant. Never report work as verified without having
> run this target.

---

## Success Metrics

### What "Good ATD Usage" Looks Like

- **Documentation Coverage**: 100% of features have atoms
- **Implementation Coverage**: 100% of code has @spec-link tags
- **Test Coverage**: 100% of critical features have tests
- **Traceability**: Perfect chain from business requirement to code to test

### Current Project Status (2026-04-17)

- **Documentation Coverage**: 243 atoms created
- **Implementation Coverage**: 421 @spec-link tags (82% accurate)
- **Test Coverage**: 40+ test files with @test-link tags
- **True Orphans**: Only 8 atoms (3% intentionally unimplemented)

### Goals for Next Quarter

- **Reduce Implementation Atoms**: Move simple mechanics to DESIGN layer (-40% target)
- **Improve Agent Guidance**: Add Claude Code specific patterns to ATD.md
- **Enhance CI Integration**: Automated BRD compliance testing via business scenarios
- **Fix ATD Tooling**: Resolve indexing and orphan detection issues

---

## Quick Reference

### Essential Commands
```bash
# Find documentation
mcp__atd__atd_query(field="type", search="RULE")

# Create new atom
mcp__atd__atd_update(file="docs/new.atom.md", set=["id=new", "type=RULE", "layer=BUSINESS"])

# Check implementation coverage
mcp__atd__atd_trace(atom="your_atom_id")

# Get narrative contextual summary (MANDATORY during investigation)
mcp__atd__atd_trace(atom="your_atom_id", summary=true)

# Unified coverage report (impl + test links)
mcp__atd__atd_check()

# Semantic compliance audit (slow, uses LLM)
mcp__atd__atd_check(semantic=true)

# Find orphaned atoms
mcp__atd__atd_crawl(gaps=true)

# Rebuild index
atd_index --force

# Run health check
mcp__atd__atd_stats()
```

### Key ATD Concepts
- **@spec-link [[atom_id]]**: Links code to documentation
- **@test-link [[atom_id]]**: Links tests to documentation  
- **Atomicity**: One rule per atom
- **Bidirectional**: Documentation ↔ Code ↔ Tests

---

## Conclusion

ATD is your **project's foundation**—not just documentation, but a living system that governs how UpsilonBattle evolves. When used correctly, it ensures:

✅ **Clear requirements** through business stories and rules  
✅ **Solid architecture** through well-designed APIs and data models  
✅ **Correct implementation** through traceable code with @spec-link tags  
✅ **Verified quality** through tests with @test-link coverage  
✅ **Easy maintenance** through clear dependency graphs and status tracking

When ATD and code are in sync, development is **predictable, verifiable, and maintainable**. When they're out of sync, you have **immediate visibility** into what's broken and why.

**Start every feature with ATD, link every implementation with @spec-link, and you'll have a project that scales gracefully with confidence.**

## Declared intent

This project records its declared intent with ATD: atoms in
`docs/*.atom.md`, linked from code by `@spec-link` / `@test-link`, managed
with the `atd` tool. `documentalist` owns it; leaders gate every change
through it (skill `intent-gating-protocol`).
