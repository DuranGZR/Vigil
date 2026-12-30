package llm

import (
	"context"
	"encoding/json"
)

// ToolCall represents a function/tool invocation requested by the LLM.
type ToolCall struct {
	ID           string
	Name         string
	Arguments    json.RawMessage
	ExtraContent json.RawMessage
}

// Message represents a single chat turn sent to or received from an LLM provider.
type Message struct {
	Role         string
	Content      string
	ToolCalls    []ToolCall
	ToolCallID   string
	Name         string
	ExtraContent json.RawMessage
}

// ToolDefinition describes a callable tool schema in provider-agnostic form.
type ToolDefinition struct {
	Name        string
	Description string
	Parameters  map[string]any
}

// Request represents a completion request with optional tool definitions.
type Request struct {
	Model       string
	Messages    []Message
	Tools       []ToolDefinition
	Temperature *float64
	MaxTokens   int
}

// Usage captures token accounting reported by the provider.
type Usage struct {
	Incomplete       bool
	PromptTokens     int
	CompletionTokens int
	TotalTokens      int
}

// Response is the normalized completion result returned by a Provider.
type Response struct {
	Message      Message
	FinishReason string
	Usage        Usage
}

// Provider abstracts LLM backends (Gemini OpenAI-compat, Ollama, OpenAI, OpenRouter, or fakes).
type Provider interface {
	Complete(ctx context.Context, req Request) (Response, error)
}
