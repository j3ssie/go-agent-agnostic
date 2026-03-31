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
	"github.com/j3ssie/go-agent-agnostic/sdk/codex"
)

// TestMulti_RunAll_E2E tests RunAll with real mock subprocesses.
func TestMulti_RunAll_E2E(t *testing.T) {
	claudeBin := buildMockClaude(t)
	codexBin := buildMockCodex(t)
	cwd := t.TempDir()

	c := claude.New(&agnostic.Options{
		Cwd:   cwd,
		Model: "sonnet",
		ClaudeCode: &agnostic.ClaudeCodeOptions{
			Executable:                 claudeBin,
			PermissionMode:             "bypassPermissions",
			DangerouslySkipPermissions: true,
			NoSessionPersistence:       true,
		},
	})
	defer c.Close()

	cx := codex.New(&agnostic.Options{
		Cwd:   cwd,
		Model: "gpt-4.1",
		Codex: &agnostic.CodexOptions{
			Executable: codexBin,
		},
	})
	defer cx.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	results := agnostic.RunAll(ctx, "Hello", c, cx)

	if len(results) != 2 {
		t.Fatalf("RunAll returned %d results, want 2", len(results))
	}

	// Verify both agents ran
	agentsSeen := map[agnostic.AgentType]bool{}
	for _, r := range results {
		agentsSeen[r.Agent] = true

		if r.Err != nil {
			t.Errorf("agent %s failed: %v", r.Agent, r.Err)
			continue
		}

		if r.Output == "" {
			t.Errorf("agent %s returned empty output", r.Agent)
		}

		if r.Duration <= 0 {
			t.Errorf("agent %s has zero/negative duration", r.Agent)
		}
	}

	if !agentsSeen[agnostic.ClaudeCode] {
		t.Error("missing result from ClaudeCode")
	}
	if !agentsSeen[agnostic.Codex] {
		t.Error("missing result from Codex")
	}
}

// TestMulti_RunFirst_E2E tests RunFirst returning the first successful result.
func TestMulti_RunFirst_E2E(t *testing.T) {
	claudeBin := buildMockClaude(t)
	codexBin := buildMockCodex(t)
	cwd := t.TempDir()

	c := claude.New(&agnostic.Options{
		Cwd:   cwd,
		Model: "sonnet",
		ClaudeCode: &agnostic.ClaudeCodeOptions{
			Executable:                 claudeBin,
			PermissionMode:             "bypassPermissions",
			DangerouslySkipPermissions: true,
			NoSessionPersistence:       true,
		},
	})
	defer c.Close()

	cx := codex.New(&agnostic.Options{
		Cwd:   cwd,
		Model: "gpt-4.1",
		Codex: &agnostic.CodexOptions{
			Executable: codexBin,
		},
	})
	defer cx.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	result, err := agnostic.RunFirst(ctx, "Hello", c, cx)
	if err != nil {
		t.Fatalf("RunFirst failed: %v", err)
	}

	if result.Output == "" {
		t.Error("RunFirst returned empty output")
	}

	if result.Agent != agnostic.ClaudeCode && result.Agent != agnostic.Codex {
		t.Errorf("RunFirst returned unknown agent type: %q", result.Agent)
	}

	if result.Duration <= 0 {
		t.Error("RunFirst result has zero/negative duration")
	}
}

// TestMulti_RunFirst_AllFail tests RunFirst when all agents fail.
func TestMulti_RunFirst_AllFail(t *testing.T) {
	claudeErrBin := buildMockClaudeError(t)
	codexErrBin := buildMockCodexError(t)
	cwd := t.TempDir()

	c := claude.New(&agnostic.Options{
		Cwd: cwd,
		ClaudeCode: &agnostic.ClaudeCodeOptions{
			Executable:                 claudeErrBin,
			PermissionMode:             "bypassPermissions",
			DangerouslySkipPermissions: true,
			NoSessionPersistence:       true,
		},
	})
	defer c.Close()

	cx := codex.New(&agnostic.Options{
		Cwd: cwd,
		Codex: &agnostic.CodexOptions{
			Executable: codexErrBin,
		},
	})
	defer cx.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	_, err := agnostic.RunFirst(ctx, "Hello", c, cx)
	if err == nil {
		t.Fatal("RunFirst should fail when all agents fail")
	}

	if !strings.Contains(err.Error(), "all 2 agents failed") {
		t.Errorf("error = %q, want it to contain 'all 2 agents failed'", err.Error())
	}
}

// TestMulti_RunFirst_NoAgents tests RunFirst with empty agent list.
func TestMulti_RunFirst_NoAgents(t *testing.T) {
	ctx := context.Background()
	_, err := agnostic.RunFirst(ctx, "Hello")
	if err == nil {
		t.Fatal("RunFirst with no agents should fail")
	}
	if !strings.Contains(err.Error(), "no agents provided") {
		t.Errorf("error = %q, want 'no agents provided'", err.Error())
	}
}

// TestMulti_RunAll_WithTimeout tests RunAll respects context timeout.
func TestMulti_RunAll_WithTimeout(t *testing.T) {
	mockBin := buildMockClaudeSlow(t)
	cwd := t.TempDir()

	a := claude.New(&agnostic.Options{
		Cwd: cwd,
		ClaudeCode: &agnostic.ClaudeCodeOptions{
			Executable:                 mockBin,
			PermissionMode:             "bypassPermissions",
			DangerouslySkipPermissions: true,
			NoSessionPersistence:       true,
		},
	})
	defer a.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	results := agnostic.RunAll(ctx, "Hello", a)
	if len(results) != 1 {
		t.Fatalf("RunAll returned %d results, want 1", len(results))
	}

	r := results[0]
	if r.Err == nil && r.Output != "" {
		t.Error("expected timeout error or empty output from slow agent")
	}
}

// buildMockClaudeSlow creates a mock that takes a long time to respond.
func buildMockClaudeSlow(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	script := filepath.Join(dir, "claude")

	content := `#!/bin/bash
read -r input_line
echo '{"type":"system","session_id":"e2e-sess","subtype":"init"}'
# Sleep longer than the test timeout
sleep 30
echo '{"type":"result","session_id":"e2e-sess","subtype":"success","is_error":false,"num_turns":1,"total_cost_usd":0.001,"duration_ms":100,"usage":{"input_tokens":10,"output_tokens":5}}'
`

	if err := os.WriteFile(script, []byte(content), 0755); err != nil {
		t.Fatalf("failed to write mock claude slow script: %v", err)
	}
	return script
}
