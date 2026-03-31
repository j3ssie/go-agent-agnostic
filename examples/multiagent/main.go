// Example: multiagent — run the same prompt on multiple agents concurrently.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/j3ssie/go-agent-agnostic"
	"github.com/j3ssie/go-agent-agnostic/sdk/claude"
	"github.com/j3ssie/go-agent-agnostic/sdk/codex"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	cwd, _ := os.Getwd()
	prompt := "List the files in the current directory and briefly describe what each one does."

	// Create multiple agents
	c := claude.New(&agnostic.Options{
		Cwd:   cwd,
		Model: "sonnet",
		ClaudeCode: &agnostic.ClaudeCodeOptions{
			PermissionMode:             "bypassPermissions",
			DangerouslySkipPermissions: true,
			MaxTurns:                   5,
		},
	})
	defer c.Close()

	cx := codex.New(&agnostic.Options{
		Cwd:   cwd,
		Model: "gpt-4.1",
		Codex: &agnostic.CodexOptions{
			Sandbox: "read-only",
		},
	})
	defer cx.Close()

	// --- RunAll: get responses from all agents ---
	fmt.Println("=== RunAll: Running prompt on all agents ===")
	fmt.Println()

	results := agnostic.RunAll(ctx, prompt, c, cx)
	for _, r := range results {
		fmt.Printf("--- %s (took %s) ---\n", r.Agent, r.Duration.Round(time.Millisecond))
		if r.Err != nil {
			fmt.Printf("Error: %v\n", r.Err)
		} else {
			// Truncate long output for display
			output := r.Output
			if len(output) > 500 {
				output = output[:500] + "..."
			}
			fmt.Println(output)
		}
		fmt.Println()
	}

	// --- RunFirst: get the fastest successful response ---
	fmt.Println("=== RunFirst: Getting fastest response ===")
	fmt.Println()

	// Recreate agents since they may have been used above
	c2 := claude.New(&agnostic.Options{
		Cwd:   cwd,
		Model: "sonnet",
		ClaudeCode: &agnostic.ClaudeCodeOptions{
			PermissionMode:             "bypassPermissions",
			DangerouslySkipPermissions: true,
			MaxTurns:                   5,
		},
	})
	defer c2.Close()

	cx2 := codex.New(&agnostic.Options{
		Cwd:   cwd,
		Model: "gpt-4.1",
		Codex: &agnostic.CodexOptions{
			Sandbox: "read-only",
		},
	})
	defer cx2.Close()

	result, err := agnostic.RunFirst(ctx, prompt, c2, cx2)
	if err != nil {
		log.Fatalf("All agents failed: %v", err)
	}

	fmt.Printf("Winner: %s (took %s)\n", result.Agent, result.Duration.Round(time.Millisecond))
	output := result.Output
	if len(output) > 500 {
		output = output[:500] + "..."
	}
	fmt.Println(output)
}
