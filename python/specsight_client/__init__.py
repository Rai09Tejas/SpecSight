"""Small Python client for the SpecSight Go research service."""

from .client import (
    ComparisonRow,
    ResearchBrief,
    ResearchRequest,
    Source,
    SpecSightClient,
    SpecSightError,
)

__all__ = [
    "ComparisonRow",
    "ResearchBrief",
    "ResearchRequest",
    "Source",
    "SpecSightClient",
    "SpecSightError",
]
