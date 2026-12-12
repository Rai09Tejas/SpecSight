"""Register SpecSight's deployed chat endpoint with Agentverse.

This script intentionally reads both credentials from environment variables.
Never commit the values of AGENTVERSE_KEY or AGENT_SEED_PHRASE.
"""

from __future__ import annotations

import os

from uagents_core.utils.registration import (
    RegistrationRequestCredentials,
    register_chat_agent,
)


def main() -> None:
    register_chat_agent(
        "specsight",
        os.environ["AGENT_ENDPOINT_URL"],
        active=True,
        credentials=RegistrationRequestCredentials(
            agentverse_api_key=os.environ["AGENTVERSE_KEY"],
            agent_seed_phrase=os.environ["AGENT_SEED_PHRASE"],
        ),
    )


if __name__ == "__main__":
    main()
