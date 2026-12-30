package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/DuranGZR/Vigil/internal/config"
	"github.com/DuranGZR/Vigil/internal/redact"
)

const (
	defaultHTTPTimeout = 45 * time.Second
	retryBackoff       = 400 * time.Millisecond
	maxErrBodyBytes    = 2048
)

// OpenAICompatClient talks to any OpenAI-compatible /chat/completions endpoint
// (Gemini, Ollama, OpenAI, OpenRouter, vLLM, etc.).
type OpenAICompatClient struct {
	baseURL    string
	apiKey     config.Secret
	httpClient *http.Client
}

// NewOpenAICompatClient constructs a client for baseURL with optional API key authentication.
func NewOpenAICompatClient(baseURL string, apiKey config.Secret, httpClient *http.Client) *OpenAICompatClient {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultHTTPTimeout}
	}
	client := *httpClient
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &OpenAICompatClient{
		baseURL:    strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		apiKey:     apiKey,
		httpClient: &client,
	}
}

type wireTool struct {
	Type     string       `json:"type"`
	Function wireFunction `json:"function"`
}

type wireFunction struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Parameters  map[string]any `json:"parameters,omitempty"`
}

type wireToolCall struct {
	ID           string           `json:"id"`
	Type         string           `json:"type"`
	Function     wireToolCallFunc `json:"function"`
	ExtraContent json.RawMessage  `json:"extra_content,omitempty"`
}

type wireToolCallFunc struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

type wireMessage struct {
	Role         string          `json:"role"`
	Content      string          `json:"content,omitempty"`
	Name         string          `json:"name,omitempty"`
	ToolCallID   string          `json:"tool_call_id,omitempty"`
	ToolCalls    []wireToolCall  `json:"tool_calls,omitempty"`
	ExtraContent json.RawMessage `json:"extra_content,omitempty"`
}

type wireRequest struct {
	Model       string        `json:"model"`
	Messages    []wireMessage `json:"messages"`
	Tools       []wireTool    `json:"tools,omitempty"`
	Temperature *float64      `json:"temperature,omitempty"`
	MaxTokens   int           `json:"max_tokens,omitempty"`
}

type wireResponse struct {
	Choices []struct {
		Message      wireMessage `json:"message"`
		FinishReason string      `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// Complete sends a chat-completions request with optional tool schemas and parses tool calls.
// It retries once on transient HTTP 429/502/503 responses.
func (c *OpenAICompatClient) Complete(ctx context.Context, req Request) (Response, error) {
	wReq := wireRequest{
		Model:       req.Model,
		Messages:    toWireMessages(req.Messages),
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
	}
	if len(req.Tools) > 0 {
		wReq.Tools = make([]wireTool, 0, len(req.Tools))
		for _, t := range req.Tools {
			wReq.Tools = append(wReq.Tools, wireTool{
				Type: "function",
				Function: wireFunction{
					Name:        t.Name,
					Description: t.Description,
					Parameters:  t.Parameters,
				},
			})
		}
	}

	payload, err := json.Marshal(wReq)
	if err != nil {
		return Response{}, fmt.Errorf("marshal llm request: %w", err)
	}

	endpoint := c.baseURL + "/chat/completions"
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		if attempt > 0 {
			timer := time.NewTimer(retryBackoff)
			select {
			case <-ctx.Done():
				timer.Stop()
				return Response{}, ctx.Err()
			case <-timer.C:
			}
		}

		resp, retryable, err := c.doOnce(ctx, endpoint, payload)
		if err == nil {
			return resp, nil
		}
		lastErr = err
		if !retryable || ctx.Err() != nil {
			break
		}
	}
	return Response{}, lastErr
}

func (c *OpenAICompatClient) doOnce(ctx context.Context, endpoint string, payload []byte) (Response, bool, error) {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payload))
	if err != nil {
		return Response{}, false, fmt.Errorf("create llm request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if c.apiKey.IsSet() {
		httpReq.Header.Set("Authorization", "Bearer "+c.apiKey.Value())
	}

	httpResp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return Response{}, true, fmt.Errorf("llm request failed: %s", redact.Scrub(err.Error()))
	}
	defer func() { _ = httpResp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(httpResp.Body, 4*1024*1024))
	if err != nil {
		return Response{}, false, fmt.Errorf("read llm response: %w", err)
	}

	if httpResp.StatusCode >= 300 {
		retryable := httpResp.StatusCode == http.StatusTooManyRequests ||
			httpResp.StatusCode == http.StatusBadGateway ||
			httpResp.StatusCode == http.StatusServiceUnavailable
		snippet := extractAPIErrorMessage(body)
		if len(snippet) > maxErrBodyBytes {
			snippet = snippet[:maxErrBodyBytes] + "..."
		}
		// Never allow an echoed API key to leak in error text.
		snippet = redact.Scrub(snippet)
		if c.apiKey.IsSet() {
			snippet = strings.ReplaceAll(snippet, c.apiKey.Value(), "[REDACTED]")
		}
		return Response{}, retryable, fmt.Errorf("HTTP %d: %s", httpResp.StatusCode, snippet)
	}

	var wResp wireResponse
	if err := json.Unmarshal(body, &wResp); err != nil {
		return Response{}, false, fmt.Errorf("decode llm response: %w", err)
	}
	if wResp.Error != nil && wResp.Error.Message != "" {
		return Response{}, false, fmt.Errorf("llm error: %s", redact.Scrub(wResp.Error.Message))
	}
	if len(wResp.Choices) == 0 {
		return Response{}, false, fmt.Errorf("llm returned no choices")
	}

	choice := wResp.Choices[0]
	msg := Message{
		Role:         choice.Message.Role,
		Content:      choice.Message.Content,
		ExtraContent: choice.Message.ExtraContent,
	}
	if len(choice.Message.ToolCalls) > 0 {
		msg.ToolCalls = make([]ToolCall, 0, len(choice.Message.ToolCalls))
		for _, tc := range choice.Message.ToolCalls {
			rawArgs := strings.TrimSpace(tc.Function.Arguments)
			if rawArgs == "" {
				rawArgs = "{}"
			}
			msg.ToolCalls = append(msg.ToolCalls, ToolCall{
				ID:           tc.ID,
				Name:         tc.Function.Name,
				Arguments:    json.RawMessage(rawArgs),
				ExtraContent: tc.ExtraContent,
			})
		}
	}

	return Response{
		Message:      msg,
		FinishReason: choice.FinishReason,
		Usage: Usage{
			PromptTokens:     wResp.Usage.PromptTokens,
			CompletionTokens: wResp.Usage.CompletionTokens,
			TotalTokens:      wResp.Usage.TotalTokens,
		},
	}, false, nil
}

func extractAPIErrorMessage(body []byte) string {
	type apiErrEnvelope struct {
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	var obj apiErrEnvelope
	if err := json.Unmarshal(body, &obj); err == nil && obj.Error != nil && strings.TrimSpace(obj.Error.Message) != "" {
		return strings.TrimSpace(obj.Error.Message)
	}
	var arr []apiErrEnvelope
	if err := json.Unmarshal(body, &arr); err == nil && len(arr) > 0 && arr[0].Error != nil && strings.TrimSpace(arr[0].Error.Message) != "" {
		return strings.TrimSpace(arr[0].Error.Message)
	}
	return strings.TrimSpace(string(body))
}

func toWireMessages(msgs []Message) []wireMessage {
	out := make([]wireMessage, 0, len(msgs))
	for _, m := range msgs {
		wm := wireMessage{
			Role:         m.Role,
			Content:      m.Content,
			Name:         m.Name,
			ToolCallID:   m.ToolCallID,
			ExtraContent: m.ExtraContent,
		}
		if len(m.ToolCalls) > 0 {
			wm.ToolCalls = make([]wireToolCall, 0, len(m.ToolCalls))
			for _, tc := range m.ToolCalls {
				args := string(tc.Arguments)
				if strings.TrimSpace(args) == "" {
					args = "{}"
				}
				wm.ToolCalls = append(wm.ToolCalls, wireToolCall{
					ID:   tc.ID,
					Type: "function",
					Function: wireToolCallFunc{
						Name:      tc.Name,
						Arguments: args,
					},
					ExtraContent: tc.ExtraContent,
				})
			}
		}
		out = append(out, wm)
	}
	return out
}
