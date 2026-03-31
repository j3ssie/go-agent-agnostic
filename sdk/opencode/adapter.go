package opencode

import (
	"context"
	"fmt"
	"io"

	"github.com/j3ssie/go-agent-agnostic"
)

// agent wraps a Client behind the agnostic.Agent interface.
type agent struct {
	opts   *agnostic.Options
	client *Client
}

// New creates a new Agent backed by the OpenCode daemon.
func New(opts *agnostic.Options) agnostic.Agent {
	sdkOpts := &Options{
		Cwd:          opts.Cwd,
		Model:        opts.Model,
		SystemPrompt: opts.SystemPrompt,
		Env:          opts.Env,
	}

	if oc := opts.OpenCode; oc != nil {
		if oc.Executable != "" {
			sdkOpts.Executable = oc.Executable
		}
		sdkOpts.Port = oc.Port
	}

	return &agent{
		opts:   opts,
		client: NewClient(sdkOpts),
	}
}

func (a *agent) Type() agnostic.AgentType { return agnostic.OpenCode }

func (a *agent) Run(ctx context.Context, prompt string, streamWriter io.Writer) (string, error) {
	// Start daemon
	if err := a.client.Start(ctx); err != nil {
		return "", fmt.Errorf("opencode start failed: %w", err)
	}

	// Create session
	sessionID, err := a.client.CreateSession(ctx)
	if err != nil {
		return "", fmt.Errorf("opencode session create failed: %w", err)
	}

	// Send prompt (streaming is handled inside Prompt)
	output, err := a.client.Prompt(ctx, sessionID, prompt, streamWriter)
	if err != nil {
		return output, fmt.Errorf("opencode prompt failed: %w", err)
	}

	return output, nil
}

func (a *agent) Close() error {
	return a.client.Close()
}
