// Example: streaming — stream agent responses to stdout in real time.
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

	agent := claude.New(&agnostic.Options{
		Cwd:   cwd,
		Model: "sonnet",
		ClaudeCode: &agnostic.ClaudeCodeOptions{
			PermissionMode:             "bypassPermissions",
			DangerouslySkipPermissions: true,
			IncludePartialMessages:     true,
			MaxTurns:                   10,
		},
	})
	defer agent.Close()

	fmt.Println("Streaming response from Claude Code:")
	fmt.Println("---")

	// Pass os.Stdout as streamWriter to see tokens as they arrive
	output, err := agent.Run(ctx, "Write a short poem about Go programming.", os.Stdout)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	fmt.Println("\n---")
	fmt.Printf("Total output length: %d bytes\n", len(output))
}
