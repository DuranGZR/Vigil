package llm

import (
	"context"
	"encoding/json"
	"io"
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

func TestOpenAICompatPreservesExtraContentThoughtSignature(t *testing.T) {
	var turn atomic.Int32
	var secondReqBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if turn.Add(1) == 1 {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{
				"choices": [{
					"finish_reason": "tool_calls",
					"message": {
						"role": "assistant",
						"tool_calls": [{
							"id": "call_1",
							"type": "function",
							"function": {"name": "read_file", "arguments": "{\"path\":\"main.go\"}"},
							"extra_content": {"google": {"thought_signature": "sig-abc-123"}}
						}]
					}
				}],
				"usage": {"prompt_tokens": 10, "completion_tokens": 5, "total_tokens": 15}
			}`))
			return
		}
		raw, _ := io.ReadAll(r.Body)
		secondReqBody = string(raw)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [{
				"finish_reason": "stop",
				"message": {"role": "assistant", "content": "done"}
			}],
			"usage": {"prompt_tokens": 20, "completion_tokens": 3, "total_tokens": 23}
		}`))
	}))
	defer srv.Close()

	client := NewOpenAICompatClient(srv.URL, config.NewSecret("test-key"), srv.Client())
	resp1, err := client.Complete(context.Background(), Request{
		Model:    "gemini-3-flash-preview",
		Messages: []Message{{Role: "user", Content: "check main.go"}},
		Tools:    []ToolDefinition{{Name: "read_file", Description: "read", Parameters: map[string]any{"type": "object"}}},
	})
	if err != nil {
		t.Fatalf("turn 1 failed: %v", err)
	}
	if len(resp1.Message.ToolCalls) != 1 || !strings.Contains(string(resp1.Message.ToolCalls[0].ExtraContent), "sig-abc-123") {
		t.Fatalf("expected extra_content thought_signature preserved on turn 1, got %+v", resp1.Message.ToolCalls)
	}

	_, err = client.Complete(context.Background(), Request{
		Model: "gemini-3-flash-preview",
		Messages: []Message{
			{Role: "user", Content: "check main.go"},
			resp1.Message,
			{Role: "tool", ToolCallID: "call_1", Name: "read_file", Content: "package main"},
		},
	})
	if err != nil {
		t.Fatalf("turn 2 failed: %v", err)
	}
	if !strings.Contains(secondReqBody, `"thought_signature":"sig-abc-123"`) {
		t.Fatalf("expected turn 2 outbound JSON to preserve thought_signature, got: %s", secondReqBody)
	}
}

func TestOpenAICompatExtractsCleanGeminiAndOpenAIErrors(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		want   string
	}{
		{
			name:   "gemini array error",
			status: http.StatusTooManyRequests,
			body:   `[{"error":{"code":429,"message":"You exceeded your current quota."}}]`,
			want:   "HTTP 429: You exceeded your current quota.",
		},
		{
			name:   "openai object error",
			status: http.StatusUnauthorized,
			body:   `{"error":{"message":"Invalid API key provided."}}`,
			want:   "HTTP 401: Invalid API key provided.",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			client := NewOpenAICompatClient(srv.URL, config.NewSecret("test-fake-key-12345"), srv.Client())
			_, err := client.Complete(context.Background(), Request{
				Model:    "gemini-flash-lite-latest",
				Messages: []Message{{Role: "user", Content: "hi"}},
			})
			if err == nil || err.Error() != tc.want {
				t.Fatalf("got err=%v, want %q", err, tc.want)
			}
		})
	}
}

func TestRedirectDoesNotForwardPayload(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) { t.Error("unexpected redirected request") }))
	defer target.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
	}))
	defer server.Close()
	c := NewOpenAICompatClient(server.URL, config.NewSecret("unit-test"), server.Client())
	if _, err := c.Complete(t.Context(), Request{Model: "test"}); err == nil {
		t.Fatal("redirect accepted")
	}
}
