package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/DuranGZR/Vigil/internal/config"
)

func TestOpenAICompatClientToolCallAndAuth(t *testing.T) {
	var gotAuth string
	var gotModel string
	var gotTools int

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		gotAuth = r.Header.Get("Authorization")
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode body: %v", err)
		}
		gotModel, _ = payload["model"].(string)
		if tools, ok := payload["tools"].([]any); ok {
			gotTools = len(tools)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [{
				"finish_reason": "tool_calls",
				"message": {
					"role": "assistant",
					"tool_calls": [{
						"id": "call_1",
						"type": "function",
						"function": {"name": "read_file", "arguments": "{\"path\":\"src/orders.ts\"}"}
					}]
				}
			}],
			"usage": {"prompt_tokens": 120, "completion_tokens": 25, "total_tokens": 145}
		}`))
	}))
	defer srv.Close()

	client := NewOpenAICompatClient(srv.URL, config.NewSecret("test-key-xyz"), srv.Client())
	resp, err := client.Complete(context.Background(), Request{
		Model:    "gemini-2.5-flash",
		Messages: []Message{{Role: "user", Content: "diagnose"}},
		Tools:    []ToolDefinition{{Name: "read_file", Description: "read", Parameters: map[string]any{"type": "object"}}},
	})
	if err != nil {
		t.Fatalf("Complete failed: %v", err)
	}
	if gotAuth != "Bearer test-key-xyz" {
		t.Fatalf("Authorization = %q, want Bearer test-key-xyz", gotAuth)
	}
	if gotModel != "gemini-2.5-flash" || gotTools != 1 {
		t.Fatalf("got model=%q tools=%d", gotModel, gotTools)
	}
	if len(resp.Message.ToolCalls) != 1 || resp.Message.ToolCalls[0].Name != "read_file" {
		t.Fatalf("unexpected tool calls: %+v", resp.Message.ToolCalls)
	}
	if resp.Usage.TotalTokens != 145 {
		t.Fatalf("TotalTokens = %d, want 145", resp.Usage.TotalTokens)
	}
}

func TestOpenAICompatClientKeylessOllamaAndRetry(t *testing.T) {
	var attempts atomic.Int32
	var gotAuth string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		if attempts.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte("busy"))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"ok"}}]}`))
	}))
	defer srv.Close()

	client := NewOpenAICompatClient(srv.URL, config.NewSecret(""), srv.Client())
	resp, err := client.Complete(context.Background(), Request{
		Model:    "qwen2.5-coder:3b",
		Messages: []Message{{Role: "user", Content: "hi"}},
	})
	if err != nil {
		t.Fatalf("Complete failed: %v", err)
	}
	if gotAuth != "" {
		t.Fatalf("expected no Authorization header for keyless Ollama mode, got %q", gotAuth)
	}
	if attempts.Load() != 2 || resp.Message.Content != "ok" {
		t.Fatalf("expected 1 retry and 'ok', attempts=%d content=%q", attempts.Load(), resp.Message.Content)
	}
}

func TestOpenAICompatClientRedactsKeyInErrors(t *testing.T) {
	secret := "my-ultra-secret-api-key-999"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("invalid key: " + secret))
	}))
	defer srv.Close()

	client := NewOpenAICompatClient(srv.URL, config.NewSecret(secret), srv.Client())
	_, err := client.Complete(context.Background(), Request{
		Model:    "gemini-2.5-flash",
		Messages: []Message{{Role: "user", Content: "hi"}},
	})
	if err == nil {
		t.Fatalf("expected error on HTTP 401")
	}
	if strings.Contains(err.Error(), secret) {
		t.Fatalf("error leaked API key: %s", err.Error())
	}
}
