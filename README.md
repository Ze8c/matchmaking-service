# Matchmaking Service

A profile-based matchmaking service: an inexpensive vector-based gate (using cosine similarity of
embeddings) followed by costly LLM-based scoring for pairs that cross a certain threshold.

## Architecture

```mermaid
flowchart LR
    C[Client] -->|POST /queue| API[httpapi]
    C -->|GET /queue/status| API
    API --> UC[usecase/matchmaking]
    UC --> DOM[domain]
    UC --> Q[(QueueRepository)]
    UC --> V[(VectorIndex)]
    UC --> L[(LLMScorer)]
    UC --> S[(SessionRepository)]
    UC --> N[(Notifier)]
    W[matcher_worker] --> DOM
    W --> Q
    W --> V
    W --> L
    W --> S
    W --> N
```

## Hexagonal layout

- `internal/domain/` — pure business logic: `profile`, `queue`, `matching`, `session`.
  Imports nothing from `internal/` except sibling domain packages.
- `internal/port/outbound/` — interfaces declared by the consumer (`usecase`).
  Adapters implement them; the domain knows nothing about them.
- `internal/usecase/matchmaking/` — orchestration: `Service` (Enqueue/Cancel/Status)
  and `Worker` (background two-stage matching).
- `internal/adapter/inbound/httpapi/` — HTTP transport and middleware.
- `internal/adapter/inbound/httpapi/handlers/` — HTTP handlers.
- `internal/adapter/outbound/memory/` — in-memory implementations of ports (MVP).
- `internal/adapter/outbound/llm/` — fake LLM scorer (deterministic).
- `internal/platform/` — config, logger (`slog`), metrics (Prometheus), shutdown.

## Key decisions

### Two-stage matching

1. **Vector gate** (cheap): for each waiting user we look up top-K neighbours
   in `VectorIndex` by cosine similarity. Pairs below `VECTOR_THRESHOLD` are
   dropped.
2. **LLM scoring** (expensive): only the top-K pairs that survive the gate
   reach `LLMScorer`. Results are cached by `PairKey(min, max)` — repeated
   ticks don't burn tokens.

This keeps cost under control: ~90% of pairs are filtered out without any LLM call.

### Atomic claim

`QueueRepository.ClaimPair(a, b)` atomically transitions both entries from
`waiting` to `matched` (under a `sync.Mutex` in-memory; in PostgreSQL it would
be `UPDATE ... WHERE status='waiting' RETURNING`). Returns `false` if either
entry is no longer `waiting`.

Guarantee: a user can never end up in two active sessions, even when several
workers or ticks race for the same pair.

### Self-match protection

`VectorIndex.Search` returns the user themselves as a candidate (`score = 1.0`).
The worker filters `c.UserID == e.UserID()`, and `ClaimPair` additionally
rejects `a == b` — the invariant "a pair must be two distinct users" is
enforced at the lowest layer.

### Graceful shutdown

`internal/platform/shutdown.WaitSequential` accepts a list of hooks with
per-hook timeouts and a shared budget. A panic inside a hook is caught by
`recover` and turned into an error; the remaining hooks still run. A second
SIGINT kills the process unconditionally (default signal handlers are restored).

### Observability

- `slog` — JSON logs to stdout.
- Prometheus: `queue_size`, `matches_total`, `llm_calls_total`, `llm_errors_total`,
  `llm_latency_seconds`, `claim_conflicts_total`, `vector_searches_total`,
  `http_requests_total`, `http_request_latency_seconds`.

## Running

```bash
cp .env.example .env
make run
```

Проверка:

```bash
make smoke
make test
make test-race
make lint
```