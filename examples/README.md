# Examples

This directory contains runnable examples demonstrating how to use `go-agent-agnostic`.

| Example | Description |
|---------|-------------|
| [oneshot](oneshot/) | Send a single prompt to each agent type (Claude Code, Codex, OpenCode) and print the result. |
| [streaming](streaming/) | Stream a Claude Code response to stdout in real time, token by token. |
| [multiagent](multiagent/) | Run the same prompt on multiple agents concurrently using `RunAll` and `RunFirst`. |
| [switching](switching/) | Pick an agent at runtime via the `AGENT` environment variable. |
| [session](session/) | Reuse a session ID to continue a conversation across separate agent instances (`--resume`). |

## Prerequisites

Each example calls a real agent CLI under the hood. Make sure the CLI you want to use is installed and authenticated:

- **Claude Code** — `claude` CLI
- **Codex** — `codex` CLI
- **OpenCode** — `opencode` CLI

## Running an example

From the repository root:

```bash
# Run the oneshot example
go run ./examples/oneshot/

# Run the streaming example
go run ./examples/streaming/

# Run the multiagent example (uses Claude Code + Codex)
go run ./examples/multiagent/

# Run the switching example (defaults to claude-code)
go run ./examples/switching/

# Switch agent via environment variable
AGENT=codex go run ./examples/switching/
AGENT=opencode go run ./examples/switching/

# Run the session example (resume a Claude Code conversation)
go run ./examples/session/
```

Each example has a comment header explaining what it does — read the source for details.
