package agnostic

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// RunAll executes the same prompt on multiple agents concurrently and returns all results.
// Each agent runs independently; failures in one do not affect others.
func RunAll(ctx context.Context, prompt string, agents ...Agent) []Result {
	results := make([]Result, len(agents))
	var wg sync.WaitGroup

	for i, agent := range agents {
		wg.Add(1)
		go func(idx int, a Agent) {
			defer wg.Done()
			start := time.Now()
			output, err := a.Run(ctx, prompt, nil)
			results[idx] = Result{
				Agent:    a.Type(),
				Output:   output,
				Err:      err,
				Duration: time.Since(start),
			}
		}(i, agent)
	}

	wg.Wait()
	return results
}

// RunFirst executes the same prompt on multiple agents concurrently and returns
// the first successful result. Remaining agents are cancelled.
// Returns an error only if all agents fail.
func RunFirst(ctx context.Context, prompt string, agents ...Agent) (*Result, error) {
	if len(agents) == 0 {
		return nil, fmt.Errorf("no agents provided")
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	type indexedResult struct {
		result Result
		idx    int
	}

	ch := make(chan indexedResult, len(agents))
	for i, agent := range agents {
		go func(idx int, a Agent) {
			start := time.Now()
			output, err := a.Run(ctx, prompt, nil)
			ch <- indexedResult{
				result: Result{
					Agent:    a.Type(),
					Output:   output,
					Err:      err,
					Duration: time.Since(start),
				},
				idx: idx,
			}
		}(i, agent)
	}

	var errors []error
	for range agents {
		ir := <-ch
		if ir.result.Err == nil {
			cancel() // cancel remaining agents
			return &ir.result, nil
		}
		errors = append(errors, ir.result.Err)
	}

	return nil, fmt.Errorf("all %d agents failed: %v", len(agents), errors)
}
