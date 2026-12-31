# AGENTS.md

Instructions for AI agents working in this repository.

Two principles override convenience:

1. **Code explains itself.** Improve the code before reaching for a comment.
2. **Build the real solution.** Use proven infrastructure, not temporary stand-ins.

## Code Style

1. No single-line struct initialization

## Self-documenting code

Express intent through names, types and structure.

- Name things after their domain meaning: `overdueInvoices`, not `filteredList`.
- Include units in names when the type does not carry them: `timeoutMs`, `sizeBytes`.
- Replace magic values with named constants or enums.
- Extract a complex condition or block into a well-named function or variable.
- Encode constraints in types and schemas so invalid states are hard to represent.
- Describe behavior in test names: `rejects_expired_token`, not `test_token_2`.

```ts
// Avoid
// check if user can get a refund
if (o.status === 3 && Date.now() - o.paidAt < 2592000000) { ... }

// Prefer
const REFUND_WINDOW_MS = 30 * 24 * 60 * 60 * 1000;

const isRefundable = (order: Order, nowMs: number) =>
  order.status === OrderStatus.Paid && nowMs - order.paidAtMs < REFUND_WINDOW_MS;

if (isRefundable(order, Date.now())) { ... }
```

### When a comment is allowed

Write one only for what the code cannot express:

- Why a non-obvious decision was made, or why the obvious approach fails.
- An external constraint: a protocol rule, vendor bug or regulation, with a link.
- A safety, security, concurrency or performance hazard.
- Public API documentation, license headers and tool directives that are required.

Never add comments that restate the code, narrate your change, mark sections or
keep dead code. Do not strip existing comments that explain _why_; update them
when the behavior they describe changes.

## No temporary approaches

Do not deliver:

- In-memory maps, local files or process globals as the store for durable or shared state.
- In-process queues or fire-and-forget tasks for work that must survive a restart.
- `sleep` calls or in-process locks to coordinate across instances.
- Mocks, stubs, hardcoded responses or fake data in production code paths.
- Swallowed errors, disabled tests, or suppressed lint and type checks to get a pass.
- `TODO: fix later`, "for now" branches, or `v2`/`new` copies beside the old code.

Fix root causes rather than symptoms. If the complete solution is blocked or
exceeds the task's scope, stop and explain the blocker and options. Do not
silently ship a workaround.

## Production-grade dependencies

You may rely on the tools below without justifying them against a homemade
alternative. Use what the repository already runs before adding something new.

| Need                                                         | Use                    |
| ------------------------------------------------------------ | ---------------------- |
| Durable, relational or transactional data                    | PostgreSQL, MongoD     |
| Cache, rate limits, sessions, short-lived shared state       | Redis                  |
| Event streams, replay, high-throughput fan-out               | Kafka                  |
| Task queues, routing, per-message acknowledgement            | RabbitMQ               |
| Reverse proxy, TLS termination, load balancing, static files | Nginx                  |
| Packaging and local environments                             | Docker, Docker Compose |
| Orchestration, scaling, rollout                              | Kubernetes             |

Permission is not a requirement: add a dependency only when the task needs it.
A pure function needs no cache, and PostgreSQL alone often suffices. Do not run
Kafka and RabbitMQ together unless each has a distinct need.

For anything not listed, prefer mature, actively maintained libraries, and ask
before introducing a new infrastructure service.

### Using them properly

- **All services:** configure through environment variables; keep secrets out of
  code, images and Git. Set timeouts, use bounded retries with backoff and
  jitter, and shut down gracefully.
- **PostgreSQL:** change schemas only through versioned migrations. Enforce
  integrity with constraints, use parameterized queries, pool connections, and
  index for real query patterns.
- **Redis:** set a TTL on cache entries. Do not make it the only copy of data
  that cannot be lost.
- **Kafka and RabbitMQ:** assume messages can be delivered more than once and
  make consumers idempotent. Acknowledge or commit after processing succeeds,
  and route repeated failures to a dead-letter destination. Use a transactional
  outbox when a database write and a published message must agree.
- **Nginx:** keep configuration in version control and set explicit timeouts and
  body size limits.
- **Docker:** pin image versions, use multi-stage builds, and run as non-root.
  Never use `latest`.
- **Kubernetes:** keep manifests in version control. Define resource requests,
  memory limits, and suitable readiness and liveness probes.

### Local development and tests

- Run real dependencies through Docker Compose, on the same major versions as production.
- Run integration tests against real services, for example with Testcontainers.
  Do not replace PostgreSQL with SQLite or a broker with an in-memory fake.
- Test doubles are fine in unit tests and for third-party APIs you do not control.

## Before finishing

- [ ] Names and structure convey intent; each remaining comment explains _why_.
- [ ] No placeholder, workaround or dead code remains.
- [ ] State and queued work survive a restart and work with multiple instances.
- [ ] Failure paths are handled and tested.
- [ ] Every new dependency is needed, version-pinned and configured for production.
- [ ] Formatter, linter, type checks and tests pass, or you have reported what
      failed or could not be run.
