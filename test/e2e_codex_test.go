package test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/j3ssie/go-agent-agnostic"
	"github.com/j3ssie/go-agent-agnostic/sdk/codex"
)

// TestCodex_E2E_OneShot tests the full Codex adapter flow:
// adapter → codex.Client → subprocess → JSON-RPC parsing → result
func TestCodex_E2E_OneShot(t *testing.T) {
	mockBin := buildMockCodex(t)

	agent := codex.New(&agnostic.Options{
		Cwd:   t.TempDir(),
		Model: "gpt-5.2",
		Codex: &agnostic.CodexOptions{
			Executable: mockBin,
			Sandbox:    "read-only",
		},
	})
	defer agent.Close()

	if agent.Type() != agnostic.Codex {
		t.Errorf("Type() = %q, want %q", agent.Type(), agnostic.Codex)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	output, err := agent.Run(ctx, "Hello from e2e test", nil)
	if err != nil {
		t.Fatalf("Run() failed: %v", err)
	}

	if !strings.Contains(output, "Hello from mock Codex") {
		t.Errorf("output = %q, want it to contain 'Hello from mock Codex'", output)
	}
}

// TestCodex_E2E_Streaming tests streaming through the full Codex adapter.
func TestCodex_E2E_Streaming(t *testing.T) {
	mockBin := buildMockCodex(t)

	agent := codex.New(&agnostic.Options{
		Cwd:   t.TempDir(),
		Model: "gpt-4.1",
		Codex: &agnostic.CodexOptions{
			Executable: mockBin,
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

	// StreamText should have written deltas to the writer
	streamed := streamBuf.String()
	if streamed != "Hello from mock Codex" {
		t.Errorf("streamed = %q, want 'Hello from mock Codex'", streamed)
	}

	// Output comes from extractTurnText on the completed notification
	if !strings.Contains(output, "Hello from mock Codex") {
		t.Errorf("output = %q, want it to contain 'Hello from mock Codex'", output)
	}
}

// TestCodex_E2E_CloseBeforeRun tests that Close is safe without Run.
func TestCodex_E2E_CloseBeforeRun(t *testing.T) {
	agent := codex.New(&agnostic.Options{
		Cwd: t.TempDir(),
	})

	if err := agent.Close(); err != nil {
		t.Errorf("Close() before Run() should succeed: %v", err)
	}
}

// TestCodex_E2E_RPCError tests that JSON-RPC errors are propagated.
func TestCodex_E2E_RPCError(t *testing.T) {
	mockBin := buildMockCodexError(t)

	agent := codex.New(&agnostic.Options{
		Cwd:   t.TempDir(),
		Model: "gpt-4.1",
		Codex: &agnostic.CodexOptions{
			Executable: mockBin,
		},
	})
	defer agent.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := agent.Run(ctx, "trigger error", nil)
	if err == nil {
		t.Fatal("Run() should return error for RPC failure")
	}
	if !strings.Contains(err.Error(), "initialize failed") {
		t.Errorf("error = %q, want it to contain 'initialize failed'", err.Error())
	}
}

// buildMockCodex creates a mock Codex app-server script that speaks JSON-RPC v2.
func buildMockCodex(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	script := filepath.Join(dir, "codex")

	content := `#!/bin/bash
# Mock Codex app-server for e2e testing.

while IFS= read -r line; do
    method=$(echo "$line" | grep -o '"method":"[^"]*"' | head -1 | cut -d'"' -f4)
    id=$(echo "$line" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)

    if [ -z "$id" ]; then
        continue
    fi

    case "$method" in
        "initialize")
            echo "{\"id\":\"$id\",\"result\":{\"serverInfo\":{\"name\":\"mock-codex\",\"version\":\"0.1.0\"},\"userAgent\":\"mock-codex/0.1.0\"}}"
            ;;
        "thread/start")
            echo "{\"id\":\"$id\",\"result\":{\"thread\":{\"id\":\"thr_e2e\",\"cliVersion\":\"0.1.0\",\"createdAt\":1700000000,\"cwd\":\"/tmp\",\"ephemeral\":false,\"modelProvider\":\"openai\",\"preview\":\"\",\"source\":{\"custom\":\"test\"},\"status\":{\"type\":\"active\"},\"turns\":[],\"updatedAt\":1700000000},\"model\":\"gpt-4.1\",\"modelProvider\":\"openai\",\"cwd\":\"/tmp\",\"approvalPolicy\":{},\"approvalsReviewer\":\"user\",\"sandbox\":{\"type\":\"read-only\"}}}"
            ;;
        "turn/start")
            echo "{\"id\":\"$id\",\"result\":{\"turn\":{\"id\":\"turn_e2e\",\"status\":\"inProgress\",\"items\":[]}}}"
            echo '{"method":"item/agentMessage/delta","params":{"threadId":"thr_e2e","turnId":"turn_e2e","itemId":"i1","delta":"Hello from "}}'
            echo '{"method":"item/agentMessage/delta","params":{"threadId":"thr_e2e","turnId":"turn_e2e","itemId":"i1","delta":"mock Codex"}}'
            echo '{"method":"turn/completed","params":{"threadId":"thr_e2e","turn":{"id":"turn_e2e","status":"completed","items":[{"id":"i1","type":"message","text":"Hello from mock Codex"}]}}}'
            ;;
        *)
            echo "{\"id\":\"$id\",\"result\":{}}"
            ;;
    esac
done
`

	if err := os.WriteFile(script, []byte(content), 0755); err != nil {
		t.Fatalf("failed to write mock codex script: %v", err)
	}
	return script
}

// buildMockCodexError creates a mock that returns an RPC error on initialize.
func buildMockCodexError(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	script := filepath.Join(dir, "codex")

	content := `#!/bin/bash
while IFS= read -r line; do
    id=$(echo "$line" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)
    if [ -z "$id" ]; then continue; fi
    echo "{\"id\":\"$id\",\"error\":{\"code\":-32603,\"message\":\"Internal error: mock failure\"}}"
done
`

	if err := os.WriteFile(script, []byte(content), 0755); err != nil {
		t.Fatalf("failed to write mock codex error script: %v", err)
	}
	return script
}
