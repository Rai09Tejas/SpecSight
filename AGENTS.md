# SpecSight agent instructions

- Read `README.md`, `PLAN.md`, and `SHIP-LOG.md` before changing the project.
- The research service implementation is Go 1.22+; the Python code under `python/` is a thin API client wrapper only, not a second pipeline.
- Never commit API keys, mailbox tokens, Merry Shipmas ingest keys, or raw user PII.
- Preserve the grounded-output rule: source URLs must come from retrieval results, and unsupported claims must be marked `[UNVERIFIED]`.
- Run `gofmt` and `go test ./...` before shipping when the local toolchain supports them.
- Update `SHIP-LOG.md` for live versions, tester feedback, and verification results.
