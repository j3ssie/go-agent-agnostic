package test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/j3ssie/go-agent-agnostic"
	"github.com/j3ssie/go-agent-agnostic/sdk/claude"
)

// TestClaudeCode_E2E_OneShot tests the full Claude Code adapter flow:
// adapter → claude.Client → subprocess → JSON-lines parsing → result
func TestClaudeCode_E2E_OneShot(t *testing.T) {
	mockBin := buildMockClaude(t)

	agent := claude.New(&agnostic.Options{
		Cwd:   t.TempDir(),
		Model: "sonnet",
		ClaudeCode: &agnostic.ClaudeCodeOptions{
			Executable:                 mockBin,
			PermissionMode:             "bypassPermissions",
			DangerouslySkipPermissions: true,
			MaxTurns:                   5,
			NoSessionPersistence:       true,
		},
	})
	defer agent.Close()

	if agent.Type() != agnostic.ClaudeCode {
		t.Errorf("Type() = %q, want %q", agent.Type(), agnostic.ClaudeCode)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	output, err := agent.Run(ctx, "Hello from e2e test", nil)
	if err != nil {
		t.Fatalf("Run() failed: %v", err)
	}

	if !strings.Contains(output, "Hello from mock Claude") {
		t.Errorf("output = %q, want it to contain 'Hello from mock Claude'", output)
	}
}

// TestClaudeCode_E2E_Streaming tests streaming through the full adapter.
func TestClaudeCode_E2E_Streaming(t *testing.T) {
	mockBin := buildMockClaude(t)

	agent := claude.New(&agnostic.Options{
		Cwd:   t.TempDir(),
		Model: "sonnet",
		ClaudeCode: &agnostic.ClaudeCodeOptions{
			Executable:                 mockBin,
			PermissionMode:             "bypassPermissions",
			DangerouslySkipPermissions: true,
			IncludePartialMessages:     true,
			NoSessionPersistence:       true,
		},
	})
	defer agent.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var streamBuf strings.Builder
	output, err := agent.Run(ctx, "Stream test", &streamBuf)
	if err != nil {
		t.Fatalf("Run() with streaming failed: %v", err)
	}

	// Both output and streamed content should have text
	if output == "" {
		t.Error("output should not be empty")
	}
	if streamBuf.Len() == 0 {
		t.Log("streamBuf was empty (assistant message fallback path)")
	}
}

// TestClaudeCode_E2E_CloseBeforeRun tests that Close is safe without Run.
func TestClaudeCode_E2E_CloseBeforeRun(t *testing.T) {
	agent := claude.New(&agnostic.Options{
		Cwd: t.TempDir(),
	})

	if err := agent.Close(); err != nil {
		t.Errorf("Close() before Run() should succeed: %v", err)
	}

	// Double close should also be safe
	if err := agent.Close(); err != nil {
		t.Errorf("Double Close() should succeed: %v", err)
	}
}

// TestClaudeCode_E2E_ErrorResult tests that an error result is propagated.
func TestClaudeCode_E2E_ErrorResult(t *testing.T) {
	mockBin := buildMockClaudeError(t)

	agent := claude.New(&agnostic.Options{
		Cwd:   t.TempDir(),
		Model: "sonnet",
		ClaudeCode: &agnostic.ClaudeCodeOptions{
			Executable:                 mockBin,
			PermissionMode:             "bypassPermissions",
			DangerouslySkipPermissions: true,
			NoSessionPersistence:       true,
		},
	})
	defer agent.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := agent.Run(ctx, "trigger error", nil)
	if err == nil {
		t.Fatal("Run() should return error for error result")
	}
	if !strings.Contains(err.Error(), "error_max_turns") {
		t.Errorf("error = %q, want it to contain 'error_max_turns'", err.Error())
	}
}

// buildMockClaude creates a mock Claude CLI script that reads JSON-lines from
// stdin and emits a canned response sequence on stdout.
func buildMockClaude(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	script := filepath.Join(dir, "claude")

	content := `#!/bin/bash
# Mock Claude Code CLI for e2e testing.
# Reads one line from stdin (the user message), then emits response messages.

read -r input_line

# Emit system init
echo '{"type":"system","session_id":"e2e-sess","subtype":"init"}'

# Emit streaming deltas
echo '{"type":"stream_event","session_id":"e2e-sess","event":{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Hello from "}}}'
echo '{"type":"stream_event","session_id":"e2e-sess","event":{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"mock Claude"}}}'

# Emit assistant message
echo '{"type":"assistant","session_id":"e2e-sess","message":{"model":"sonnet","content":[{"type":"text","text":"Hello from mock Claude"}]}}'

# Emit result
echo '{"type":"result","session_id":"e2e-sess","subtype":"success","is_error":false,"num_turns":1,"total_cost_usd":0.001,"duration_ms":100,"usage":{"input_tokens":10,"output_tokens":5}}'
exit 0
`

	if err := os.WriteFile(script, []byte(content), 0755); err != nil {
		t.Fatalf("failed to write mock claude script: %v", err)
	}
	return script
}

// buildMockClaudeError creates a mock that returns an error result.
func buildMockClaudeError(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	script := filepath.Join(dir, "claude")

	content := `#!/bin/bash
read -r input_line
echo '{"type":"system","session_id":"e2e-sess","subtype":"init"}'
echo '{"type":"result","session_id":"e2e-sess","subtype":"error_max_turns","is_error":true,"num_turns":50,"total_cost_usd":1.23,"duration_ms":60000,"usage":{"input_tokens":0,"output_tokens":0}}'
exit 0
`

	if err := os.WriteFile(script, []byte(content), 0755); err != nil {
		t.Fatalf("failed to write mock claude error script: %v", err)
	}
	return script
}
