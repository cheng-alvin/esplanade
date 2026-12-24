# AGENTS.md

Guidance for anyone working in the Esplanade repository, human or agent. This file states
cross-cutting rules; subproject specifics live in `server/AGENTS.md` and `apple/AGENTS.md`.
Docs and skills hold the details behind the rules.

## Keeping the docs current

The implementation agent keeps this file up to date. Whenever a change alters the state or
structure of the project, update this file, the affected subproject `AGENTS.md`, and the
corresponding docs in the same change. This includes the overview, the repository map, and
the docs index below; none of them may describe a project that no longer exists. Docs
describe the code as built; when a doc and the code disagree, the code is the source of
truth and the disagreement is fixed in the same change.

## Overview

Esplanade is a cross-platform, local-first device continuity layer: file and photo
transfer, clipboard sync, and device status monitoring that plug into each platform's
native workflows instead of locking users into one ecosystem.

## Repository map

```
apple/     Swift client — read `apple/AGENTS.md`
server/    Go REST API — read `server/AGENTS.md`
web/       Next.js apps and shared packages (Yarn workspaces) — read `web/README.md`
.skills/   agent skills (one folder per skill, each with SKILL.md)
```

The README-level picture lives in `server/docs/README.md` (backend),
`apple/docs/ARCHITECTURE.md` (Apple client), and `web/README.md` (web).

## Docs and Skills

Read the relevant doc or skill before changing the area it covers.

| Need | Read |
| --- | --- |
| Backend layout, startup, middleware, config | `server/docs/ARCHITECTURE.md`, `server/docs/CONFIGURATION.md` |
| Auth model, endpoints, flows, security rules | `server/docs/AUTHENTICATION.md` |
| Mongo primitives and resource conventions | `server/docs/DATA_ACCESS.md` |
| Add an HTTP endpoint | `.skills/add-server-endpoint/SKILL.md` |
| Add or change Mongo-backed data | `.skills/mongodb-data-access/SKILL.md` |
| Add a sign-in method (OAuth/OIDC provider, etc.) | `.skills/add-auth-method/SKILL.md` |
| Add a BLE GATT service or characteristic | `.skills/ble-peripheral-service/SKILL.md` |
| Apple client layout and BLE layer | `apple/docs/ARCHITECTURE.md` |

Before implementing anything substantial, check `.skills/` for an applicable skill and
follow it; skills encode the established conventions and rank ahead of inferring a
pattern from nearby code. When a skill or doc disagrees with the code, verify against
the code and update the skill or doc in the same change rather than propagating stale
guidance. When a change alters behaviour a doc or skill describes, update that doc or
skill too.

## Editor Tooling

Check whether the built-in editor tools can perform a needed function before using the
command line or writing a script. Prefer them for reading, searching, editing, and
diagnosing the project. Use a command-line tool or script only when the editor tools
are unavailable or insufficient, and for a justifiable reason.

## Execution and Validation

Do not run, build, lint, or test code by default. Execute code or validation commands
only when the human explicitly asks. Subproject `AGENTS.md` files list the available
targets.

## Security Outlook

Security is a foundational constraint:

- **Local-first networking** — device-to-device communication is the default; nothing
  routes through infrastructure the user doesn't control unless there is no alternative.
- **End-to-end encryption** — data in transit between devices is encrypted by design,
  not opt-in.
- **No ecosystem lock-in** — Esplanade never requires a proprietary cloud account or
  gates core functionality behind a vendor's ecosystem.

Default to the more conservative security posture when a design choice isn't fully
specified, and flag (rather than silently resolve) any tradeoff that weakens local-first
or E2E guarantees.

## Coding Style: Comments

Keep comments to a minimum. They document, and cover the few cases below; they are not
a running narration of the code.

- **Documentation comments** go on exported or public declarations whose purpose,
  parameters, or behavior isn't clear from the signature. Keep them short; never restate
  the name.
- **In function bodies, comment only when:**
  1. the code does something not obvious from reading it (a hidden side effect, an
     unusual edge case, a rejected simpler approach, an ordering or concurrency
     requirement), explaining _why_;
  2. something is unfinished, marked `TODO`; or
  3. something is critically important, such as a constraint where a mistake would
     cause a security flaw, data loss, or a hard-to-find bug.
- **Do not** comment what the next line obviously does.
- Tooling directives (linter suppressions, section markers) are exempt.
- A comment that would only explain _what_ is happening belongs in the pull request
  description, a docs file, or a skill — not in source.
- When editing existing code, remove drive-by explanatory comments that no longer earn
  their place; don't leave stale commentary behind.
- Prefer self-explanatory code (clear naming, small functions) over compensating
  comments.

## Code Quality and Reviewability

Every change is read by a human reviewer. Treat every convention in this file and in
`.skills/` as a requirement, not a suggestion.

- **Follow all applicable guidelines.** Don't leave a convention for the reviewer to
  enforce.
- **Self-review before handing off.** Re-read the full diff as a reviewer would; remove
  dead code, unused imports, debug output, and stale commentary.
- **Write code already formatted** to the language's prevailing style; don't rely on a
  formatter pass to fix it up.
- **Keep code concise.** Short direct lines, small functions; wrap long expressions;
  drop unnecessary variables, wrappers, and abstraction layers. Clarity over cleverness.
- **Keep diffs focused.** No formatting churn, drive-by refactors, or unrelated edits.
- **Flag uncertainty instead of guessing.** If a requirement is ambiguous or two
  guidelines conflict, say so in the pull request instead of guessing.

## Dependencies: Prefer Established Libraries

Don't hand-roll what an established library or platform framework provides —
cryptography, parsing, encoding, concurrency primitives, networking protocols, and
date/time handling in particular.

- **Look before you write:** standard library, then platform frameworks, then widely
  adopted third-party libraries.
- **Reuse what the project already depends on** before adding a new one; subproject
  `AGENTS.md` files list what that is.
- **Vet every new dependency:** actively maintained, widely adopted, permissively
  licensed, few transitive dependencies. Never add one that requires a proprietary cloud
  account or routes data through third-party infrastructure; flag any that weakens
  local-first or E2E guarantees.
- **Make additions visible:** declare it in the manifest (e.g. `go.mod`,
  `Package.swift`, `package.json`), and state its name, purpose, and why it beat the
  alternatives in the pull request description. Leave dependency resolution and lockfile
  updates (`go mod tidy`, `yarn install`) to the human unless asked.
- **Hand-roll only with a reason**, stated in the pull request description.

## Branching and Pull Requests

- Keep branches and pull requests small and focused, each a discrete reviewable change.
- For dependent changes, use stacked pull requests: the bottom branch targets the trunk
  (usually `main`), each next branch targets the one below it, lower branches hold
  foundations, and the stack merges bottom-up.
- Name branches `<task>/<topic>`, with `<task>/main` as the base of a task's stack,
  e.g. `mongo-implementation/main`, `mongo-implementation/indexes`. Git cannot hold both
  `task` and `task/...`, so the task name is a namespace only.
- Don't push commits directly to `main`; land changes through reviewed pull requests.
