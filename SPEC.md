# frame-pilot

**Language:** Go
**Source:** https://arxiv.org/abs/2603.22918
**Estimated lines:** 5500

## Problem

Companies processing video through vision LLMs (GPT-4o, Claude, Gemini) waste 60-80% of API costs on redundant or irrelevant frames, with no intelligent way to decide which frames actually matter for a given query.

## Solution

Frame Pilot is a Go API gateway that sits between your application and vision LLM APIs, implementing EVA-inspired query-driven adaptive frame selection. It uses a lightweight local scoring model to plan which frames to extract, iteratively refines its selection via a summary-plan-action-reflection loop against the downstream LLM, and caches intermediate reasoning. The result is 3-5x cost reduction on video understanding tasks with equivalent or better accuracy than uniform sampling.

## Expected Files

["main.go","cmd/server.go","cmd/cli.go","internal/gateway/router.go","internal/gateway/middleware.go","internal/planner/adaptive.go","internal/planner/scorer.go","internal/planner/reflection.go","internal/sampler/keyframe.go","internal/sampler/temporal.go","internal/sampler/scene_detect.go","internal/llm/provider.go","internal/llm/openai.go","internal/llm/anthropic.go","internal/llm/gemini.go","internal/cache/store.go","internal/cache/embedding.go","internal/video/decoder.go","internal/video/thumbnail.go","internal/api/handlers.go","internal/api/types.go","internal/billing/meter.go","internal/billing/budget.go","internal/config/config.go","pkg/client/client.go","pkg/client/options.go"]

## Research Papers

This product is based on the following research papers. READ these to understand the technique you are implementing:

- 2603.22918


## Reference Implementations

Existing repos that informed this design. STUDY these for prior art and patterns to improve on:

- openai/evals
- EleutherAI/lm-evaluation-harness
- OpenBMB/MiniCPM-o
- modelscope/ms-swift
- https://github.com/openai/evals
- https://github.com/EleutherAI/lm-evaluation-harness
- https://github.com/akveo/react-native-ui-kitten
- https://github.com/dataelement/bisheng
- https://github.com/drakkan/sftpgo
- https://github.com/modelscope/ms-swift
- https://github.com/OpenBMB/MiniCPM-o


## Market Analysis

Target buyers are engineering teams at video SaaS companies (content moderation, media search, surveillance analytics, accessibility) spending $10K-500K/month on vision LLM API calls for video processing. Revenue model is open-core: the gateway and adaptive sampler are open-source to drive adoption, with a paid cloud tier ($0.002/video-minute processed) offering managed hosting, multi-provider failover, cost analytics dashboards, and enterprise SSO. The moat is the adaptive planning loop — competitors do static frame sampling, while Frame Pilot's query-aware iterative refinement consistently uses fewer frames for the same answer quality, creating measurable ROI that locks in customers.
