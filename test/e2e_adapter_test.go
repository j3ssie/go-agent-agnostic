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
	"github.com/j3ssie/go-agent-agnostic/sdk/opencode"
)

// TestAdapter_Interface_Compliance verifies all constructors return the Agent interface.
func TestAdapter_Interface_Compliance(t *testing.T) {
	opts := &agnostic.Options{Cwd: t.TempDir()}

	var _ agnostic.Agent = claude.New(opts)
	var _ agnostic.Agent = codex.New(opts)
	var _ agnostic.Agent = opencode.New(opts)
}

// TestAdapter_Types tests that each constructor returns the correct AgentType.
func TestAdapter_Types(t *testing.T) {
	opts := &agnostic.Options{Cwd: t.TempDir()}

	tests := []struct {
		name     string
		agent    agnostic.Agent
		wantType agnostic.AgentType
	}{
		{"ClaudeCode", claude.New(opts), agnostic.ClaudeCode},
		{"Codex", codex.New(opts), agnostic.Codex},
		{"OpenCode", opencode.New(opts), agnostic.OpenCode},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer tt.agent.Close()
			if tt.agent.Type() != tt.wantType {
				t.Errorf("Type() = %q, want %q", tt.agent.Type(), tt.wantType)
			}
		})
	}
}

// TestAdapter_ClaudeCode_OptionsMapping verifies that agnostic options are
// correctly mapped through to the underlying SDK by checking the subprocess
// receives expected CLI flags.
func TestAdapter_ClaudeCode_OptionsMapping(t *testing.T) {
	// Create a mock that captures and echoes back its arguments
	dir := t.TempDir()
	script := filepath.Join(dir, "claude")
	content := `#!/bin/bash
# Write args to a file for inspection, then emit a minimal valid response
echo "$@" > "` + filepath.Join(dir, "args.txt") + `"

read -r input_line
echo '{"type":"assistant","session_id":"s","message":{"model":"test","content":[{"type":"text","text":"ok"}]}}'
echo '{"type":"result","session_id":"s","subtype":"success","is_error":false,"num_turns":1,"total_cost_usd":0,"duration_ms":1,"usage":{"input_tokens":1,"output_tokens":1}}'
exit 0
`
	if err := os.WriteFile(script, []byte(content), 0755); err != nil {
		t.Fatal(err)
	}

	agent := claude.New(&agnostic.Options{
		Cwd:          t.TempDir(),
		Model:        "opus",
		SystemPrompt: "You are a test helper",
		ClaudeCode: &agnostic.ClaudeCodeOptions{
			Executable:                 script,
			PermissionMode:             "bypassPermissions",
			DangerouslySkipPermissions: true,
			MaxTurns:                   42,
			Effort:                     "high",
			AllowedTools:               []string{"Read", "Grep"},
			DisallowedTools:            []string{"Bash"},
			Bare:                       true,
			NoSessionPersistence:       true,
		},
	})
	defer agent.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := agent.Run(ctx, "test", nil)
	if err != nil {
		t.Fatalf("Run() failed: %v", err)
	}

	argsFile := filepath.Join(dir, "args.txt")
	argsBytes, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatalf("failed to read captured args: %v", err)
	}
	args := string(argsBytes)

	// Verify key flags are passed through
	checks := []string{
		"--model opus",
		"--permission-mode bypassPermissions",
		"--dangerously-skip-permissions",
		"--max-turns 42",
		"--effort high",
		"--allowed-tools Read",
		"--allowed-tools Grep",
		"--disallowed-tools Bash",
		"--bare",
		"--no-session-persistence",
		"--system-prompt",
	}
	for _, check := range checks {
		if !strings.Contains(args, check) {
			t.Errorf("args missing %q\nfull args: %s", check, args)
		}
	}
}

// TestAdapter_Codex_OptionsMapping verifies Codex options are passed through.
func TestAdapter_Codex_OptionsMapping(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "codex")
	content := `#!/bin/bash
# Write args to a file for inspection
echo "$@" > "` + filepath.Join(dir, "args.txt") + `"

# Handle JSON-RPC: respond to initialize then exit
while IFS= read -r line; do
    id=$(echo "$line" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)
    method=$(echo "$line" | grep -o '"method":"[^"]*"' | head -1 | cut -d'"' -f4)
    if [ -z "$id" ]; then continue; fi

    case "$method" in
        "initialize")
            echo "{\"id\":\"$id\",\"result\":{\"serverInfo\":{\"name\":\"mock\"}}}"
            ;;
        "thread/start")
            echo "{\"id\":\"$id\",\"result\":{\"thread\":{\"id\":\"t1\",\"cliVersion\":\"0.1\",\"createdAt\":0,\"cwd\":\"/tmp\",\"ephemeral\":false,\"modelProvider\":\"openai\",\"preview\":\"\",\"source\":{},\"status\":{\"type\":\"active\"},\"turns\":[],\"updatedAt\":0},\"model\":\"gpt-4.1\",\"modelProvider\":\"openai\",\"cwd\":\"/tmp\",\"approvalPolicy\":{},\"approvalsReviewer\":\"user\",\"sandbox\":{\"type\":\"read-only\"}}}"
            ;;
        "turn/start")
            echo "{\"id\":\"$id\",\"result\":{\"turn\":{\"id\":\"turn1\",\"status\":\"inProgress\",\"items\":[]}}}"
            echo '{"method":"turn/completed","params":{"threadId":"t1","turn":{"id":"turn1","status":"completed","items":[{"id":"i1","type":"message","text":"ok"}]}}}'
            ;;
        *)
            echo "{\"id\":\"$id\",\"result\":{}}"
            ;;
    esac
done
`
	if err := os.WriteFile(script, []byte(content), 0755); err != nil {
		t.Fatal(err)
	}

	agent := codex.New(&agnostic.Options{
		Cwd:   t.TempDir(),
		Model: "o3",
		Codex: &agnostic.CodexOptions{
			Executable:      script,
			ConfigOverrides: []string{"sandbox=danger-full-access"},
		},
	})
	defer agent.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := agent.Run(ctx, "test", nil)
	if err != nil {
		t.Fatalf("Run() failed: %v", err)
	}

	argsBytes, err := os.ReadFile(filepath.Join(dir, "args.txt"))
	if err != nil {
		t.Fatalf("failed to read captured args: %v", err)
	}
	args := string(argsBytes)

	// Verify config overrides and model are passed
	if !strings.Contains(args, "--config sandbox=danger-full-access") {
		t.Errorf("args missing config override\nfull args: %s", args)
	}
	if !strings.Contains(args, "--config model=o3") {
		t.Errorf("args missing model config\nfull args: %s", args)
	}
	if !strings.Contains(args, "app-server") {
		t.Errorf("args missing app-server subcommand\nfull args: %s", args)
	}
}

// TestAdapter_MixedWorkflow tests using Claude Code for one prompt then Codex for another.
func TestAdapter_MixedWorkflow(t *testing.T) {
	claudeBin := buildMockClaude(t)
	codexBin := buildMockCodex(t)
	cwd := t.TempDir()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// First: use Claude Code
	c := claude.New(&agnostic.Options{
		Cwd: cwd,
		ClaudeCode: &agnostic.ClaudeCodeOptions{
			Executable:                 claudeBin,
			PermissionMode:             "bypassPermissions",
			DangerouslySkipPermissions: true,
			NoSessionPersistence:       true,
		},
	})

	output1, err := c.Run(ctx, "Step 1", nil)
	if err != nil {
		t.Fatalf("Claude Run() failed: %v", err)
	}
	c.Close()

	// Second: use Codex
	cx := codex.New(&agnostic.Options{
		Cwd: cwd,
		Codex: &agnostic.CodexOptions{
			Executable: codexBin,
		},
	})

	output2, err := cx.Run(ctx, "Step 2", nil)
	if err != nil {
		t.Fatalf("Codex Run() failed: %v", err)
	}
	cx.Close()

	if !strings.Contains(output1, "mock Claude") {
		t.Errorf("output1 = %q, want 'mock Claude'", output1)
	}
	if !strings.Contains(output2, "mock Codex") {
		t.Errorf("output2 = %q, want 'mock Codex'", output2)
	}
}
