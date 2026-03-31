// Package agnostic provides a unified interface for building applications
// on top of popular coding agents like Claude Code, Codex, and OpenCode.
//
// It wraps each agent's SDK behind a common Agent interface, allowing you to
// swap agents with a single line of code or orchestrate multi-agent workflows.
package agnostic

import (
	"context"
	"io"
	"time"
)

// AgentType identifies which underlying agent implementation is used.
type AgentType string

const (
	// ClaudeCode is the Claude Code CLI agent (Anthropic).
	ClaudeCode AgentType = "claude-code"

	// Codex is the Codex app-server agent (OpenAI).
	Codex AgentType = "codex"

	// OpenCode is the OpenCode daemon agent (SST).
	OpenCode AgentType = "opencode"
)

// Agent is the unified interface for all coding agents.
// It provides a simple prompt-response model over the underlying SDK.
type Agent interface {
	// Run sends a prompt and returns the complete text response.
	// If streamWriter is non-nil, text deltas are written to it in real time.
	Run(ctx context.Context, prompt string, streamWriter io.Writer) (string, error)

	// Type returns which agent backend this is.
	Type() AgentType

	// Close shuts down the agent and releases resources.
	Close() error
}

// SessionProvider is optionally implemented by agents that support session persistence.
// Use a type assertion to access: if sp, ok := agent.(SessionProvider); ok { ... }
type SessionProvider interface {
	// LastSessionID returns the session ID from the most recent Run() call.
	LastSessionID() string
}

// Result holds the output from an agent run, used by multi-agent helpers.
type Result struct {
	Agent    AgentType
	Output   string
	Err      error
	Duration time.Duration
}

// Options configures an Agent. Fields are agent-agnostic where possible;
// agent-specific settings go into the typed sub-structs.
type Options struct {
	// Cwd is the working directory for the agent process.
	Cwd string

	// Model name (agent-specific format, e.g., "sonnet", "o3", "anthropic/claude-sonnet-4-5").
	Model string

	// SystemPrompt is the system prompt / base instructions for the agent.
	SystemPrompt string

	// Env holds extra environment variables passed to the agent subprocess.
	Env map[string]string

	// ClaudeCode holds Claude Code-specific settings. Only used by claude.New().
	ClaudeCode *ClaudeCodeOptions

	// Codex holds Codex-specific settings. Only used by codex.New().
	Codex *CodexOptions

	// OpenCode holds OpenCode-specific settings. Only used by opencode.New().
	OpenCode *OpenCodeOptions
}

// ClaudeCodeOptions holds Claude Code-specific settings.
type ClaudeCodeOptions struct {
	// Executable path. Defaults to "claude".
	Executable string

	// PermissionMode (e.g., "bypassPermissions", "plan", "default").
	PermissionMode string

	// DangerouslySkipPermissions bypasses all permission checks.
	DangerouslySkipPermissions bool

	// MaxTurns limits the number of agentic turns (0 = CLI default).
	MaxTurns int

	// MaxBudgetUSD sets a spending limit in USD (0 = no limit).
	MaxBudgetUSD float64

	// Effort level: "low", "medium", "high".
	Effort string

	// AllowedTools is a list of tools the agent is allowed to use.
	AllowedTools []string

	// DisallowedTools is a list of tools the agent is denied from using.
	DisallowedTools []string

	// AdditionalDirs are extra directories the agent can access.
	AdditionalDirs []string

	// McpConfigJSON is an inline MCP server config JSON string.
	McpConfigJSON string

	// Bare enables minimal mode (skip hooks, LSP, auto-memory, CLAUDE.md).
	Bare bool

	// AppendSystemPrompt appends to the default system prompt (instead of replacing).
	AppendSystemPrompt string

	// IncludePartialMessages enables streaming partial message chunks.
	IncludePartialMessages bool

	// NoSessionPersistence disables saving sessions to disk.
	NoSessionPersistence bool

	// SessionID sets a specific session ID (must be a valid UUID).
	// When set, NoSessionPersistence is ignored (persistence required for resume).
	SessionID string

	// Resume resumes a previous session by session ID.
	Resume string

	// Continue continues the most recent conversation in the working directory.
	Continue bool
}

// CodexOptions holds Codex-specific settings.
type CodexOptions struct {
	// Executable path. Defaults to "codex".
	Executable string

	// Sandbox mode: "read-only", "workspace-write", "danger-full-access".
	Sandbox string

	// ApprovalPolicy: "never", "on-request", etc.
	ApprovalPolicy string

	// Personality: "none", "friendly", "pragmatic".
	Personality string

	// DeveloperInstructions are additional developer instructions.
	DeveloperInstructions string

	// ConfigOverrides are --config key=value flags.
	ConfigOverrides []string
}

// OpenCodeOptions holds OpenCode-specific settings.
type OpenCodeOptions struct {
	// Executable path. Defaults to "opencode".
	Executable string

	// Port for the daemon HTTP server. Default: 54321.
	Port int
}
