# SpecSight Python wrapper

This package is a thin, dependency-free client for the canonical Go service. It does not duplicate retrieval or synthesis logic.

## Install locally

```bash
cd python
python -m pip install -e .
```

## CLI

```bash
specsight "Temporal vs Prefect for 10k Python jobs/day" \
  --constraints "Python stack, stateful workflows" \
  --depth quick
```

The API defaults to `http://localhost:8080`; override it with `SPECSIGHT_API_URL` or `--api-url`.

## Python API

```python
from specsight_client import ResearchRequest, SpecSightClient

client = SpecSightClient()
brief = client.research(ResearchRequest(
    "Temporal vs Prefect for 10k Python jobs/day",
    constraints="Python stack, stateful workflows",
    depth="quick",
))
print(brief.executive_verdict)
print(brief.markdown)
```

The async method `await client.research_async(request)` is available for async agents. API errors are raised as `SpecSightError`; unsupported evidence remains visible in the returned brief as `[UNVERIFIED]`.

## Register the deployed Agentverse endpoint

The Agentverse launch flow provides an `AGENTVERSE_KEY`. Set it and the seed
phrase used by the agent locally, then run the registration helper:

```bash
export AGENTVERSE_KEY="paste-the-key-from-Agentverse"
export AGENT_SEED_PHRASE="your-private-agent-seed-phrase"
python register_agent.py
```

The helper registers the URL in `AGENT_ENDPOINT_URL` and never stores either
secret in the repository.

## Run the ASI:One adapter

The registration helper only registers metadata. The actual chat endpoint is
`agent.py`; it forwards each Chat Protocol message to the Go API.

```bash
export AGENT_SEED_PHRASE="your-private-agent-seed-phrase"
export SPECSIGHT_API_URL="https://specsight.onrender.com"
./.venv/bin/python agent.py
```

Keep `agent.py` running and use its public mailbox/endpoint URL when registering
the agent with Agentverse. Set `AGENT_ENDPOINT_URL` to that adapter URL before
running `register_agent.py`.
