// Command agnostic is a CLI for running prompts through coding agents.
//
// Usage:
//
//	agnostic [flags] "your prompt here"
//	echo "your prompt" | agnostic [flags]
//
// Flags:
//
//	-agent     Agent to use: claude-code, codex, opencode (default: claude-code)
//	-model     Model name (agent-specific, e.g., "sonnet", "o3", "anthropic/claude-sonnet-4-5")
//	-cwd       Working directory for the agent (default: current directory)
//	-stream    Stream output to stdout in real time (default: true)
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/j3ssie/go-agent-agnostic"
	"github.com/j3ssie/go-agent-agnostic/sdk/claude"
	"github.com/j3ssie/go-agent-agnostic/sdk/codex"
	"github.com/j3ssie/go-agent-agnostic/sdk/opencode"
)

func main() {
	agentFlag := flag.String("agent", "claude-code", "Agent: claude-code, codex, opencode")
	modelFlag := flag.String("model", "", "Model name (agent-specific)")
	cwdFlag := flag.String("cwd", "", "Working directory (default: current directory)")
	streamFlag := flag.Bool("stream", true, "Stream output to stdout in real time")
	timeoutFlag := flag.Duration("timeout", 10*time.Minute, "Timeout for the agent run")
	flag.Parse()

	// Get prompt from args or stdin
	prompt := strings.Join(flag.Args(), " ")
	if prompt == "" {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading stdin: %v\n", err)
			os.Exit(1)
		}
		prompt = strings.TrimSpace(string(data))
	}
	if prompt == "" {
		fmt.Fprintln(os.Stderr, "Usage: agnostic [flags] \"your prompt\"")
		flag.PrintDefaults()
		os.Exit(1)
	}

	cwd := *cwdFlag
	if cwd == "" {
		cwd, _ = os.Getwd()
	}

	opts := &agnostic.Options{
		Cwd:   cwd,
		Model: *modelFlag,
	}

	var agent agnostic.Agent
	switch agnostic.AgentType(*agentFlag) {
	case agnostic.ClaudeCode:
		opts.ClaudeCode = &agnostic.ClaudeCodeOptions{
			PermissionMode:             "bypassPermissions",
			DangerouslySkipPermissions: true,
			IncludePartialMessages:     *streamFlag,
		}
		agent = claude.New(opts)

	case agnostic.Codex:
		opts.Codex = &agnostic.CodexOptions{
			Sandbox: "danger-full-access",
		}
		agent = codex.New(opts)

	case agnostic.OpenCode:
		agent = opencode.New(opts)

	default:
		fmt.Fprintf(os.Stderr, "Unknown agent: %q (use claude-code, codex, or opencode)\n", *agentFlag)
		os.Exit(1)
	}
	defer agent.Close()

	ctx, cancel := context.WithTimeout(context.Background(), *timeoutFlag)
	defer cancel()

	// Handle interrupt
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt)
	go func() {
		<-sigCh
		cancel()
	}()

	var streamWriter io.Writer
	if *streamFlag {
		streamWriter = os.Stdout
	}

	output, err := agent.Run(ctx, prompt, streamWriter)
	if err != nil {
		fmt.Fprintf(os.Stderr, "\nError: %v\n", err)
		os.Exit(1)
	}

	// If not streaming, print the full output
	if !*streamFlag {
		fmt.Print(output)
	}
	fmt.Println()
}
