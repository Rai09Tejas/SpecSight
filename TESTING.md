# SpecSight user testing path

This is the shortest path for a tester to evaluate SpecSight as a technical research agent.

## 1. Start the services

Use two terminals from the repository root.

### Terminal A — Go research API

```bash
go run ./cmd/architect
```

Confirm the backend is alive:

```bash
curl http://localhost:8080/health
```

Expected:

```json
{"status":"ok"}
```

### Terminal B — React frontend

```bash
cd frontend
npm install
npm run dev
```

Open [http://localhost:5173](http://localhost:5173). The frontend proxies `/research` and `/health` to the Go API.

## 2. Run the first test

Use the pre-filled prompt:

> Temporal vs Prefect for 10k Python jobs/day

Keep the constraints as:

> Python stack, 10k jobs/day, stateful workflows

Click **Start research**. You should see four progress stages, followed by:

- Executive verdict
- Comparison matrix
- Key trade-offs
- Decision rules
- Source index with clickable URLs

## 3. Test a custom question

Try one of these:

```text
Postgres vs DynamoDB for a multi-tenant SaaS
Kafka vs NATS for event-driven microservices
REST vs GraphQL for a public developer platform
```

Change between **Quick** and **Deep** mode and confirm the request completes in both modes.

## 4. Understand `[UNVERIFIED]`

`[UNVERIFIED]` is an intentional trust signal, not a frontend error. It means SpecSight does not have enough retrieved evidence or a live Nebius synthesis to support a claim. The system marks uncertainty instead of presenting an unsupported claim as fact.

For live synthesis, configure the backend before starting it:

```bash
export NEBIUS_API_KEY="your-nebius-key"
export GITHUB_TOKEN="your-github-token" # optional; improves GitHub API limits
go run ./cmd/architect
```

Never put these values in the React frontend or commit them.

## 5. Failure-path checks

1. Stop the Go server and reload the frontend. Submitting should show a visible request error.
2. Submit a one-character prompt through the API; it should return HTTP 400.
3. Run without `NEBIUS_API_KEY`; the UI should label the result **GROUNDED FALLBACK**.
4. Click at least two source links and verify they open the URLs listed in the source index.
5. Test the mobile layout with a viewport narrower than 760px.

## 6. Record the result

Add the tester name, prompt, mode, approximate duration, source count, result, and any issue to [SHIP-LOG.md](./SHIP-LOG.md).

## Current environment note

Run `gofmt` and `go test ./...` for backend verification. The current development environment has previously blocked Go tests because its Go installation is missing `vet`; run tests in CI or a standard Go installation if that persists.
