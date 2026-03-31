# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

go-agent-agnostic is an agent-agnostic Go SDK providing a unified `Agent` interface over three coding agent backends: Claude Code, Codex (OpenAI), and OpenCode (SST). It enables swapping agents with one line of code or running the same prompt across multiple agents concurrently. It also includes a CLI tool (`cmd/agnostic`) for running prompts from the command line.

## Build & Test Commands

```bash
# Run all unit tests (fast, no agent CLIs required — uses mock scripts)
go test ./...

# Run tests in a specific package
go test ./sdk/claude/...
go test ./sdk/codex/...

# Run a single test by name
go test ./test/ -run TestAdapter_ClaudeCode_OptionsMapping

# Run e2e tests (in the test/ package, use mock binaries — no real CLIs needed)
go test ./test/ -v -timeout 30s

# Run real e2e tests (requires actual agent CLIs installed and authenticated)
go test ./test/ -tags real -run TestReal -v -timeout 5m

# Run real e2e for a specific agent
go test ./test/ -tags real -run TestReal_ClaudeCode -v -timeout 3m

# Build the CLI
go build ./cmd/agnostic/

# Vet / lint
go vet ./...
```

## Architecture

### Unified Interface Layer (root package `agnostic`)

- `agnostic.go` — Defines the core `Agent` interface: `Run(ctx, prompt, streamWriter) (string, error)`, `Type()`, `Close()`. Also defines `AgentType` constants, the `Result` struct, `Options`, and agent-specific option sub-structs (`ClaudeCodeOptions`, `CodexOptions`, `OpenCodeOptions`).
- `multi.go` — `RunAll()` (concurrent fan-out, collect all results) and `RunFirst()` (race, return first success, cancel rest).

### SDK Layer (`sdk/`)

Each SDK sub-package contains both the low-level SDK client and the adapter that implements `Agent`:

| Package | Protocol | Process Model |
|---------|----------|---------------|
| `sdk/claude/` | JSON-lines over stdio | Single subprocess (lazy start on first Query) |
| `sdk/codex/` | JSON-RPC v2 over stdio | Single subprocess (`app-server` subcommand) |
| `sdk/opencode/` | REST + SSE over HTTP | HTTP daemon subprocess (`serve` subcommand) |

Key files per SDK:
- `adapter.go` — `New(opts)` constructs the adapter and returns `agnostic.Agent`
- `client.go` — Public API, process lifecycle, message routing
- `transport.go` — Subprocess management (`startProcess`/`startDaemon`), line-based I/O
- `messages.go` — Message type definitions and parsing
- `options.go` — SDK-specific options and CLI flag building

### CLI (`cmd/agnostic/`)

- `main.go` — Simple CLI: `agnostic -agent claude-code -model sonnet "your prompt"`. Supports `-agent`, `-model`, `-cwd`, `-stream`, `-timeout` flags.

### Tests

- `sdk/claude/*_test.go`, `sdk/codex/*_test.go` — Unit tests for SDK options and message parsing.
- `test/e2e_*.go` — Integration tests using bash mock scripts that simulate agent CLI behavior (no real CLIs needed). Mock builders (`buildMockClaude`, `buildMockCodex`) are in these files.
- `test/real_e2e_test.go` — Real e2e tests that call actual agent CLIs. Gated behind `//go:build real` tag. Run with: `go test ./test/ -tags real -run TestReal -v -timeout 5m`.

## Key Design Patterns

- **Lazy initialization**: Claude Code subprocess starts on first `Query()` call, not at construction time. Codex and OpenCode require explicit `Start()`.
- **Streaming duality**: Each adapter supports both one-shot (`streamWriter == nil`) and streaming (`streamWriter != nil`) paths through the same `Run()` method.
- **Auto-approval**: Codex uses a configurable `ApprovalHandler` (defaults to auto-accept). OpenCode auto-approves permissions via the SSE event loop with "always" response.
- **Zero external deps for core**: The root `agnostic` package uses only stdlib. External dependencies (`google/uuid`, `sst/opencode-sdk-go`) are confined to SDK sub-packages.
