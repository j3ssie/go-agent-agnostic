// Example: switching — pick an agent at runtime via environment variable.
//
// Usage:
//
//	AGENT=claude-code go run .
//	AGENT=codex go run .
//	AGENT=opencode go run .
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
	agentName := os.Getenv("AGENT")
	if agentName == "" {
		agentName = "claude-code"
	}

	opts := &agnostic.Options{
		Cwd:          cwd,
		SystemPrompt: "You are a helpful coding assistant. Be concise.",
	}

	var agent agnostic.Agent
	switch agnostic.AgentType(agentName) {
	case agnostic.ClaudeCode:
		opts.Model = "sonnet"
		opts.ClaudeCode = &agnostic.ClaudeCodeOptions{
			PermissionMode:             "bypassPermissions",
			DangerouslySkipPermissions: true,
			MaxTurns:                   5,
		}
		agent = claude.New(opts)

	case agnostic.Codex:
		opts.Model = "gpt-4.1"
		opts.Codex = &agnostic.CodexOptions{
			Sandbox: "read-only",
		}
		agent = codex.New(opts)

	case agnostic.OpenCode:
		opts.Model = "anthropic/claude-sonnet-4-5"
		agent = opencode.New(opts)

	default:
		log.Fatalf("Unknown agent: %q (use claude-code, codex, or opencode)", agentName)
	}
	defer agent.Close()

	fmt.Printf("Using agent: %s\n\n", agent.Type())

	output, err := agent.Run(ctx, "What is the current directory structure?", os.Stdout)
	if err != nil {
		log.Fatalf("Error: %v", err)
	}

	fmt.Printf("\n\nDone. Output: %d bytes\n", len(output))
}
