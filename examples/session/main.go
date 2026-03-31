// Example: session — reuse a session ID to continue a conversation across
// separate agent instances, similar to `claude --session-id <id>` and
// `claude --resume <id>`.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/j3ssie/go-agent-agnostic"
	"github.com/j3ssie/go-agent-agnostic/sdk/claude"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	cwd, _ := os.Getwd()

	// --- Turn 1: Start a new session ---
	fmt.Println("=== Turn 1: Initial prompt ===")
	agent1 := claude.New(&agnostic.Options{
		Cwd:   cwd,
		Model: "sonnet",
		ClaudeCode: &agnostic.ClaudeCodeOptions{
			PermissionMode:             "bypassPermissions",
			DangerouslySkipPermissions: true,
			MaxTurns:                   3,
		},
	})

	output, err := agent1.Run(ctx, "My favorite color is blue. Remember that. Reply with just: OK, noted.", nil)
	if err != nil {
		log.Fatalf("Turn 1 failed: %v", err)
	}
	fmt.Println(output)

	// Retrieve the session ID from the first run
	sp, ok := agent1.(agnostic.SessionProvider)
	if !ok {
		log.Fatal("agent does not support sessions")
	}
	sessionID := sp.LastSessionID()
	fmt.Printf("\nSession ID: %s\n", sessionID)
	agent1.Close()

	// --- Turn 2: Resume the session with a follow-up ---
	fmt.Println("\n=== Turn 2: Resume session ===")
	agent2 := claude.New(&agnostic.Options{
		Cwd:   cwd,
		Model: "sonnet",
		ClaudeCode: &agnostic.ClaudeCodeOptions{
			PermissionMode:             "bypassPermissions",
			DangerouslySkipPermissions: true,
			MaxTurns:                   3,
			Resume:                     sessionID,
		},
	})
	defer agent2.Close()

	output, err = agent2.Run(ctx, "What is my favorite color?", nil)
	if err != nil {
		log.Fatalf("Turn 2 failed: %v", err)
	}
	fmt.Println(output)
}
