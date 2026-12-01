# AGENTS.md

Guidance for AI coding agents working in the Esplanade repository.

## Project Overview

Esplanade is a cross-platform device continuity layer spanning Windows, macOS, Linux,
Android, and iOS. It provides file and photo transfer, clipboard sync, and device status
monitoring, integrating with each platform's native workflows rather than locking users
into a single ecosystem.

The project has two main components:

- **Go 1.23 REST API backend** — `server/`
- **Swift multi-platform client** — `apple/`, built around a shared `EsplanadeCore`
  package consumed by `EsplanadeiOS` and `EsplanadeMacOS`

## Agent Skills

Before implementing any substantial code, inspect `.skills/` for a suitable predefined
skill. Each skill lives in its own subdirectory with a `SKILL.md` describing when and
how to use it (e.g. adding a server endpoint, MongoDB data access patterns). Read and
follow applicable skills before implementation; they encode the project's established
conventions and are the first source of truth, ahead of inferring a pattern from the
surrounding code. When a skill's conventions and the current codebase disagree, verify
against the codebase and update the skill rather than propagating stale guidance.

## Editor Tooling

Always first check whether the built-in editor tools can perform a needed function
before using the command line or writing a Python script. Prefer those tools for
reading, searching, editing, and diagnosing the project. Use a command-line tool or
script only when the editor tools are unavailable or insufficient, and only when there
is a justifiable reason to do so.

## Execution and Validation

Do not automatically run, build, lint, or test code by default. Only execute code or
run validation commands when the human explicitly requests it.

## Security Outlook

Esplanade treats security as a foundational constraint, not an add-on:

- **Local-first networking** — device-to-device communication is the default; nothing
  should route through infrastructure the user doesn't control unless there's no
  alternative.
- **End-to-end encryption** — data in transit between devices is encrypted by design,
  not opt-in.
- **No ecosystem lock-in** — this is a security and trust property as much as a
  product one; Esplanade should never require a proprietary cloud account or gate core
  functionality behind a vendor's ecosystem.

Agents should default to the more conservative security posture when a design choice
isn't fully specified, and flag (rather than silently resolve) any tradeoff that weakens
local-first or E2E guarantees.

## Go Backend Conventions

- Match existing patterns before writing new code: yaml tags on config structs,
  `ESPLANADE_`-prefixed env overrides, the middleware chain ordering (RequestID →
  Logging → Recovery → CORS), and the graceful shutdown sequence in `main.go`.
- Use `respond.JSON()` / `respond.Error()` for all HTTP responses — never write raw
  JSON.
- MongoDB access: build on the thin `db/mongo` primitives — `esmongo.Manager[T]`
  for the common CRUD operations on a collection, instantiated with the
  resource's document type (raw `*mongo.Collection` stays available via
  `Manager.Collection()`), `esmongo.Base` for document identity and
  `esmongo.BaseAudited` for audit, soft-delete, and TTL fields. Don't grow a
  heavier repository layer; resource packages build their own typed `bson.M`
  filters (never from raw client input) and own soft deletes (`deleted_at`) and
  TTL indexes.
- Keep lookups side-effect free: a `Find*` query must not insert on a miss.
  Split lookup from creation (`FindDevice` vs `RegisterDevice`); records are
  created by an explicit onboarding/creation operation, not implicitly during
  authentication.
- Route Mongo errors through `db/mongo/errors.go`'s `TranslateError()` rather than
  checking `mongo.Is...` directly.
- Sentinel errors belong to the package that owns the behaviour they represent
  (`auth.ErrInvalidCredentials`, `esmongo.ErrNotFound`) — no central errors package,
  and no names that repeat the package (`AuthErr...`). Compare with `errors.Is`.
- Known build gap: `go.sum` needs a local `go mod tidy` before the server compiles
  cleanly; no test scaffolding exists yet.

## Swift/iOS Conventions

- BLE code uses `@MainActor` isolation throughout — preserve that when extending
  `PeripheralServiceManager`, `PeripheralService`, or `PeripheralCharacteristic`.
- iOS design philosophy: deliberate minimalism. No filler UI (quick actions, stat cards,
  tips banners); favor native iOS interaction patterns; embrace empty space rather than
  filling it.
- Carry the "What → Where" interaction model (select content, then select a
  destination device) into other screens where it fits, rather than reinventing the flow
  per-feature.

## Coding Style: Comments

Keep comments to a minimum. They exist for documentation and for the few cases below,
not as a running narration of what the code does.

- **Documentation comments** (Go doc comments, Swift `///`) go on exported or public
  declarations whose purpose, parameters, or behavior isn't clear from the signature.
  Keep them short, and don't write one that only restates the name.
- **In function bodies, comment only when:**
  1. the code does something that isn't obvious from reading it (a hidden side effect,
     an unusual edge case, a rejected simpler approach, or an ordering or concurrency
     requirement), explaining _why_;
  2. something is unfinished, marked with `TODO`; or
  3. something is critically important, such as a constraint where a mistake would
     cause a security flaw, data loss, or a hard-to-find bug.
- **Do not** comment anything else, especially what the next line obviously does
  (`// increment counter`, `// loop over items`).
- Tooling directives (`//nolint`, `// MARK:`) are not commentary and are exempt.
- If a comment would only explain _what_ is happening, it belongs in the chat response
  to the user, a docs markdown file, or a relevant skill — not in the source file.
- When editing existing code, remove drive-by explanatory comments that no longer earn
  their place; don't leave stale commentary behind.
- Prefer making code self-explanatory (clear naming, small functions) over compensating
  with a comment.

## Code Quality and Reviewability

Every change an agent produces is read by a human reviewer. Write code that is clean,
consistent, and easy to review, so the reviewer's time goes to design and correctness
rather than style corrections. Treat every styling and convention guideline in this
file (and in `.skills/`) as a requirement, not a suggestion.

- **Follow all applicable guidelines.** Do not leave a convention for the reviewer to
  enforce. If a change touches Go or Swift code, it must satisfy the matching
  conventions section, the comment policy, and any relevant skill.
- **Self-review before handing off.** Re-read the full diff as a reviewer would. Remove
  dead code, unused imports, debug output, and leftover or stale commentary, and fix
  any style violations before presenting the work.
- **Write code already formatted.** Match standard formatting (`gofmt` for Go, standard
  Swift style for Swift) as you write, so diffs contain only meaningful changes. This
  does not require running a formatter; see Execution and Validation.
- **Keep code concise.** Prefer short, direct lines and small functions. Wrap long
  expressions instead of letting lines sprawl, and drop unnecessary variables, wrappers,
  and abstraction layers. Concise does not mean cryptic: choose clarity over cleverness.
- **Keep diffs focused.** Do not mix formatting churn, drive-by refactors, or unrelated
  edits into a change. Anything outside the task's scope belongs in its own branch.
- **Flag uncertainty instead of guessing.** If a requirement is ambiguous, or two
  guidelines appear to conflict, say so in the chat response rather than silently
  picking an interpretation.

## Dependencies: Prefer Established Libraries

Do not hand-roll functionality that an established library or the platform's own
framework already provides. Agents can produce code that looks correct but is subtly
wrong, especially in areas such as cryptography, parsing, encoding, concurrency
primitives, networking protocols, and date/time handling. Mature dependencies have been
widely tested and audited, and are far more trustworthy than freshly generated code.

- **Look before you write.** Before implementing any non-trivial utility, check in this
  order: the language's standard library, the platform's frameworks (e.g. Go's standard
  library, Apple's CryptoKit and Network frameworks), then widely adopted third-party
  libraries.
- **Reuse what the project already depends on.** If an existing dependency (e.g. `zap`,
  `uuid`, `yaml.v3`) covers the need, use it rather than adding a second library for the
  same job.
- **Vet every new dependency.** It should be actively maintained, widely adopted,
  permissively licensed, and light on transitive dependencies. The Security Outlook
  applies: never add a dependency that requires a proprietary cloud account or routes
  data through third-party infrastructure, and flag any that weakens local-first or E2E
  guarantees.
- **Make additions visible.** Declare the dependency in `go.mod` or `Package.swift`, and
  state its name, purpose, and why it was chosen over alternatives in the chat response
  so the reviewer can evaluate it. Leave running `go mod tidy` or package resolution to
  the human unless explicitly asked; see Execution and Validation.
- **Hand-roll only with a reason.** Custom implementations are acceptable when no
  suitable library exists, or when a dependency would be disproportionate to a few lines
  of straightforward code. Say why in the chat response.

## Branching & PR Policy for Agent Output

Agent-generated code must be developed on a dedicated task-grouped branch. The
`vibes/` prefix is optional; it is not required for agent-generated work.

- Break work into small, focused branches and pull requests. Each pull request should
  represent a discrete, reviewable change; do not bundle unrelated concerns into one
  branch merely because they are part of the same larger effort.
- For dependent changes, agents may use GitHub stacked pull requests. The bottom branch
  should target the trunk (usually `main`), and each subsequent branch should target the
  branch immediately below it. Keep each layer independently reviewable, with lower
  branches containing foundational changes and higher branches containing changes that
  depend on them. Stacked pull requests must be merged from the bottom up.

Use a descriptive task name as the branch group and use slash-separated names
for related branches. Reserve the `main` subbranch as the base branch for each
task group. For example:

- `mongo-implementation/main` is the base branch for the task group.
- `mongo-implementation/config-error-handling` is a focused branch based on that
  task group.
- `mongo-implementation/indexes` is another focused branch in the same group.

This convention is supported by standard Git branch references. However, Git treats `/`
as a hierarchy separator: a branch named `mongo-implementation` cannot coexist with
branches named `mongo-implementation/...`. Reserve the task name as a namespace and use
`mongo-implementation/main` as its base branch instead. Feature branches should be based
on the reserved `main` subbranch and should not replace it.

Agents must not push agent-generated commits directly to `main` or to a human-owned
feature branch. Keep agent work on the task-grouped branch until a human reviews it.

After human review, the human reviewer decides whether to rename, merge, or otherwise
reorganize the branch.
