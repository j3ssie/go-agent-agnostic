package claude

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/j3ssie/go-agent-agnostic"
)

// agent wraps a Client behind the agnostic.Agent interface.
type agent struct {
	opts          *agnostic.Options
	client        *Client
	lastSessionID string
}

// New creates a new Agent backed by the Claude Code CLI.
// The CLI subprocess is started lazily on the first Run() call.
func New(opts *agnostic.Options) agnostic.Agent {
	sdkOpts := &Options{
		Cwd:          opts.Cwd,
		Model:        opts.Model,
		SystemPrompt: opts.SystemPrompt,
		Env:          opts.Env,
	}

	// Default to max autonomy: skip all permission checks.
	sdkOpts.DangerouslySkipPermissions = true

	if cc := opts.ClaudeCode; cc != nil {
		if cc.Executable != "" {
			sdkOpts.Executable = cc.Executable
		}
		// If user explicitly set a PermissionMode, respect it and use their DangerouslySkipPermissions value.
		if cc.PermissionMode != "" {
			sdkOpts.PermissionMode = cc.PermissionMode
			sdkOpts.DangerouslySkipPermissions = cc.DangerouslySkipPermissions
		}
		sdkOpts.MaxTurns = cc.MaxTurns
		sdkOpts.MaxBudgetUSD = cc.MaxBudgetUSD
		sdkOpts.Effort = cc.Effort
		sdkOpts.AllowedTools = cc.AllowedTools
		sdkOpts.DisallowedTools = cc.DisallowedTools
		sdkOpts.AdditionalDirs = cc.AdditionalDirs
		sdkOpts.McpConfigJSON = cc.McpConfigJSON
		sdkOpts.Bare = cc.Bare
		sdkOpts.AppendSystemPrompt = cc.AppendSystemPrompt
		sdkOpts.IncludePartialMessages = cc.IncludePartialMessages
		sdkOpts.NoSessionPersistence = cc.NoSessionPersistence
		sdkOpts.SessionID = cc.SessionID
		sdkOpts.Resume = cc.Resume
		sdkOpts.Continue = cc.Continue
	}

	return &agent{
		opts:   opts,
		client: NewClient(sdkOpts),
	}
}

func (a *agent) Type() agnostic.AgentType { return agnostic.ClaudeCode }

func (a *agent) Run(ctx context.Context, prompt string, streamWriter io.Writer) (string, error) {
	if err := a.client.Query(ctx, prompt); err != nil {
		return "", fmt.Errorf("claude query failed: %w", err)
	}

	if streamWriter != nil {
		return a.collectStreaming(ctx, streamWriter)
	}
	return a.collectOutput(ctx)
}

// trackSession captures the session ID from a message (only the first non-empty one).
func (a *agent) trackSession(msg Message) {
	if a.lastSessionID == "" {
		if sid := msg.GetSessionID(); sid != "" {
			a.lastSessionID = sid
		}
	}
}

// collectOutput reads all messages and accumulates text output (non-streaming).
func (a *agent) collectOutput(ctx context.Context) (string, error) {
	var output strings.Builder

	for msg := range a.client.ReceiveResponse(ctx) {
		a.trackSession(msg)
		switch m := msg.(type) {
		case *AssistantMessage:
			for _, block := range m.Content {
				if block.Type == "text" {
					output.WriteString(block.Text)
				}
			}
		case *ResultMessage:
			if m.IsError {
				return output.String(), fmt.Errorf("claude agent error: %s", m.Subtype)
			}
		}
	}

	return output.String(), nil
}

// collectStreaming handles streaming output with real-time writing.
func (a *agent) collectStreaming(ctx context.Context, streamWriter io.Writer) (string, error) {
	var output strings.Builder
	msgCh, errCh := a.client.ReceiveMessages(ctx)

	for {
		select {
		case msg := <-msgCh:
			if msg == nil {
				return output.String(), nil
			}

			a.trackSession(msg)
			switch m := msg.(type) {
			case *StreamEvent:
				if m.Delta != nil {
					output.WriteString(m.Delta.Text)
					_, _ = io.WriteString(streamWriter, m.Delta.Text)
				}
			case *AssistantMessage:
				if output.Len() == 0 {
					for _, block := range m.Content {
						if block.Type == "text" {
							output.WriteString(block.Text)
							_, _ = io.WriteString(streamWriter, block.Text)
						}
					}
				}
			case *ResultMessage:
				if m.IsError {
					return output.String(), fmt.Errorf("claude agent error: %s", m.Subtype)
				}
				return output.String(), nil
			}

		case err := <-errCh:
			if err != nil {
				return output.String(), fmt.Errorf("claude stream error: %w", err)
			}
			return output.String(), nil

		case <-ctx.Done():
			return output.String(), ctx.Err()
		}
	}
}

// LastSessionID returns the session ID from the most recent Run() call.
func (a *agent) LastSessionID() string {
	return a.lastSessionID
}

func (a *agent) Close() error {
	return a.client.Close()
}
