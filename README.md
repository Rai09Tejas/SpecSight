# SpecSight

SpecSight is a hireable multi-source technical research agent for Fetch.ai ASI:One, with Nebius Token Factory model routing.

It turns a question such as `Temporal vs Prefect for 10k Python jobs/day` into a citation-verified Architectural Trade-Off Brief. The Go service uses only the standard library, retrieves sources concurrently, and exposes JSON and Markdown entrypoints.

## Quick start

```bash
go run ./cmd/architect
curl -s http://localhost:8080/research \
  -H 'content-type: application/json' \
  -d '{"topic_or_comparison":"Temporal vs Prefect for Python workflows","depth":"quick"}'
```

Run the React frontend in a second terminal:

```bash
cd frontend
npm install
npm run dev
```

Open `http://localhost:5173`. Vite proxies `/research` and `/health` to the Go service on port 8080. For a separately deployed API, set `VITE_API_BASE_URL` before building.

For the complete user testing flow, see [TESTING.md](./TESTING.md).

## Vercel deployment

The root [vercel.json](./vercel.json) configures Vercel to build the React app from `frontend/`. The Go API is a separate service and must be deployed separately. In Vercel, add `VITE_API_BASE_URL` with the public HTTPS URL of that Go API, then redeploy. Without that variable, the deployed UI can load but research requests will target the Vercel site instead of the API.

Endpoints: `GET /health`, `POST /research`, and `GET /?topic=...` for Markdown. Set `NEBIUS_API_KEY`, `NEBIUS_MODEL`, `GITHUB_TOKEN`, and optionally `NEBIUS_BASE_URL` for live integrations. Set `FRONTEND_ORIGIN` to the deployed Vercel URL so browser requests to the separate API pass CORS checks. If credentials or upstreams are unavailable, the service returns an explicit `[UNVERIFIED]` fallback and never invents source URLs.

## Architecture

```text
ASI:One / HTTP -> intake -> query decomposition -> concurrent docs + GitHub retrieval
                                             -> Nebius synthesis -> citation audit -> JSON + Markdown brief
```

The Go core is transport-neutral and exposes `POST /research` for an Agentverse/ASI:One Chat Protocol bridge or hosted wrapper. The adapter should forward the request and stream the progress messages emitted by `Pipeline.Progress`.

## Submission checklist

- [ ] Deploy `/health` and `/research` at a public URL.
- [ ] Connect an ASI:One/Agentverse Chat Protocol adapter and verify a live hire.
- [ ] Add the public GitHub URL to the Nebius submission answer.
- [ ] Configure Merry Shipmas telemetry with `MS_INGEST_KEY` in the adapter.
- [ ] Record a 45-second tester run and update [SHIP-LOG.md](./SHIP-LOG.md).

## Tests

```bash
gofmt -w architect cmd/architect
go test ./...
```


## Demo



[https://github.com/user-attachments/assets/69bb582b-72cc-4700-b85b-3ae9ed0fdd20](https://github.com/user-attachments/assets/69bb582b-72cc-4700-b85b-3ae9ed0fdd20)

