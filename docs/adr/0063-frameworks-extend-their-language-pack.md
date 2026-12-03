# ADR-0063: A framework's competencies extend its language's domain pack

**Status:** Accepted

## Context

PyLearn's Go course added a Laravel for Go route (`go.laravel.com`, beta 0.x) beside its systems route. ALP had to decide whether the framework gets its own domain pack (for example `domains/laravel-go/`, IDs `laravel-go.*`) or an area of the Go pack (`go.laravel.*`).

Facts from ALP's own design:

- A Domain Pack is a subject such as Go or Rust (GLOSSARY), and competency truth is scoped to learner × domain (ADR-0055). A Laravel for Go app is Go code: its evidence about `context`, transactions or goroutine safety is Go evidence.
- Prerequisites resolve only inside one pack (`Pack.Validate`). Every Laravel for Go capability rests on Go ones (`go.runtime.context`, `go.backend.http-stdlib`, `go.database.transactions`), and plans sequence units by that prerequisite graph.
- A mapping may declare several packs, so a second pack would map; but `alp learning` plans and diagnoses one domain at a time and the Go pack's teaching policy (transfer anti-patterns, the production bar) would have to be duplicated.

## Decision

A framework or library ecosystem built on a language is an area of that language's domain pack, not a separate pack. Laravel for Go is the `laravel` area of the Go pack (`go.laravel.*`), with the stdlib competencies as its prerequisites and `ecosystem-choice` or `security-sensitive` freshness. Its version and docs are recorded in the pack's `verifiedAgainst`.

The pack's stance against framework-driven design (`go.backend.routing-middleware`, `go.architecture.abstraction`) still applies inside the framework: the Laravel competencies teach the framework on top of `net/http` and `context`, not instead of them.

A separate pack is right only for a different subject, such as another language.

## Consequences

- One competency model per learner per language; evidence from framework work and stdlib work accumulates in one place.
- Framework competencies can require language competencies, so planning keeps its prerequisite order.
- A framework release that breaks APIs re-verifies the area (`verifiedAgainst`) without touching the rest of the pack.
- Adding a framework area is an additive pack change (a patch release while the pack is 0.x, see `docs/DOMAIN_VERSIONING.md`).

## Alternatives considered

- **A `laravel-go` pack.** Rejected: its competencies could not declare Go prerequisites, and learner truth about Go would split across two domains.
