// Example: oneshot — send a single prompt to each agent type.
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
	"github.com/j3ssie/go-agent-agnostic/sdk/opencode"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	cwd, _ := os.Getwd()
	prompt := "What files are in the current directory? List them briefly."

	// --- Claude Code ---
	fmt.Println("=== Claude Code ===")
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

	output, err := c.Run(ctx, prompt, nil)
	if err != nil {
		log.Printf("Claude Code error: %v", err)
	} else {
		fmt.Println(output)
	}

	// --- Codex ---
	fmt.Println("\n=== Codex ===")
	cx := codex.New(&agnostic.Options{
		Cwd:   cwd,
		Model: "gpt-5.2",
		Codex: &agnostic.CodexOptions{
			Sandbox: "read-only",
		},
	})
	defer cx.Close()

	output, err = cx.Run(ctx, prompt, nil)
	if err != nil {
		log.Printf("Codex error: %v", err)
	} else {
		fmt.Println(output)
	}

	// --- OpenCode ---
	fmt.Println("\n=== OpenCode ===")
	oc := opencode.New(&agnostic.Options{
		Cwd:   cwd,
		Model: "anthropic/claude-sonnet-4-5",
	})
	defer oc.Close()

	output, err = oc.Run(ctx, prompt, nil)
	if err != nil {
		log.Printf("OpenCode error: %v", err)
	} else {
		fmt.Println(output)
	}
}
