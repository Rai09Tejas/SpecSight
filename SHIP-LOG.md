# SpecSight ship log

## Version 1 — Go core

- Multi-source retrieval: docs/search and GitHub REST API.
- Concurrent retrieval with quick/deep query decomposition.
- Nebius OpenAI-compatible synthesis with grounded fallback.
- Architectural Trade-Off Brief JSON and Markdown output.
- HTTP health and research endpoints.
- Bounded Nebius timeout, strict request-body validation, request cancellation, and invalid-endpoint protection.
- React/Vite frontend with research intake, progress states, brief rendering, source links, and responsive layout.
- Fixed frontend startup crash caused by importing a non-existent Lucide GitHub brand icon; verified the live page renders its main heading and six interactive buttons.
- Added [TESTING.md](./TESTING.md) with the end-to-end user path and clarified the product purpose and `[UNVERIFIED]` fallback meaning at the top of the frontend.
- Added root [vercel.json](./vercel.json) for the `frontend/` Vite build and labeled the UI sections as distinct QUESTION and ANSWER stages.
- Added a dependency-free Python client wrapper under [python/](./python/) with typed sync/async API access and a `specsight` CLI; it does not duplicate the Go research pipeline.
- Added [python/register_agent.py](./python/register_agent.py) to register the deployed chat endpoint with Agentverse using environment-provided credentials; no keys are stored in the repository.

## Verification

- `gofmt` completed.
- Go unit tests are included in `architect/synthesis_test.go`.
- Local `go test` is currently blocked by the installed Go toolchain missing its `vet` binary; rerun in CI or a standard Go installation.
- Four independent checks completed: two testers, a PRD reviewer, and a technical-lead user simulation.
- Frontend diagnostics report no errors; `npm run build` still needs to be run in a Node-enabled environment.
- Python wrapper diagnostics report no errors; direct interpreter execution was blocked by the host sandbox.
- Agentverse registration helper diagnostics report no errors; registration was not run because it requires the user's private `AGENTVERSE_KEY` and `AGENT_SEED_PHRASE`.
- Added the `uagents-core` dependency required by the Agentverse registration helper and installed it in the project virtual environment; registration import diagnostics report no errors.
- Added [python/agent.py](./python/agent.py), a thin Agent Chat Protocol adapter that forwards ASI:One messages to the deployed Go API; installed `uagents` and validated the adapter files with no diagnostics.
- Added [Dockerfile](./Dockerfile) and [render.yaml](./render.yaml) to prepare the Go API for a public Render deployment behind the Vercel frontend.
- Added configurable CORS handling for the separate Vercel frontend and Render API deployment.
- Remaining launch blockers: public deployment, Agentverse/ASI:One bridge, Merry Shipmas telemetry wiring, and a live tester run.

## Feedback notes

Add tester name, prompt, result, and follow-up fix here after the live 45-second test.
