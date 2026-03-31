package codex

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/j3ssie/go-agent-agnostic"
)

// agent wraps a Client behind the agnostic.Agent interface.
type agent struct {
	opts   *agnostic.Options
	client *Client
}

// New creates a new Agent backed by the Codex app-server.
func New(opts *agnostic.Options) agnostic.Agent {
	sdkOpts := &Options{
		Cwd:              opts.Cwd,
		Model:            opts.Model,
		BaseInstructions: opts.SystemPrompt,
		Env:              opts.Env,
	}

	// Default to max autonomy: full access sandbox, no approval prompts.
	sdkOpts.Sandbox = "danger-full-access"
	sdkOpts.ApprovalPolicy = "never"

	if cx := opts.Codex; cx != nil {
		if cx.Executable != "" {
			sdkOpts.Executable = cx.Executable
		}
		if cx.Sandbox != "" {
			sdkOpts.Sandbox = cx.Sandbox
		}
		if cx.ApprovalPolicy != "" {
			sdkOpts.ApprovalPolicy = cx.ApprovalPolicy
		}
		sdkOpts.Personality = cx.Personality
		sdkOpts.DeveloperInstructions = cx.DeveloperInstructions
		sdkOpts.ConfigOverrides = cx.ConfigOverrides
	}

	return &agent{
		opts:   opts,
		client: NewClient(sdkOpts),
	}
}

func (a *agent) Type() agnostic.AgentType { return agnostic.Codex }

func (a *agent) Run(ctx context.Context, prompt string, streamWriter io.Writer) (string, error) {
	// Start subprocess
	if err := a.client.Start(ctx); err != nil {
		return "", fmt.Errorf("codex start failed: %w", err)
	}

	// Initialize handshake
	if _, err := a.client.Initialize(ctx); err != nil {
		return "", fmt.Errorf("codex initialize failed: %w", err)
	}

	// Create thread with max autonomy settings
	threadParams := &ThreadStartParams{}
	if a.opts.Cwd != "" {
		threadParams.Cwd = &a.opts.Cwd
	}
	// Pass sandbox and approval policy via thread params
	sdkOpts := a.client.GetOptions()
	if sdkOpts.Sandbox != "" {
		sandbox := sdkOpts.Sandbox
		threadParams.Sandbox = &sandbox
	}
	if sdkOpts.ApprovalPolicy != "" {
		threadParams.ApprovalPolicy = (*AskForApproval)(ptrJSON(sdkOpts.ApprovalPolicy))
	}
	if sdkOpts.BaseInstructions != "" {
		threadParams.BaseInstructions = &sdkOpts.BaseInstructions
	}
	if sdkOpts.DeveloperInstructions != "" {
		threadParams.DeveloperInstructions = &sdkOpts.DeveloperInstructions
	}
	if sdkOpts.Personality != "" {
		threadParams.Personality = &sdkOpts.Personality
	}
	threadResp, err := a.client.ThreadStart(ctx, threadParams)
	if err != nil {
		return "", fmt.Errorf("codex thread start failed: %w", err)
	}
	threadID := threadResp.Thread.Id

	// Execute turn
	if streamWriter != nil {
		var textBuf strings.Builder
		tee := io.MultiWriter(streamWriter, &textBuf)
		completed, err := a.client.StreamText(ctx, threadID, prompt, tee)
		if err != nil {
			return textBuf.String(), err
		}
		if output := completed.Turn.ExtractText(); output != "" {
			return output, nil
		}
		return textBuf.String(), nil
	}

	output, _, err := a.client.CollectText(ctx, threadID, prompt)
	return output, err
}

func (a *agent) Close() error {
	return a.client.Close()
}

// ptrJSON marshals a string value into a *json.RawMessage.
func ptrJSON(v string) *json.RawMessage {
	b, _ := json.Marshal(v)
	raw := json.RawMessage(b)
	return &raw
}
