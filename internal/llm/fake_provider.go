package llm

import (
	"context"
	"fmt"
	"sync"
)

// ScriptedStep represents one queued response or error returned by FakeProvider.
type ScriptedStep struct {
	Response Response
	Err      error
}

// FakeProvider is a deterministic offline Provider for unit tests.
type FakeProvider struct {
	mu       sync.Mutex
	Steps    []ScriptedStep
	Requests []Request
}

// Complete pops the next scripted response and records the incoming request.
func (f *FakeProvider) Complete(_ context.Context, req Request) (Response, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.Requests = append(f.Requests, req)
	if len(f.Steps) == 0 {
		return Response{}, fmt.Errorf("FakeProvider: no scripted steps remaining")
	}
	step := f.Steps[0]
	f.Steps = f.Steps[1:]
	return step.Response, step.Err
}
