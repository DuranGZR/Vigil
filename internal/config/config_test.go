package config

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func mapLookup(env map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		v, ok := env[key]
		return v, ok
	}
}

func TestLoadFromEnvDefaults(t *testing.T) {
	cfg, err := LoadFromEnv(mapLookup(map[string]string{}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.APIKey.IsSet() {
		t.Fatalf("expected APIKey to be unset by default")
	}
	if cfg.BaseURL != DefaultBaseURL {
		t.Fatalf("BaseURL = %q, want %q", cfg.BaseURL, DefaultBaseURL)
	}
	if cfg.Model != DefaultModel {
		t.Fatalf("Model = %q, want %q", cfg.Model, DefaultModel)
	}
	if cfg.Cooldown != 60*time.Second {
		t.Fatalf("Cooldown = %v, want 60s", cfg.Cooldown)
	}
	if cfg.MaxAnalysesPerMin != 5 {
		t.Fatalf("MaxAnalysesPerMin = %d, want 5", cfg.MaxAnalysesPerMin)
	}
	if cfg.RingBufferSize != 500 {
		t.Fatalf("RingBufferSize = %d, want 500", cfg.RingBufferSize)
	}
	if !cfg.ToastEnabled {
		t.Fatalf("expected ToastEnabled=true")
	}
	if cfg.BellEnabled {
		t.Fatalf("expected BellEnabled=false")
	}
	if !cfg.HistoryEnabled {
		t.Fatalf("expected HistoryEnabled=true")
	}
	if cfg.LogLevel != "info" {
		t.Fatalf("LogLevel = %q, want info", cfg.LogLevel)
	}
}

func TestLoadFromEnvOverrides(t *testing.T) {
	cfg, err := LoadFromEnv(mapLookup(map[string]string{
		"VIGIL_API_KEY":              "test-secret-key",
		"GEMINI_API_KEY":             "ignored-fallback",
		"VIGIL_BASE_URL":             "http://localhost:11434/v1/",
		"VIGIL_MODEL":                "qwen2.5-coder:3b",
		"VIGIL_COOLDOWN_SEC":         "120",
		"VIGIL_MAX_ANALYSES_PER_MIN": "10",
		"VIGIL_RING_BUFFER_SIZE":     "1000",
		"VIGIL_TOAST_ENABLED":        "false",
		"VIGIL_BELL_ENABLED":         "true",
		"VIGIL_HISTORY_ENABLED":      "false",
		"VIGIL_LOG_LEVEL":            "DEBUG",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.APIKey.Value() != "test-secret-key" {
		t.Fatalf("APIKey.Value() = %q, want test-secret-key", cfg.APIKey.Value())
	}
	if cfg.BaseURL != "http://localhost:11434/v1" {
		t.Fatalf("BaseURL = %q, want trailing slash trimmed", cfg.BaseURL)
	}
	if cfg.Model != "qwen2.5-coder:3b" {
		t.Fatalf("Model = %q, want qwen2.5-coder:3b", cfg.Model)
	}
	if cfg.Cooldown != 120*time.Second {
		t.Fatalf("Cooldown = %v, want 120s", cfg.Cooldown)
	}
	if cfg.MaxAnalysesPerMin != 10 {
		t.Fatalf("MaxAnalysesPerMin = %d, want 10", cfg.MaxAnalysesPerMin)
	}
	if cfg.RingBufferSize != 1000 {
		t.Fatalf("RingBufferSize = %d, want 1000", cfg.RingBufferSize)
	}
	if cfg.ToastEnabled {
		t.Fatalf("expected ToastEnabled=false")
	}
	if !cfg.BellEnabled {
		t.Fatalf("expected BellEnabled=true")
	}
	if cfg.HistoryEnabled {
		t.Fatalf("expected HistoryEnabled=false")
	}
	if cfg.LogLevel != "debug" {
		t.Fatalf("LogLevel = %q, want debug", cfg.LogLevel)
	}
}

func TestLoadFromEnvGeminiFallback(t *testing.T) {
	cfg, err := LoadFromEnv(mapLookup(map[string]string{
		"GEMINI_API_KEY": "gemini-fallback-key",
	}))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !cfg.APIKey.IsSet() || cfg.APIKey.Value() != "gemini-fallback-key" {
		t.Fatalf("expected GEMINI_API_KEY fallback to be loaded")
	}
}

func TestLoadFromEnvValidationErrors(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
	}{
		{"bad cooldown syntax", map[string]string{"VIGIL_COOLDOWN_SEC": "abc"}},
		{"zero cooldown", map[string]string{"VIGIL_COOLDOWN_SEC": "0"}},
		{"negative cooldown", map[string]string{"VIGIL_COOLDOWN_SEC": "-5"}},
		{"bad max analyses syntax", map[string]string{"VIGIL_MAX_ANALYSES_PER_MIN": "nope"}},
		{"max analyses too low", map[string]string{"VIGIL_MAX_ANALYSES_PER_MIN": "0"}},
		{"max analyses too high", map[string]string{"VIGIL_MAX_ANALYSES_PER_MIN": "61"}},
		{"bad ring buffer syntax", map[string]string{"VIGIL_RING_BUFFER_SIZE": "x"}},
		{"ring buffer too small", map[string]string{"VIGIL_RING_BUFFER_SIZE": "49"}},
		{"bad toast bool", map[string]string{"VIGIL_TOAST_ENABLED": "maybe"}},
		{"bad bell bool", map[string]string{"VIGIL_BELL_ENABLED": "nah"}},
		{"bad history bool", map[string]string{"VIGIL_HISTORY_ENABLED": "nah"}},
		{"bad log level", map[string]string{"VIGIL_LOG_LEVEL": "verbose"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := LoadFromEnv(mapLookup(tc.env)); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}

	emptyBase := Default()
	emptyBase.BaseURL = "   "
	if err := emptyBase.Validate(); err == nil {
		t.Fatalf("expected error for empty BaseURL")
	}

	emptyModel := Default()
	emptyModel.Model = ""
	if err := emptyModel.Validate(); err == nil {
		t.Fatalf("expected error for empty Model")
	}
}

func TestSecretRedaction(t *testing.T) {
	raw := "super-secret-token-12345"
	s := NewSecret(raw)

	if s.String() != "[REDACTED]" {
		t.Fatalf("String() = %q, want [REDACTED]", s.String())
	}
	if s.GoString() != "[REDACTED]" {
		t.Fatalf("GoString() = %q, want [REDACTED]", s.GoString())
	}
	if got := fmt.Sprintf("%s %v %#v", s, s, s); strings.Contains(got, raw) {
		t.Fatalf("fmt leaked raw secret: %s", got)
	}

	cfg := Default()
	cfg.APIKey = s
	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	if strings.Contains(string(data), raw) {
		t.Fatalf("json.Marshal leaked raw secret: %s", string(data))
	}
	if !strings.Contains(string(data), `"api_key":"[REDACTED]"`) {
		t.Fatalf("expected redacted api_key in JSON, got %s", string(data))
	}

	empty := NewSecret("")
	if empty.IsSet() || empty.String() != "" || empty.GoString() != "" {
		t.Fatalf("empty Secret should remain empty")
	}
	emptyJSON, err := json.Marshal(empty)
	if err != nil || string(emptyJSON) != `""` {
		t.Fatalf("expected empty JSON string, got %s (err=%v)", string(emptyJSON), err)
	}
}
