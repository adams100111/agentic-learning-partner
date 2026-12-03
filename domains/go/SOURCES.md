# Go Domain Source Map

> This file defines source authority for the Go pack. Existing PyLearn Go documents are candidate references only.

## Current verified runtime baseline

Verified: 2026-10-05.

- Go 1.27 release notes: https://go.dev/doc/go1.27
- Go release history: https://go.dev/doc/devel/release
- Go 1.27 release announcement: https://go.dev/blog/go1.27

Go 1.27.0 was released on 2026-08-19. The release history shows Go 1.27.1 on 2026-09-01.

## Official references by area

- Language specification: https://go.dev/ref/spec
- Effective Go: https://go.dev/doc/effective_go
- Modules reference: https://go.dev/ref/mod
- Memory model: https://go.dev/ref/mem
- Context: https://pkg.go.dev/context
- net/http: https://pkg.go.dev/net/http
- errors: https://pkg.go.dev/errors
- sync: https://pkg.go.dev/sync
- testing: https://pkg.go.dev/testing
- runtime/pprof: https://pkg.go.dev/runtime/pprof
- diagnostics: https://go.dev/doc/diagnostics
- vulnerability management: https://go.dev/doc/security/vuln/

## Go 1.27 features relevant to the pack

The official Go 1.27 release material currently supports teaching, where relevant:

- generic methods;
- promoted-field selectors in struct literals;
- encoding/json/v2;
- the standard-library uuid package;
- goroutine leak profiles;
- current runtime/toolchain changes.

These are version-sensitive and should be rechecked when Go 1.28 becomes the target.

## Ecosystem-source rule

No ecosystem library is selected solely because PyLearn currently uses it.

For libraries such as routers, PostgreSQL drivers, SQL generators, migration tools, validation packages, WebSocket libraries, retry/circuit-breaker libraries, OpenTelemetry integrations, test containers, CLIs, or deployment tooling:

1. identify the competency need first;
2. evaluate current maintained candidates;
3. prefer primary docs/repositories;
4. record `lastVerified`;
5. document why the chosen tool is the current teaching default;
6. teach the underlying Go contract so replacing the library does not invalidate the mental model.

## Laravel for Go (`go.laravel.*`)

lastVerified: 2026-12-03. Status: **beta (experimental)**; 0.x releases may break APIs, so every claim is re-verified against the docs of the version being taught.

- Docs (0.x, 67 pages; each page as Markdown at `https://laravel.com/go/docs/0.x/<page>.md`): https://laravel.com/go/docs/0.x
- Module `go.laravel.com`, versions v0.1.0 (2026-12-02) and v0.1.1 (2026-12-03): https://proxy.golang.org/go.laravel.com/@v/list
- Framework source: https://github.com/laravel/go-framework (branch `0.x`); application skeleton: https://github.com/laravel/go
- Requires Go 1.27 or later (installation page); the docs use generic methods, new in Go 1.27.

Which competency covers each docs page is pinned by `TestGoPackCoversEveryLaravelForGoDocsPage` (`internal/domain/laravel_go_test.go`). A new framework version or docs page updates that table when the pack is re-verified.

The framework is built on `net/http`, `context` and explicit registries, so the stdlib competencies are prerequisites of the Laravel ones and `go.backend.routing-middleware` and `go.architecture.abstraction` keep applying inside it.

## Systems-route ecosystem references

lastVerified: 2026-12-03 (latest versions from proxy.golang.org). Teach the Go contract first; each library is the current default, not the competency.

| Competency | Primary sources | Version checked |
|---|---|---|
| `go.testing.synctest` | https://pkg.go.dev/testing/synctest | Go 1.27 stdlib |
| `go.database.migrations` | https://github.com/pressly/goose | goose v3.30.2 |
| `go.backend.caching` | https://github.com/redis/go-redis, RFC 9111 | go-redis v9.24.1 |
| `go.realtime.websockets` | https://github.com/coder/websocket | v1.8.15 |
| `go.realtime.sse` | https://html.spec.whatwg.org/multipage/server-sent-events.html, https://pkg.go.dev/net/http#ResponseController | Go 1.27 stdlib |
| `go.distributed.job-queues` | https://riverqueue.com/docs/transactional-enqueueing | river v0.51.2 |
| `go.distributed.rpc` | https://connectrpc.com/docs/go/getting-started, https://grpc.io/docs/languages/go/ | connect v1.21.1, grpc v1.85.0 |
| `go.distributed.messaging`, `go.distributed.outbox` | https://microservices.io/patterns/data/transactional-outbox.html | concept |
| `go.performance.pgo-gc-tuning` | https://go.dev/doc/pgo, https://go.dev/doc/gc-guide | Go 1.27 |
| `go.operations.kubernetes` | https://kubernetes.io/docs/concepts/workloads/controllers/deployment/, https://kubernetes.io/docs/concepts/containers/container-lifecycle-hooks/ | Kubernetes docs, 2026-12-03 |
| `go.operations.kubernetes-client` | https://github.com/kubernetes/client-go | client-go v0.37.3 |
| `go.operations.operators` | https://book.kubebuilder.io/, https://kubernetes.io/docs/concepts/extend-kubernetes/operator/ | controller-runtime v0.25.3 |
| `go.clients.desktop` | https://github.com/wailsapp/wails | v2.17.1 (v3.1.0 also published) |
| `go.clients.terminal-ui` | https://github.com/charmbracelet/bubbletea | v2.2.0 |
| `go.clients.wasm` | https://go.dev/wiki/WebAssembly, https://pkg.go.dev/syscall/js | Go 1.27 |

## PyLearn

Useful references:

- `adams100111/pylearn/docs/go/CONSTITUTION.md`
- `adams100111/pylearn/docs/go/CURRICULUM_OVERVIEW.md`

They are input for comparison and platform mapping, not source authority.
