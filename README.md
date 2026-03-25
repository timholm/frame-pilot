# frame-pilot

Adaptive frame selection gateway that reduces vision LLM API costs by 3–5x on video understanding tasks.

## What it does

Frame Pilot sits between your application and vision LLM APIs (OpenAI, Anthropic, Gemini), using an EVA-inspired SPAR loop (Summary → Plan → Action → Reflection) to select only the frames needed to answer a query. A local scorer ranks frames by motion, novelty, and query-keyword signals; the downstream LLM iteratively refines the selection by requesting specific time ranges or frame indices, stopping as soon as its confidence threshold is met. This is based on the technique described in [arxiv.org/abs/2603.22918](https://arxiv.org/abs/2603.22918).

## Install

```sh
go install github.com/timholm/frame-pilot@latest
```

Or build from source:

```sh
git clone https://github.com/timholm/frame-pilot.git
cd frame-pilot
make build
```

## Usage

**Analyze a video by providing pre-extracted frames:**

```json
POST /v1/analyze
{
  "query": "Is there a person wearing a red jacket?",
  "frames": [
    {"index": 0, "timestamp_sec": 0.0, "data": "<base64-jpeg>", "media_type": "image/jpeg"},
    {"index": 1, "timestamp_sec": 5.0, "data": "<base64-jpeg>"},
    {"index": 2, "timestamp_sec": 10.0, "data": "<base64-jpeg>"}
  ],
  "provider": "openai",
  "max_frames": 8,
  "max_iterations": 3
}
```

Response:

```json
{
  "request_id": "req_abc123",
  "answer": "Yes, a person in a red jacket appears at the 5-second mark.",
  "confidence": 0.92,
  "frames_total": 3,
  "frames_used": 2,
  "iterations": 1,
  "savings_percent": 33.3,
  "usage": {
    "prompt_tokens": 1240,
    "completion_tokens": 180,
    "total_tokens": 1420,
    "estimated_cost_usd": 0.0071
  }
}
```

**Use a video URL for server-side frame extraction:**

```json
POST /v1/analyze
{
  "query": "What happens at the end of the video?",
  "video_url": "https://example.com/clip.mp4",
  "provider": "anthropic",
  "model": "claude-opus-4-6",
  "budget_usd": 0.10
}
```

**Health check:**

```sh
curl http://localhost:8080/health
# {"status":"ok","version":"..."}
```

## API

### POST /v1/analyze

Request body (`AnalyzeRequest`):

| Field | Type | Description |
|---|---|---|
| `video_url` | string | URL to video file for server-side frame extraction |
| `frames` | InputFrame[] | Pre-extracted frames (base64 JPEG/PNG) |
| `query` | string | **Required.** Natural language question about the video |
| `provider` | string | `openai` \| `anthropic` \| `gemini` (overrides config default) |
| `model` | string | Model name override |
| `max_frames` | int | Cap on total frames sent to the LLM |
| `max_iterations` | int | Cap on SPAR loop iterations |
| `budget_usd` | float | Maximum spend for this request |

`InputFrame` fields: `index` (int), `timestamp_sec` (float), `data` (base64 string), `media_type` (`image/jpeg` | `image/png`), `caption` (optional text).

Response body (`AnalyzeResponse`): `request_id`, `answer`, `confidence` (0–1), `frames_total`, `frames_used`, `iterations`, `savings_percent`, `reasoning` (per-iteration traces), `usage` (token counts + cost).

### GET /health

Returns `{"status":"ok","version":"..."}`.

### Configuration

Load from a JSON file or environment variables:

```json
{
  "server": {"host": "0.0.0.0", "port": 8080},
  "llm": {"provider": "openai", "model": "gpt-4o", "max_tokens": 4096},
  "planner": {"max_frames": 16, "max_iterations": 3, "confidence_threshold": 0.85},
  "cache": {"enabled": true, "max_items": 1000, "ttl_seconds": 3600},
  "billing": {"enabled": false, "default_budget": 1.0}
}
```

Environment variable overrides:

| Variable | Effect |
|---|---|
| `OPENAI_API_KEY` | OpenAI API key |
| `ANTHROPIC_API_KEY` | Anthropic API key |
| `GEMINI_API_KEY` | Gemini API key |
| `FRAME_PILOT_PORT` | Override server port |
| `FRAME_PILOT_PROVIDER` | Override default LLM provider |
| `FRAME_PILOT_MODEL` | Override default model |

### Go library

```go
import (
    "github.com/timholm/frame-pilot/internal/llm"
    "github.com/timholm/frame-pilot/internal/planner"
)

provider, _ := llm.NewProvider("openai", "gpt-4o", os.Getenv("OPENAI_API_KEY"))
p := planner.NewAdaptivePlanner(provider, planner.DefaultPlannerConfig())
result, _ := p.Plan(ctx, frames, "What is happening in this video?")
fmt.Println(result.Answer, result.Confidence)
```

## Architecture

```
internal/
  api/        — HTTP request/response types (AnalyzeRequest, AnalyzeResponse, etc.)
  config/     — JSON config loading with env variable overrides
  llm/        — Provider interface + OpenAI, Anthropic, Gemini backends
  planner/    — SPAR adaptive frame selection loop, scorer, reflection parser
  sampler/    — Temporal frame index utilities (uniform sampling, time-range lookup)
  cache/      — Thread-safe in-memory store with TTL eviction
```

**Data flow:**

1. Request arrives with frames + query
2. `Scorer` ranks frames by motion (pixel diff), novelty (mean inter-frame distance), and query-keyword overlap
3. `AdaptivePlanner` sends the top-K frames to the LLM with a structured reflection prompt
4. LLM returns JSON: answer, confidence, and optional `focus_time_ranges` / `focus_frame_indices`
5. If confidence < threshold and iterations remain, the planner selects the requested frames and repeats
6. Final answer, cost savings, and per-iteration traces are returned

## References

### Research Papers

- [EVA: Efficient Video Understanding with Adaptive Frame Sampling](https://arxiv.org/abs/2603.22918) — The SPAR (Summary → Plan → Action → Reflection) iterative frame selection loop that Frame Pilot implements.

### Related Projects

- [openai/evals](https://github.com/openai/evals) — Evaluation harness patterns for LLM outputs.
- [EleutherAI/lm-evaluation-harness](https://github.com/EleutherAI/lm-evaluation-harness) — Multi-provider LLM evaluation framework; informed provider abstraction design.
- [OpenBMB/MiniCPM-o](https://github.com/OpenBMB/MiniCPM-o) — Multimodal video understanding reference for frame-level reasoning.
- [modelscope/ms-swift](https://github.com/modelscope/ms-swift) — Efficient multimodal fine-tuning patterns.
- [dataelement/bisheng](https://github.com/dataelement/bisheng) — API gateway architecture for LLM routing.
- [drakkan/sftpgo](https://github.com/drakkan/sftpgo) — Go service architecture patterns for production gateways.

### Market Analysis

Target buyers are engineering teams at video SaaS companies (content moderation, media search, surveillance analytics, accessibility) spending $10K–500K/month on vision LLM API calls for video processing. Revenue model is open-core: the gateway and adaptive sampler are open-source to drive adoption, with a paid cloud tier ($0.002/video-minute processed) offering managed hosting, multi-provider failover, cost analytics dashboards, and enterprise SSO. The moat is the adaptive planning loop — competitors do static frame sampling, while Frame Pilot's query-aware iterative refinement consistently uses fewer frames for the same answer quality, creating measurable ROI that locks in customers.

## License

MIT
