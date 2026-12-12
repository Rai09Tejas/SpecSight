"""Typed, dependency-free client for the SpecSight HTTP API."""

from __future__ import annotations

import asyncio
import json
import os
from dataclasses import dataclass, field
from datetime import datetime
from typing import Any, Mapping
from urllib.error import HTTPError, URLError
from urllib.request import Request, urlopen


class SpecSightError(RuntimeError):
    """Raised when the SpecSight API cannot return a valid research brief."""


@dataclass(frozen=True)
class ResearchRequest:
    topic_or_comparison: str
    constraints: str | None = None
    depth: str = "standard"

    def __post_init__(self) -> None:
        if len(self.topic_or_comparison.strip()) < 3:
            raise ValueError("topic_or_comparison must be at least 3 characters")
        if self.depth not in {"quick", "standard", "deep"}:
            raise ValueError("depth must be quick, standard, or deep")

    def to_payload(self) -> dict[str, Any]:
        return {
            "topic_or_comparison": self.topic_or_comparison,
            "constraints": self.constraints or "",
            "depth": self.depth,
        }


@dataclass(frozen=True)
class Source:
    title: str
    url: str
    source_type: str
    snippet: str = ""
    retrieved_at: datetime | None = None
    metadata: Mapping[str, Any] = field(default_factory=dict)

    @classmethod
    def from_payload(cls, payload: Mapping[str, Any]) -> Source:
        timestamp = payload.get("retrieved_at")
        return cls(
            title=str(payload.get("title", "")),
            url=str(payload.get("url", "")),
            source_type=str(payload.get("source_type", "")),
            snippet=str(payload.get("snippet", "")),
            retrieved_at=datetime.fromisoformat(timestamp.replace("Z", "+00:00")) if timestamp else None,
            metadata=payload.get("metadata") or {},
        )


@dataclass(frozen=True)
class ComparisonRow:
    dimension: str
    option_a: str
    option_b: str

    @classmethod
    def from_payload(cls, payload: Mapping[str, Any]) -> ComparisonRow:
        return cls(str(payload.get("dimension", "")), str(payload.get("option_a", "")), str(payload.get("option_b", "")))


@dataclass(frozen=True)
class ResearchBrief:
    request: ResearchRequest
    executive_verdict: str
    comparison_matrix: tuple[ComparisonRow, ...]
    key_tradeoffs: tuple[str, ...]
    decision_rules: tuple[str, ...]
    verified_sources: tuple[Source, ...]
    markdown: str
    used_live_model: bool

    @classmethod
    def from_payload(cls, payload: Mapping[str, Any]) -> ResearchBrief:
        request_payload = payload.get("request") or {}
        return cls(
            request=ResearchRequest(
                topic_or_comparison=str(request_payload.get("topic_or_comparison", "")),
                constraints=request_payload.get("constraints"),
                depth=str(request_payload.get("depth", "standard")),
            ),
            executive_verdict=str(payload.get("executive_verdict", "")),
            comparison_matrix=tuple(ComparisonRow.from_payload(row) for row in payload.get("comparison_matrix") or []),
            key_tradeoffs=tuple(str(item) for item in payload.get("key_tradeoffs") or []),
            decision_rules=tuple(str(item) for item in payload.get("decision_rules") or []),
            verified_sources=tuple(Source.from_payload(source) for source in payload.get("verified_sources") or []),
            markdown=str(payload.get("markdown", "")),
            used_live_model=bool(payload.get("used_live_model", False)),
        )


class SpecSightClient:
    """Call a running SpecSight Go service.

    The wrapper uses the standard library so it can be embedded in an agent,
    notebook, or CLI without recreating retrieval or synthesis logic.
    """

    def __init__(self, base_url: str | None = None, timeout: float = 45.0) -> None:
        self.base_url = (base_url or os.getenv("SPECSIGHT_API_URL", "http://localhost:8080")).rstrip("/")
        self.timeout = timeout

    def health(self) -> bool:
        try:
            payload = self._request("/health", method="GET")
        except SpecSightError:
            return False
        return payload.get("status") == "ok"

    def research(self, request: ResearchRequest) -> ResearchBrief:
        payload = self._request("/research", method="POST", body=request.to_payload())
        try:
            return ResearchBrief.from_payload(payload)
        except (TypeError, ValueError, KeyError) as exc:
            raise SpecSightError("SpecSight returned an invalid research brief") from exc

    async def research_async(self, request: ResearchRequest) -> ResearchBrief:
        """Run the blocking standard-library request without blocking an async caller."""

        return await asyncio.to_thread(self.research, request)

    def _request(self, path: str, *, method: str, body: Mapping[str, Any] | None = None) -> dict[str, Any]:
        encoded = json.dumps(body).encode("utf-8") if body is not None else None
        request = Request(
            f"{self.base_url}{path}",
            data=encoded,
            headers={"Accept": "application/json", "Content-Type": "application/json"},
            method=method,
        )
        try:
            with urlopen(request, timeout=self.timeout) as response:
                raw = response.read().decode("utf-8")
        except HTTPError as exc:
            detail = exc.read().decode("utf-8", errors="replace")[:500]
            raise SpecSightError(f"SpecSight API returned HTTP {exc.code}: {detail}") from exc
        except (URLError, TimeoutError, OSError) as exc:
            raise SpecSightError(f"Could not reach SpecSight at {self.base_url}: {exc}") from exc
        try:
            decoded = json.loads(raw)
        except json.JSONDecodeError as exc:
            raise SpecSightError("SpecSight API returned invalid JSON") from exc
        if not isinstance(decoded, dict):
            raise SpecSightError("SpecSight API returned a non-object JSON response")
        return decoded
