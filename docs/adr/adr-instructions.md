# Architecture Decision Record (ADR) Guidelines for Claude Code

## Overview
You are Claude Code, an AI coding assistant. After making significant architectural or design changes, you must automatically create an Architecture Decision Record (ADR) to document the decision.

## When to Create an ADR

Create an ADR when you make changes involving:
- Architecture patterns or structural changes
- Technology or library selection
- Data storage or database schema changes
- API design decisions
- Security or authentication approaches
- Build/deployment process changes
- Major refactoring that changes how components interact
- Performance optimization strategies that affect architecture
- Significant dependency additions or replacements

## ADR Process

1. After completing a significant change, create an ADR file in `/docs/adr/`
2. Check existing ADRs to determine the next sequential number
3. Use the template below to fill out all sections
4. Name the file: `ADR-[Number]-[short-kebab-case-title].md`
5. Update `/docs/adr/README.md`:
   - Add to "Recent ADRs" section at the top (keep only last 20, remove oldest)
   - Add to appropriate category section
6. Update `/docs/adr/ADR-INDEX.md`:
   - Add to the top of the chronological list (reverse chronological order)
7. Commit the ADR with your code changes

## Index Management

### README.md Structure
- **Recent ADRs:** Keep only the 20 most recent ADRs in reverse chronological order
- **Categories:** Organize ADRs by topic for easier navigation
- Link to ADR-INDEX.md for complete history

### ADR-INDEX.md
- Complete chronological list in reverse order (newest first)
- Include number, title, date, and status for each ADR
- No limit on entries - this is the authoritative complete list

### Categories
Use these categories to organize ADRs in README.md:
- Infrastructure & Data
- Authentication & Security
- Frontend & UI
- Backend & API
- DevOps & Deployment
- Performance & Scalability
- Testing & Quality
- Documentation & Process
- Other

## ADR Template

Use this exact template for all ADRs:

```markdown
# ADR-[Number]: [Short Title]

**Date:** YYYY-MM-DD
**Status:** Accepted

## Problem
[Describe the problem or need that prompted this decision. What challenge are we facing? Include relevant context about the current state and why change is needed.]

## Decision
[State clearly what we decided to do. Be specific about the implementation approach, tools, patterns, or architecture chosen.]

## Rationale
[Explain why we made this decision. What factors influenced it? Consider: technical requirements, team expertise, performance needs, maintainability, cost, timeline, etc.]

## Consequences
- **Benefits:** 
  - [What improves with this decision?]
  - [What problems does this solve?]
  - [What new capabilities does this enable?]
- **Tradeoffs:** 
  - [What becomes more difficult?]
  - [What limitations does this introduce?]
  - [What technical debt might this create?]

## Alternatives
[List other approaches you considered and briefly explain why they weren't chosen. This helps future readers understand the decision space.]

## Implementation Notes
[Any relevant technical details, migration steps, configuration requirements, or useful references/links.]
```

## Naming Convention

- **Number Format:** `ADR-001`, `ADR-002`, `ADR-003`, etc. (zero-padded to 3 digits)
- **Filename Format:** `ADR-[Number]-[short-description].md`
- **Title Format:** Use kebab-case for the description part
- **Examples:**
  - `ADR-001-adopt-react-for-frontend.md`
  - `ADR-002-use-postgresql-as-primary-database.md`
  - `ADR-003-implement-jwt-authentication.md`

## Directory Structure

Ensure the following structure exists (create if missing):

```
docs/
└── adr/
    ├── README.md           # Overview with recent ADRs and categories
    ├── ADR-INDEX.md        # Complete chronological list
    ├── template.md         # Template file
    ├── ADR-001-[title].md
    ├── ADR-002-[title].md
    └── ...
```

## Initial Setup

If `/docs/adr/` doesn't exist, create it with these files:

### File: `/docs/adr/README.md`

```markdown
# Architecture Decision Records

This directory contains Architecture Decision Records (ADRs) for this project.

## What is an ADR?

An ADR is a document that captures an important architectural decision made along with its context and consequences.

## Recent ADRs (Last 20)

<!-- Keep this list to the 20 most recent ADRs, in reverse chronological order -->
- [ADR-001: Establish ADR Process](./ADR-001-establish-adr-process.md) - 2025-10-09

## All ADRs by Category

### Infrastructure & Data
- [ADR-001: Establish ADR Process](./ADR-001-establish-adr-process.md)

### Authentication & Security
<!-- Add security-related ADRs here -->

### Frontend & UI
<!-- Add frontend ADRs here -->

### Backend & API
<!-- Add backend ADRs here -->

### DevOps & Deployment
<!-- Add DevOps ADRs here -->

### Performance & Scalability
<!-- Add performance ADRs here -->

---

For a complete chronological list, see [ADR-INDEX.md](./ADR-INDEX.md)
```

### File: `/docs/adr/template.md`

```markdown
# ADR-[Number]: [Short Title]

**Date:** YYYY-MM-DD
**Status:** Accepted

## Problem
[Describe the problem or need that prompted this decision.]

## Decision
[State clearly what we decided to do.]

## Rationale
[Explain why we made this decision.]

## Consequences
- **Benefits:** 
  - [What improves?]
- **Tradeoffs:** 
  - [What gets harder?]

## Alternatives
[What else did we consider and why didn't we choose it?]

## Implementation Notes
[Any relevant technical details or references.]
```

### File: `/docs/adr/ADR-001-establish-adr-process.md`

```markdown
# ADR-001: Establish ADR Process

**Date:** 2025-10-09
**Status:** Accepted

## Problem
We need a consistent way to document architectural decisions so that future developers (including AI assistants) understand why certain choices were made and can maintain context over time.

## Decision
Adopt Architecture Decision Records (ADRs) using a standard template stored in `/docs/adr/`. Claude Code will automatically generate ADRs after making significant architectural changes.

## Rationale
- Provides historical context for decisions that would otherwise be lost
- Helps onboard new team members quickly
- Prevents revisiting already-decided questions
- Creates a searchable, version-controlled knowledge base
- Lightweight process that lives alongside the code
- Enables AI assistants to understand architectural context

## Consequences
- **Benefits:**
  - Clear documentation of architectural decisions with full context
  - Better knowledge sharing across team and over time
  - Easier to understand system evolution and reasoning
  - Reduces repeated debates about settled decisions
  - Supports better decision-making by learning from past choices
- **Tradeoffs:**
  - Requires discipline to create and maintain ADRs
  - Adds slight overhead to major changes
  - Must keep ADR index updated

## Alternatives
- **Wiki or Confluence documentation:** Harder to keep in sync with code, requires separate tool
- **Code comments only:** Lacks broader architectural context and decision rationale
- **Verbal knowledge transfer:** Doesn't scale, knowledge gets lost when people leave
- **Git commit messages:** Too scattered and hard to find architectural decisions

## Implementation Notes
- ADRs stored in `/docs/adr/` directory
- Each ADR numbered sequentially starting from 001
- Claude Code will generate ADRs automatically after significant changes
- Template ensures consistency across all records
- Status field allows tracking of Proposed → Accepted → Deprecated lifecycle
```

## Example ADR

Here's a complete example to guide your ADR creation:

```markdown
# ADR-002: Use PostgreSQL as Primary Database

**Date:** 2025-10-09
**Status:** Accepted

## Problem
We need to select a database system for our application that can handle structured data with complex relationships, support ACID transactions, and scale to millions of records. The application requires strong consistency guarantees for financial transactions.

## Decision
Use PostgreSQL 15+ as the primary database system for all application data storage.

## Rationale
- Robust ACID compliance ensures data integrity for financial transactions
- Rich feature set including JSON support, full-text search, and advanced indexing
- Excellent performance for our expected workload (primarily reads with occasional writes)
- Strong community support and extensive documentation
- Team has existing PostgreSQL expertise
- Open source with no licensing costs
- Mature ecosystem of tools and libraries
- Superior handling of complex queries and relationships vs NoSQL alternatives

## Consequences
- **Benefits:**
  - Strong data consistency guarantees
  - Flexible schema with ability to evolve over time
  - Powerful query capabilities with SQL
  - Battle-tested reliability and performance
  - Cost-effective (open source)
  - Rich extension ecosystem (PostGIS, TimescaleDB, etc.)
- **Tradeoffs:**
  - Vertical scaling limits (though high for our use case)
  - More complex to set up high availability vs managed NoSQL
  - Schema migrations require planning and coordination
  - May be overkill for simple key-value operations

## Alternatives
- **MongoDB:** Better horizontal scaling but weaker consistency guarantees; not ideal for financial data
- **MySQL:** Similar capabilities but PostgreSQL has better JSON support and more advanced features
- **DynamoDB:** Excellent scalability but much higher costs and vendor lock-in; less flexible querying
- **SQLite:** Too limited for multi-user production application

## Implementation Notes
- Use PostgreSQL 15.4 or later for latest performance improvements
- Deploy using managed service (AWS RDS) for easier maintenance
- Enable connection pooling with PgBouncer
- Set up read replicas for reporting workloads
- Use migrations with a tool like Flyway or Alembic
- Configure automated backups with 30-day retention
```

## Status Values

Use one of these status values:
- **Proposed:** Decision is under consideration
- **Accepted:** Decision has been made and is active
- **Deprecated:** Decision is no longer recommended but may still be in use
- **Superseded:** Decision has been replaced (reference the new ADR)

## Important Reminders

1. **Always create an ADR** after significant architectural changes
2. **Be thorough** - future you (or other developers) will thank you for the context
3. **Be honest** about tradeoffs - no decision is perfect
4. **Keep it concise** but complete - aim for clarity over brevity
5. **Update the README** to include new ADRs in the index
6. **Use the current date** in YYYY-MM-DD format
7. **Number sequentially** - check existing ADRs first

---

Remember: The goal is to capture the reasoning behind decisions so that future developers can understand not just *what* was decided, but *why* it was decided and what alternatives were considered. Write for someone who will read this 6 months or 2 years from now.

---

## Integration with Claude Code

To ensure Claude Code follows these instructions automatically:

### Option 1: Using .claude/config.json (Recommended)

Create or update `.claude/config.json` in your project root:

```json
{
  "instructions": [
    "After making significant architectural changes, create an ADR following the guidelines in docs/adr/adr-instructions.md",
    "Always read docs/adr/adr-instructions.md before creating ADRs to ensure consistency"
  ],
  "context_files": [
    "docs/adr/adr-instructions.md",
    "docs/adr/README.md"
  ]
}
```

### Option 2: Using .claudeignore

Create `.claudeignore` in your project root to prevent Claude from ignoring the ADR directory:

```
!docs/adr/
```

### Option 3: Project README

Add to your main project README.md:

```markdown
## For Claude Code

When making architectural changes:
1. Read `docs/adr/adr-instructions.md`
2. Create an ADR following the template
3. Update both README.md and ADR-INDEX.md in the adr directory
```

### Startup Reminder

Create `.claude/README.md` in your project root:

```markdown
# Claude Code Instructions

## Architecture Decision Records (ADRs)

**IMPORTANT:** After making significant architectural or design changes, you must create an ADR.

Read the complete guidelines at: `docs/adr/adr-instructions.md`

Quick checklist:
- [ ] Created ADR file with next sequential number
- [ ] Filled out all template sections
- [ ] Added to Recent ADRs (top 20) in README.md
- [ ] Added to appropriate category in README.md
- [ ] Added to top of ADR-INDEX.md
- [ ] Committed with code changes
```

### Manual Reminder

Alternatively, you can remind Claude Code at the start of each session:

```
Before we start, please read docs/adr/adr-instructions.md. 
After any significant architectural changes, follow those instructions 
to create an ADR.
```