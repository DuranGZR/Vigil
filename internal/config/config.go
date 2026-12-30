package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultBaseURL targets Gemini's OpenAI-compatible API endpoint.
	DefaultBaseURL = "https://generativelanguage.googleapis.com/v1beta/openai"
	// DefaultModel is the default LLM model name.
	DefaultModel = "gemini-flash-lite-latest"
	// DefaultCooldown is the default per-signature deduplication cooldown.
	DefaultCooldown = 60 * time.Second
	// DefaultMaxAnalysesPerMin caps LLM diagnosis calls per minute.
	DefaultMaxAnalysesPerMin = 5
	// DefaultRingBufferSize is the default number of recent log lines retained in memory.
	DefaultRingBufferSize = 500
	// DefaultToastEnabled enables native desktop toast notifications by default.
	DefaultToastEnabled = true
	// DefaultBellEnabled disables terminal bell by default.
	DefaultBellEnabled = false
	// DefaultHistoryEnabled persists redacted Markdown diagnosis reports under .vigil/history.
	DefaultHistoryEnabled = true
	// DefaultLogLevel is the default structured log level.
	DefaultLogLevel = "info"

	redactedValue = "[REDACTED]"
)

// Secret wraps a sensitive string so it is never accidentally printed or serialized.
type Secret struct {
	value string
}

// NewSecret constructs a Secret from a raw string value.
func NewSecret(value string) Secret {
	return Secret{value: value}
}

// Value returns the underlying raw secret value. Use only at the outbound request boundary.
func (s Secret) Value() string {
	return s.value
}

// IsSet reports whether the secret holds a non-empty value.
func (s Secret) IsSet() bool {
	return strings.TrimSpace(s.value) != ""
}

// String implements fmt.Stringer without exposing the raw value.
func (s Secret) String() string {
	if s.value == "" {
		return ""
	}
	return redactedValue
}

// GoString implements fmt.GoStringer without exposing the raw value.
func (s Secret) GoString() string {
	if s.value == "" {
		return ""
	}
	return redactedValue
}

// MarshalJSON implements json.Marshaler without exposing the raw value.
func (s Secret) MarshalJSON() ([]byte, error) {
	if s.value == "" {
		return json.Marshal("")
	}
	return json.Marshal(redactedValue)
}

// Config holds validated runtime configuration for vigil.
type Config struct {
	KeySource         string        `json:"-"`
	APIKey            Secret        `json:"api_key"`
	BaseURL           string        `json:"base_url"`
	Model             string        `json:"model"`
	Cooldown          time.Duration `json:"cooldown"`
	MaxAnalysesPerMin int           `json:"max_analyses_per_min"`
	RingBufferSize    int           `json:"ring_buffer_size"`
	ToastEnabled      bool          `json:"toast_enabled"`
	BellEnabled       bool          `json:"bell_enabled"`
	HistoryEnabled    bool          `json:"history_enabled"`
	LogLevel          string        `json:"log_level"`
}

// Default returns a Config populated with safe default values.
func Default() Config {
	return Config{
		BaseURL:           DefaultBaseURL,
		Model:             DefaultModel,
		Cooldown:          DefaultCooldown,
		MaxAnalysesPerMin: DefaultMaxAnalysesPerMin,
		RingBufferSize:    DefaultRingBufferSize,
		ToastEnabled:      DefaultToastEnabled,
		BellEnabled:       DefaultBellEnabled,
		HistoryEnabled:    DefaultHistoryEnabled,
		LogLevel:          DefaultLogLevel,
	}
}

// Load reads configuration from the process environment and validates it.
func Load() (Config, error) {
	return LoadFromEnv(os.LookupEnv)
}

// LoadFromEnv reads configuration via the supplied lookup function and validates it.
func LoadFromEnv(lookup func(string) (string, bool)) (Config, error) {
	cfg := Default()

	if v, ok := lookup("VIGIL_API_KEY"); ok && strings.TrimSpace(v) != "" {
		cfg.APIKey = NewSecret(strings.TrimSpace(v))
	} else if v, ok := lookup("GEMINI_API_KEY"); ok && strings.TrimSpace(v) != "" {
		cfg.APIKey = NewSecret(strings.TrimSpace(v))
	}

	if v, ok := lookup("VIGIL_BASE_URL"); ok && strings.TrimSpace(v) != "" {
		cfg.BaseURL = strings.TrimRight(strings.TrimSpace(v), "/")
	}

	if v, ok := lookup("VIGIL_MODEL"); ok && strings.TrimSpace(v) != "" {
		cfg.Model = strings.TrimSpace(v)
	}

	if v, ok := lookup("VIGIL_COOLDOWN_SEC"); ok && strings.TrimSpace(v) != "" {
		secs, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return Config{}, fmt.Errorf("invalid VIGIL_COOLDOWN_SEC %q: %w", v, err)
		}
		cfg.Cooldown = time.Duration(secs) * time.Second
	}

	if v, ok := lookup("VIGIL_MAX_ANALYSES_PER_MIN"); ok && strings.TrimSpace(v) != "" {
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return Config{}, fmt.Errorf("invalid VIGIL_MAX_ANALYSES_PER_MIN %q: %w", v, err)
		}
		cfg.MaxAnalysesPerMin = n
	}

	if v, ok := lookup("VIGIL_RING_BUFFER_SIZE"); ok && strings.TrimSpace(v) != "" {
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err != nil {
			return Config{}, fmt.Errorf("invalid VIGIL_RING_BUFFER_SIZE %q: %w", v, err)
		}
		cfg.RingBufferSize = n
	}

	if v, ok := lookup("VIGIL_TOAST_ENABLED"); ok && strings.TrimSpace(v) != "" {
		b, err := strconv.ParseBool(strings.TrimSpace(v))
		if err != nil {
			return Config{}, fmt.Errorf("invalid VIGIL_TOAST_ENABLED %q: %w", v, err)
		}
		cfg.ToastEnabled = b
	}

	if v, ok := lookup("VIGIL_BELL_ENABLED"); ok && strings.TrimSpace(v) != "" {
		b, err := strconv.ParseBool(strings.TrimSpace(v))
		if err != nil {
			return Config{}, fmt.Errorf("invalid VIGIL_BELL_ENABLED %q: %w", v, err)
		}
		cfg.BellEnabled = b
	}

	if v, ok := lookup("VIGIL_HISTORY_ENABLED"); ok && strings.TrimSpace(v) != "" {
		b, err := strconv.ParseBool(strings.TrimSpace(v))
		if err != nil {
			return Config{}, fmt.Errorf("invalid VIGIL_HISTORY_ENABLED %q: %w", v, err)
		}
		cfg.HistoryEnabled = b
	}

	if v, ok := lookup("VIGIL_LOG_LEVEL"); ok && strings.TrimSpace(v) != "" {
		cfg.LogLevel = strings.ToLower(strings.TrimSpace(v))
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// Validate checks that all configuration values are within valid bounds.
func (c Config) Validate() error {
	if strings.TrimSpace(c.BaseURL) == "" {
		return fmt.Errorf("VIGIL_BASE_URL must not be empty")
	}
	if strings.TrimSpace(c.Model) == "" {
		return fmt.Errorf("VIGIL_MODEL must not be empty")
	}
	if c.Cooldown <= 0 {
		return fmt.Errorf("VIGIL_COOLDOWN_SEC must be positive, got %v", c.Cooldown)
	}
	if c.MaxAnalysesPerMin < 1 || c.MaxAnalysesPerMin > 60 {
		return fmt.Errorf("VIGIL_MAX_ANALYSES_PER_MIN must be between 1 and 60, got %d", c.MaxAnalysesPerMin)
	}
	if c.RingBufferSize < 50 {
		return fmt.Errorf("VIGIL_RING_BUFFER_SIZE must be at least 50, got %d", c.RingBufferSize)
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("invalid VIGIL_LOG_LEVEL %q: must be one of debug, info, warn, error", c.LogLevel)
	}
	return nil
}
