# frame-pilot

## Build & Test
- Build: make build
- Test: make test
- Language: Go

## Instructions
- Read SPEC.md for full requirements
- Implement all functionality described in SPEC.md
- Write real tests that pass
- Run make test before finishing

## Architecture

All logic lives under `internal/`:

- `internal/api/` — HTTP API types only (no server or handlers yet); defines the request/response contract
- `internal/config/` — `Load(path)` reads a JSON config file, then `applyEnv` overlays env vars; `LoadOrDefault` is the safe fallback
- `internal/llm/` — `Provider` interface with `Chat(ctx, ChatRequest) (*ChatResponse, error)`; `NewProvider(name, model, apiKey)` returns the right backend
- `internal/planner/` — `AdaptivePlanner.Plan(ctx, []Frame, query)` runs the SPAR loop; `Scorer.Score` returns frame indices sorted by composite score; `ParseReflection` extracts structured LLM output
- `internal/sampler/` — stateless frame index utilities; no external dependencies
- `internal/cache/` — `Store` with `Set`/`Get`/`Delete`; `HashKey` for cache key construction

Entry point: no `main.go` exists yet. The Makefile targets `./...` and will produce a binary once a `main` package is added under `cmd/` or root.

## Patterns

**Error handling:** wrap errors with `fmt.Errorf("context: %w", err)`; return `nil, err` from functions — no panics in library code.

**Config:** use `config.LoadOrDefault(path)` at startup; individual packages accept their config structs directly (e.g. `PlannerConfig`, `ScorerConfig`) rather than the global `Config`.

**LLM provider:** always go through the `llm.Provider` interface; construct via `llm.NewProvider(name, model, key)`. Providers are swappable at runtime per-request.

**Scoring weights:** motion (0.5), diversity/novelty (0.3), temporal (0.2) plus a 0.4 multiplier for query score. Weights are in `ScorerConfig` and `PlannerConfig`.

**Reflection parsing:** `ParseReflection` is tolerant — it strips markdown fences and falls back to a low-confidence `ReflectionResult` rather than returning an error. Callers should always check `Sufficient` and `Confidence`.

**Testing:** table-driven tests; test files sit alongside the package they test (`_test.go` suffix). Use `planner.Frame{Caption: "..."}` for scorer tests without real image data.

## Common Tasks

- Add a new LLM provider: implement `llm.Provider` in `internal/llm/`, add a case to `NewProvider` in `provider.go`
- Add HTTP handlers: create `internal/gateway/` or `internal/api/handlers.go`; wire to `api.AnalyzeRequest`/`api.AnalyzeResponse`
- Change scoring weights: edit `DefaultScorerConfig()` in `internal/planner/scorer.go` or `DefaultPlannerConfig()` in `adaptive.go`
- Fix a planner bug: look in `internal/planner/adaptive.go` (`selectFocusFrames`, `buildChatRequest`)
- Add a CLI: create `cmd/` with a `main` package; use `config.LoadOrDefault`
- Run tests: `make test`
