"""ASI:One Chat Protocol adapter for the canonical SpecSight Go service."""

from __future__ import annotations

import asyncio
import os
from datetime import datetime, timezone
from uuid import uuid4

from specsight_client import ResearchRequest, SpecSightClient
from uagents import Agent, Context, Protocol
from uagents_core.contrib.protocols.chat import (
    ChatAcknowledgement,
    ChatMessage,
    TextContent,
    chat_protocol_spec,
)


agent = Agent(
    name="specsight",
    seed=os.environ["AGENT_SEED_PHRASE"],
    mailbox=True,
    publish_agent_details=True,
)
chat_protocol = Protocol(spec=chat_protocol_spec)
client = SpecSightClient(os.getenv("SPECSIGHT_API_URL", "https://specsight.onrender.com"))


def text_message(text: str) -> ChatMessage:
    return ChatMessage(
        timestamp=datetime.now(timezone.utc),
        msg_id=uuid4(),
        content=[TextContent(type="text", text=text)],
    )


@chat_protocol.on_message(ChatMessage)
async def handle_message(ctx: Context, sender: str, message: ChatMessage) -> None:
    await ctx.send(
        sender,
        ChatAcknowledgement(
            timestamp=datetime.now(timezone.utc),
            acknowledged_msg_id=message.msg_id,
        ),
    )
    question = " ".join(item.text for item in message.content if isinstance(item, TextContent)).strip()
    if not question:
        await ctx.send(sender, text_message("Please send a technical question or comparison."))
        return
    try:
        brief = await asyncio.to_thread(
            client.research,
            ResearchRequest(question, depth="quick"),
        )
        await ctx.send(sender, text_message(brief.markdown))
    except Exception as exc:  # Keep the chat protocol alive on upstream failures.
        ctx.logger.error(f"SpecSight request failed: {exc}")
        await ctx.send(
            sender,
            text_message("I could not complete the research request. Please try again later."),
        )


agent.include(chat_protocol, publish_manifest=True)


if __name__ == "__main__":
    agent.run()
