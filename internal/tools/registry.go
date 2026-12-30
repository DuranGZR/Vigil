package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/DuranGZR/Vigil/internal/docker"
	"github.com/DuranGZR/Vigil/internal/redact"
)

const maxToolOutputBytes = 12 * 1024 // 12 KiB hard cap per tool output

// ToolDef describes a read-only tool exposed to the LLM investigator.
type ToolDef struct {
	Name        string
	Description string
	Parameters  map[string]any
}

// Handler executes a tool call with raw JSON arguments and returns plain text output.
type Handler func(ctx context.Context, args json.RawMessage) (string, error)

type entry struct {
	def     ToolDef
	handler Handler
}

// Registry stores read-only tools and enforces secret scrubbing and output truncation on every call.
type Registry struct {
	tools map[string]entry
}

// NewRegistry creates an empty tool Registry.
func NewRegistry() *Registry {
	return &Registry{
		tools: make(map[string]entry),
	}
}

// Register adds or replaces a tool definition and its handler.
func (r *Registry) Register(def ToolDef, handler Handler) {
	r.tools[def.Name] = entry{
		def:     def,
		handler: handler,
	}
}

// Definitions returns registered tool definitions sorted deterministically by name.
func (r *Registry) Definitions() []ToolDef {
	defs := make([]ToolDef, 0, len(r.tools))
	for _, e := range r.tools {
		defs = append(defs, e.def)
	}
	sort.Slice(defs, func(i, j int) bool {
		return defs[i].Name < defs[j].Name
	})
	return defs
}

// Execute invokes a registered tool, scrubs secrets from its output, and caps output length.
func (r *Registry) Execute(ctx context.Context, name string, args json.RawMessage) (string, error) {
	e, ok := r.tools[name]
	if !ok {
		return "", fmt.Errorf("unknown tool %q", name)
	}

	out, err := e.handler(ctx, args)
	if err != nil {
		return "", fmt.Errorf("%s: %s", name, redact.Scrub(err.Error()))
	}

	scrubbed := redact.Scrub(out)
	if len(scrubbed) > maxToolOutputBytes {
		scrubbed = scrubbed[:maxToolOutputBytes] + "\n... [output truncated at 12 KiB]"
	}
	return scrubbed, nil
}

// Options configures the default Level 2 read-only detective toolset.
type Options struct {
	SourceRoot string
	Mounts     []docker.Mount
	Docker     docker.Reader
	Containers []docker.ContainerInfo
}

// NewDetectiveRegistry constructs a Registry containing the 5 read-only detective tools:
// read_file, search_code, git_diff, docker_logs, and docker_inspect.
func NewDetectiveRegistry(opts Options) (*Registry, error) {
	reg := NewRegistry()

	var pol *redact.Policy
	if opts.SourceRoot != "" {
		p, err := redact.NewPolicy(opts.SourceRoot)
		if err != nil {
			return nil, fmt.Errorf("initialize source policy: %w", err)
		}
		pol = p
		registerFSTools(reg, pol, opts.Mounts)
		registerGitTool(reg, pol)
	}

	if opts.Docker != nil && len(opts.Containers) > 0 {
		registerDockerTools(reg, opts.Docker, opts.Containers)
	}

	return reg, nil
}
