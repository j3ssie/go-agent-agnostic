# go-agent-agnostic

An agent-agnostic Go SDK that provides a unified interface for building applications on top of popular coding agents: **Claude Code**, **Codex**, and **OpenCode**.

## Why go-agent-agnostic?

Each coding agent has its own SDK, protocol, and quirks. `go-agent-agnostic` gives you:

- **One interface** — swap agents with a single line of code
- **Full SDK access** — use the unified interface or drop down to each SDK directly
- **Multi-agent orchestration** — run the same prompt on multiple agents concurrently
- **CLI included** — use from the command line with `agnostic -agent claude-code "your prompt"`
- **Zero external dependencies** for the core (only stdlib `log/slog` for logging)

## Installation

```bash
go get github.com/j3ssie/go-agent-agnostic
```

### CLI

```bash
go install github.com/j3ssie/go-agent-agnostic/cmd/agnostic@latest
```

### Prerequisites

You need at least one agent CLI installed:

| Agent | Install | Docs |
|-------|---------|------|
| Claude Code | `npm install -g @anthropic-ai/claude-code` | [Claude Code](https://docs.anthropic.com/en/docs/claude-code) |
| Codex | `npm install -g @openai/codex` | [Codex CLI](https://github.com/openai/codex) |
| OpenCode | `curl -fsSL https://opencode.ai/install \| bash` | [OpenCode](https://opencode.ai) |

## Quick Start

### Simple One-Shot Prompt

```go
package main

import (
    "context"
    "fmt"
    "os"
    "time"

    "github.com/j3ssie/go-agent-agnostic"
    "github.com/j3ssie/go-agent-agnostic/sdk/claude"
)

func main() {
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
    defer cancel()

    agent := claude.New(&agnostic.Options{
        Cwd:   "/path/to/project",
        Model: "sonnet",
        ClaudeCode: &agnostic.ClaudeCodeOptions{
            PermissionMode:             "bypassPermissions",
            DangerouslySkipPermissions: true,
            MaxTurns:                   10,
        },
    })
    defer agent.Close()

    output, err := agent.Run(ctx, "What does this project do?", nil)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error: %v\n", err)
        os.Exit(1)
    }
    fmt.Println(output)
}
```

### Streaming Response

```go
// Pass an io.Writer to stream tokens in real time
output, err := agent.Run(ctx, "Write a hello world in Go", os.Stdout)
```

### Switching Agents at Runtime

```go
import (
    "github.com/j3ssie/go-agent-agnostic"
    "github.com/j3ssie/go-agent-agnostic/sdk/claude"
    "github.com/j3ssie/go-agent-agnostic/sdk/codex"
    "github.com/j3ssie/go-agent-agnostic/sdk/opencode"
)

var agent agnostic.Agent

switch agentType {
case "claude-code":
    agent = claude.New(opts)
case "codex":
    agent = codex.New(opts)
case "opencode":
    agent = opencode.New(opts)
}
defer agent.Close()

output, err := agent.Run(ctx, prompt, nil)
```

### Multi-Agent Orchestration

```go
// Run the same prompt on all agents concurrently
results := agnostic.RunAll(ctx, prompt, claudeAgent, codexAgent, opencodeAgent)
for _, r := range results {
    fmt.Printf("%s: %s (took %s)\n", r.Agent, r.Output[:100], r.Duration)
}

// Or get the fastest successful response
result, err := agnostic.RunFirst(ctx, prompt, claudeAgent, codexAgent)
```

### CLI Usage

```bash
# Use Claude Code (default)
agnostic "What does this project do?"

# Use Codex
agnostic -agent codex -model o3 "Fix the failing test"

# Use OpenCode
agnostic -agent opencode -model anthropic/claude-sonnet-4-5 "Review this code"

# Pipe input
echo "Explain this error" | agnostic -agent claude-code

# Non-streaming mode
agnostic -stream=false "List all TODO comments"
```

## Model Selection Guide

### Claude Code Models

| Model | ID | Best For |
|-------|----|----------|
| Claude Opus 4.6 | `opus` or `claude-opus-4-6` | Complex reasoning, architecture decisions |
| Claude Sonnet 4.6 | `sonnet` or `claude-sonnet-4-6` | General coding, good balance of speed/quality |
| Claude Haiku 4.5 | `haiku` or `claude-haiku-4-5` | Quick tasks, simple questions |

```go
claude.New(&agnostic.Options{Model: "sonnet"})
```

### Codex Models

| Model | ID | Best For |
|-------|----|----------|
| o3-pro | `o3-pro` | Complex multi-step reasoning |
| o4-mini | `o4-mini` | Fast reasoning tasks |
| GPT-5.4 | `gpt-5.4` | Most capable general coding |
| GPT-5.2 | `gpt-5.2` | General coding, good balance |
| GPT-5.2 mini | `gpt-5.2-mini` | Quick tasks |

```go
codex.New(&agnostic.Options{Model: "gpt-5.4"})
```

### OpenCode Models

OpenCode supports models from multiple providers. Use the `provider/model` format:

| Provider | Example Model ID |
|----------|-----------------|
| Anthropic | `anthropic/claude-sonnet-4-5` |
| OpenAI | `openai/gpt-5.2` |
| Google | `google/gemini-2.5-pro` |

```go
opencode.New(&agnostic.Options{Model: "anthropic/claude-sonnet-4-5"})
```

## Agent Comparison

| Feature | Claude Code | Codex | OpenCode |
|---------|------------|-------|----------|
| Protocol | JSON-lines over stdio | JSON-RPC v2 over stdio | REST + SSE |
| Process Model | Single subprocess | Single subprocess | HTTP daemon |
| Streaming | ContentBlockDelta events | AgentMessageDelta notifications | SSE events |
| Permission Handling | `--permission-mode` flag | Approval handler callback | Auto-approve via SDK |
| Multi-turn | Built-in (Query multiple times) | Thread + Turn model | Session + Prompt model |
| Sandbox | N/A (uses permission modes) | `read-only`, `workspace-write`, `danger-full-access` | N/A |

## Configuration Notes

### Claude Code Permissions

For autonomous operation, set both `PermissionMode` and `DangerouslySkipPermissions`:

```go
&agnostic.ClaudeCodeOptions{
    PermissionMode:             "bypassPermissions",
    DangerouslySkipPermissions: true,
}
```

For controlled operation with specific tools:

```go
&agnostic.ClaudeCodeOptions{
    AllowedTools:    []string{"Read", "Grep", "Glob"},
    DisallowedTools: []string{"Bash", "Edit", "Write"},
}
```

### Codex Sandbox

Control what Codex can do on the filesystem:

```go
&agnostic.CodexOptions{
    Sandbox:        "read-only",       // Safe: can only read files
    ApprovalPolicy: "never",           // No interactive approval needed
}
```

### MCP Servers (Claude Code)

Connect MCP servers for additional capabilities:

```go
import "github.com/j3ssie/go-agent-agnostic/sdk/claude"

mcpConfig, _ := claude.BuildMcpConfigJSON(map[string]any{
    "playwright": claude.McpStdioServer{
        Command: "npx",
        Args:    []string{"-y", "@anthropic-ai/mcp-server-playwright"},
    },
})

&agnostic.ClaudeCodeOptions{
    McpConfigJSON: mcpConfig,
}
```

## Project Structure

```
.
├── agnostic.go          # Core Agent interface, types, and Options
├── multi.go             # RunAll / RunFirst multi-agent helpers
├── sdk/
│   ├── claude/          # Claude Code SDK + adapter
│   ├── codex/           # Codex SDK + adapter
│   └── opencode/        # OpenCode SDK + adapter
├── cmd/
│   └── agnostic/        # CLI tool
├── test/                # End-to-end tests (mock + real)
└── examples/            # Runnable examples
```

## Using Individual SDKs Directly

The unified interface is great for simple prompt-response workflows. For advanced use cases (multi-turn conversations, custom notification handling, thread management), use the individual SDK packages directly:

```go
import "github.com/j3ssie/go-agent-agnostic/sdk/claude"
import "github.com/j3ssie/go-agent-agnostic/sdk/codex"
import "github.com/j3ssie/go-agent-agnostic/sdk/opencode"
```

Each SDK package is fully documented and independently usable.

## Examples

See the [examples/](examples/) directory:

- **[oneshot](examples/oneshot/)** — Simple prompt to each agent type
- **[streaming](examples/streaming/)** — Real-time streaming to stdout
- **[switching](examples/switching/)** — Pick agent via environment variable
- **[multiagent](examples/multiagent/)** — Run same prompt on multiple agents
- **[session](examples/session/)** — Resume Claude Code conversations

## Credits

Inspired by and built upon the official agent SDKs:

- [Anthropic Claude Agent SDK (Python)](https://github.com/anthropics/claude-agent-sdk-python)
- [OpenAI Codex SDK (Python)](https://github.com/openai/codex/tree/main/sdk/python)
- [OpenCode SDK (Go)](https://github.com/anomalyco/opencode-sdk-go)

## License

MIT License. See [LICENSE](LICENSE) for details.
