// Real end-to-end tests that exercise actual agent CLIs (claude, codex, opencode).
// These require the CLIs to be installed, authenticated, and on PATH.
//
// Run with:
//
//	go test ./test/ -tags real -run TestReal -v -timeout 5m
//
// Or run a single agent:
//
//	go test ./test/ -tags real -run TestReal_ClaudeCode -v -timeout 3m

//go:build real

package test

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/j3ssie/go-agent-agnostic"
	"github.com/j3ssie/go-agent-agnostic/sdk/claude"
	"github.com/j3ssie/go-agent-agnostic/sdk/codex"
	"github.com/j3ssie/go-agent-agnostic/sdk/opencode"
)

// Simple, fast prompt that should complete in a few seconds with minimal tokens.
const realTestPrompt = "Reply with exactly: HELLO_AGENTMUX"

func skipIfMissing(t *testing.T, binary string) {
	t.Helper()
	if _, err := exec.LookPath(binary); err != nil {
		t.Skipf("skipping: %q not found in PATH", binary)
	}
}

// ---------------------------------------------------------------------------
// Claude Code
// ---------------------------------------------------------------------------

func TestReal_ClaudeCode_OneShot(t *testing.T) {
	skipIfMissing(t, "claude")

	cwd, _ := os.Getwd()
	agent := claude.New(&agnostic.Options{
		Cwd:   cwd,
		Model: "sonnet",
		ClaudeCode: &agnostic.ClaudeCodeOptions{
			PermissionMode:             "bypassPermissions",
			DangerouslySkipPermissions: true,
			MaxTurns:                   3,
			NoSessionPersistence:       true,
		},
	})
	defer agent.Close()

	if agent.Type() != agnostic.ClaudeCode {
		t.Fatalf("Type() = %q, want %q", agent.Type(), agnostic.ClaudeCode)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	output, err := agent.Run(ctx, realTestPrompt, nil)
	if err != nil {
		t.Fatalf("Run() failed: %v", err)
	}

	if output == "" {
		t.Fatal("Run() returned empty output")
	}
	t.Logf("Claude Code output (%d bytes): %.200s", len(output), output)

	if !strings.Contains(strings.ToUpper(output), "HELLO_AGENTMUX") {
		t.Errorf("output does not contain expected marker HELLO_AGENTMUX")
	}
}

func TestReal_ClaudeCode_Streaming(t *testing.T) {
	skipIfMissing(t, "claude")

	cwd, _ := os.Getwd()
	agent := claude.New(&agnostic.Options{
		Cwd:   cwd,
		Model: "sonnet",
		ClaudeCode: &agnostic.ClaudeCodeOptions{
			PermissionMode:             "bypassPermissions",
			DangerouslySkipPermissions: true,
			MaxTurns:                   3,
			IncludePartialMessages:     true,
			NoSessionPersistence:       true,
		},
	})
	defer agent.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	var buf bytes.Buffer
	output, err := agent.Run(ctx, realTestPrompt, &buf)
	if err != nil {
		t.Fatalf("Run() with streaming failed: %v", err)
	}

	if output == "" {
		t.Fatal("Run() returned empty output")
	}
	t.Logf("Claude Code streamed %d bytes, output %d bytes", buf.Len(), len(output))

	if buf.Len() == 0 {
		t.Log("warning: stream buffer was empty (fallback path used)")
	}
}

// ---------------------------------------------------------------------------
// Codex
// ---------------------------------------------------------------------------

func TestReal_Codex_OneShot(t *testing.T) {
	skipIfMissing(t, "codex")

	cwd, _ := os.Getwd()
	agent := codex.New(&agnostic.Options{
		Cwd: cwd,
		Codex: &agnostic.CodexOptions{
			Sandbox: "read-only",
		},
	})
	defer agent.Close()

	if agent.Type() != agnostic.Codex {
		t.Fatalf("Type() = %q, want %q", agent.Type(), agnostic.Codex)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	output, err := agent.Run(ctx, realTestPrompt, nil)
	if err != nil {
		t.Fatalf("Run() failed: %v", err)
	}

	if output == "" {
		t.Fatal("Run() returned empty output")
	}
	t.Logf("Codex output (%d bytes): %.200s", len(output), output)

	if !strings.Contains(strings.ToUpper(output), "HELLO_AGENTMUX") {
		t.Errorf("output does not contain expected marker HELLO_AGENTMUX")
	}
}

func TestReal_Codex_Streaming(t *testing.T) {
	skipIfMissing(t, "codex")

	cwd, _ := os.Getwd()
	agent := codex.New(&agnostic.Options{
		Cwd: cwd,
		Codex: &agnostic.CodexOptions{
			Sandbox: "read-only",
		},
	})
	defer agent.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	var buf bytes.Buffer
	output, err := agent.Run(ctx, realTestPrompt, &buf)
	if err != nil {
		t.Fatalf("Run() with streaming failed: %v", err)
	}

	if output == "" {
		t.Fatal("Run() returned empty output")
	}
	t.Logf("Codex streamed %d bytes, output %d bytes", buf.Len(), len(output))
}

// ---------------------------------------------------------------------------
// OpenCode
// ---------------------------------------------------------------------------

func TestReal_OpenCode_OneShot(t *testing.T) {
	skipIfMissing(t, "opencode")

	cwd, _ := os.Getwd()
	agent := opencode.New(&agnostic.Options{
		Cwd:   cwd,
		Model: "anthropic/claude-sonnet-4-5",
	})
	defer agent.Close()

	if agent.Type() != agnostic.OpenCode {
		t.Fatalf("Type() = %q, want %q", agent.Type(), agnostic.OpenCode)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	output, err := agent.Run(ctx, realTestPrompt, nil)
	if err != nil {
		t.Fatalf("Run() failed: %v", err)
	}

	if output == "" {
		t.Fatal("Run() returned empty output")
	}
	t.Logf("OpenCode output (%d bytes): %.200s", len(output), output)

	if !strings.Contains(strings.ToUpper(output), "HELLO_AGENTMUX") {
		t.Errorf("output does not contain expected marker HELLO_AGENTMUX")
	}
}

// ---------------------------------------------------------------------------
// Multi-agent with real CLIs
// ---------------------------------------------------------------------------

func TestReal_RunAll(t *testing.T) {
	cwd, _ := os.Getwd()
	var agents []agnostic.Agent

	if _, err := exec.LookPath("claude"); err == nil {
		agents = append(agents, claude.New(&agnostic.Options{
			Cwd:   cwd,
			Model: "sonnet",
			ClaudeCode: &agnostic.ClaudeCodeOptions{
				PermissionMode:             "bypassPermissions",
				DangerouslySkipPermissions: true,
				MaxTurns:                   3,
				NoSessionPersistence:       true,
			},
		}))
	}

	if _, err := exec.LookPath("codex"); err == nil {
		agents = append(agents, codex.New(&agnostic.Options{
			Cwd: cwd,
			Codex: &agnostic.CodexOptions{
				Sandbox: "read-only",
			},
		}))
	}

	if len(agents) < 2 {
		t.Skip("need at least 2 agents (claude, codex) for RunAll test")
	}
	for _, a := range agents {
		defer a.Close()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	results := agnostic.RunAll(ctx, realTestPrompt, agents...)
	if len(results) != len(agents) {
		t.Fatalf("RunAll returned %d results, want %d", len(results), len(agents))
	}

	for _, r := range results {
		t.Logf("Agent %s: duration=%s, output=%d bytes, err=%v",
			r.Agent, r.Duration.Round(time.Millisecond), len(r.Output), r.Err)
		if r.Err != nil {
			t.Errorf("agent %s failed: %v", r.Agent, r.Err)
		}
		if r.Output == "" {
			t.Errorf("agent %s returned empty output", r.Agent)
		}
	}
}

func TestReal_RunFirst(t *testing.T) {
	cwd, _ := os.Getwd()
	var agents []agnostic.Agent

	if _, err := exec.LookPath("claude"); err == nil {
		agents = append(agents, claude.New(&agnostic.Options{
			Cwd:   cwd,
			Model: "sonnet",
			ClaudeCode: &agnostic.ClaudeCodeOptions{
				PermissionMode:             "bypassPermissions",
				DangerouslySkipPermissions: true,
				MaxTurns:                   3,
				NoSessionPersistence:       true,
			},
		}))
	}

	if _, err := exec.LookPath("codex"); err == nil {
		agents = append(agents, codex.New(&agnostic.Options{
			Cwd: cwd,
			Codex: &agnostic.CodexOptions{
				Sandbox: "read-only",
			},
		}))
	}

	if len(agents) < 2 {
		t.Skip("need at least 2 agents for RunFirst test")
	}
	for _, a := range agents {
		defer a.Close()
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	result, err := agnostic.RunFirst(ctx, realTestPrompt, agents...)
	if err != nil {
		t.Fatalf("RunFirst failed: %v", err)
	}

	t.Logf("Winner: %s (took %s, %d bytes)", result.Agent, result.Duration.Round(time.Millisecond), len(result.Output))
	if result.Output == "" {
		t.Error("RunFirst returned empty output")
	}
}
