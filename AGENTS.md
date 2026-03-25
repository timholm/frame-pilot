# frame-pilot

## Overview

Frame Pilot is a Go library and API gateway that implements EVA-inspired adaptive frame selection for vision LLM APIs. It targets engineering teams processing video through GPT-4o, Claude, or Gemini who want to reduce API costs by 3–5x without sacrificing answer quality. The core mechanism is a SPAR loop (Summary → Plan → Action → Reflection) that iteratively selects only the frames needed to answer a given query, guided by the LLM's own confidence and focus requests.

## Quick Start

```sh
make build
make test
./bin/frame-pilot --help   # binary produced once a main package is added
```

## Key Files

| File | Description |
|---|---|
| `internal/api/types.go` | HTTP request/response types: `AnalyzeRequest`, `AnalyzeResponse`, `InputFrame`, `IterationTrace`, `UsageStats`, `ErrorResponse`, `HealthResponse` |
| `internal/config/config.go` | `Load(path)` + env override (`OPENAI_API_KEY`, `ANTHROPIC_API_KEY`, `GEMINI_API_KEY`, `FRAME_PILOT_PORT`, `FRAME_PILOT_PROVIDER`, `FRAME_PILOT_MODEL`) |
| `internal/llm/provider.go` | `Provider` interface, `ChatRequest`/`ChatResponse`, `NewProvider` factory, `TextMessage`/`ImageMessage` helpers |
| `internal/llm/openai.go` | OpenAI Chat Completions backend (multimodal, base64 images) |
| `internal/llm/anthropic.go` | Anthropic Messages API backend |
| `internal/llm/gemini.go` | Google Gemini backend |
| `internal/planner/adaptive.go` | `AdaptivePlanner.Plan` — the SPAR loop; top-K initial selection; `selectFocusFrames` for subsequent iterations |
| `internal/planner/scorer.go` | `Scorer.Score` — motion (pixel diff), novelty (inter-frame distance), query-keyword overlap; `TopK` helper; `Frame` struct |
| `internal/planner/reflection.go` | `ParseReflection` (JSON extraction from LLM output), `BuildReflectionPrompt`, `BuildUserPrompt` |
| `internal/sampler/temporal.go` | `UniformIndices`, `TimestampsToIndices`, `TimeRangeIndices`, `Timestamps` — stateless frame index utilities |
| `internal/cache/store.go` | Thread-safe in-memory `Store` with TTL eviction and `HashKey` for deterministic cache keys |

## How to Extend

**Add a new LLM provider:**
1. Create `internal/llm/<name>.go` implementing the `Provider` interface (`Chat` and `Name` methods)
2. Add a case to `NewProvider` in `internal/llm/provider.go`

**Add HTTP endpoints:**
1. Create `internal/gateway/router.go` and `internal/api/handlers.go`
2. Wire `api.AnalyzeRequest` → `planner.AdaptivePlanner.Plan` → `api.AnalyzeResponse`
3. Use `config.LoadOrDefault` for server/planner settings

**Add a CLI binary:**
1. Create `cmd/server/main.go` or `main.go` with a `main` package
2. Call `config.LoadOrDefault(flagPath)`, construct `llm.NewProvider`, `planner.NewAdaptivePlanner`

**Adjust scoring weights:**
- Edit `DefaultScorerConfig()` in `internal/planner/scorer.go` (motion/diversity/temporal)
- Edit `DefaultPlannerConfig()` in `internal/planner/adaptive.go` (max frames, iterations, confidence threshold)

**Add caching to the planner:**
- Use `cache.HashKey(query, frameHashes...)` as cache key
- Store/retrieve `PlanResult` via `cache.Store.Set`/`Get`

## Testing

```sh
make test          # runs go test ./...
```

Tests live alongside source files (`_test.go`). To add a new test:
- For scorer tests: construct `[]planner.Frame` with `Caption` fields (no real image data needed for query-score tests); use `Image.Data` bytes for motion/novelty tests
- For reflection tests: pass raw LLM text strings to `planner.ParseReflection` and assert on the returned `ReflectionResult`
- For planner tests: mock the `llm.Provider` interface to return controlled JSON reflection responses
- For cache tests: use `cache.New(maxItems, ttl)` directly — no external dependencies
