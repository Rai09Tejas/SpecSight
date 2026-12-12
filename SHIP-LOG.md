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

## Verification

- `gofmt` completed.
- Go unit tests are included in `architect/synthesis_test.go`.
- Local `go test` is currently blocked by the installed Go toolchain missing its `vet` binary; rerun in CI or a standard Go installation.
- Four independent checks completed: two testers, a PRD reviewer, and a technical-lead user simulation.
- Frontend diagnostics report no errors; `npm run build` still needs to be run in a Node-enabled environment.
- Remaining launch blockers: public deployment, Agentverse/ASI:One bridge, Merry Shipmas telemetry wiring, and a live tester run.

## Feedback notes

Add tester name, prompt, result, and follow-up fix here after the live 45-second test.
