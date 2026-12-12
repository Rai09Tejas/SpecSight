"""Command-line entry point for the SpecSight Python wrapper."""

from __future__ import annotations

import argparse
import sys

from .client import ResearchRequest, SpecSightClient, SpecSightError


def main() -> int:
    parser = argparse.ArgumentParser(description="Ask SpecSight for a grounded technical research brief")
    parser.add_argument("topic", help="Technical question or comparison")
    parser.add_argument("--constraints", default=None)
    parser.add_argument("--depth", choices=("quick", "standard", "deep"), default="standard")
    parser.add_argument("--api-url", default=None, help="SpecSight API URL; defaults to SPECSIGHT_API_URL or localhost")
    parser.add_argument("--timeout", type=float, default=45.0)
    args = parser.parse_args()
    try:
        brief = SpecSightClient(args.api_url, timeout=args.timeout).research(
            ResearchRequest(args.topic, constraints=args.constraints, depth=args.depth)
        )
    except (SpecSightError, ValueError) as exc:
        print(f"specsight: {exc}", file=sys.stderr)
        return 1
    print(brief.markdown)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
