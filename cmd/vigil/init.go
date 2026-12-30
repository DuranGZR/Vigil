package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/x/term"

	"github.com/DuranGZR/Vigil/internal/config"
)

type initProvider struct {
	name         string
	baseURL      string
	defaultModel string
	keyEnv       string
	keyless      bool
}

var initProviders = []initProvider{
	{
		name:         "Gemini AI Studio (recommended, free key at https://aistudio.google.com/apikey)",
		baseURL:      "https://generativelanguage.googleapis.com/v1beta/openai",
		defaultModel: "gemini-flash-lite-latest",
		keyEnv:       "GEMINI_API_KEY",
	},
	{
		name:         "Local Ollama (offline, no API key required)",
		baseURL:      "http://localhost:11434/v1",
		defaultModel: "qwen2.5-coder:3b",
		keyless:      true,
	},
	{
		name:         "OpenAI",
		baseURL:      "https://api.openai.com/v1",
		defaultModel: "gpt-4o-mini",
		keyEnv:       "VIGIL_API_KEY",
	},
	{
		name:         "OpenRouter",
		baseURL:      "https://openrouter.ai/api/v1",
		defaultModel: "anthropic/claude-3.5-sonnet",
		keyEnv:       "VIGIL_API_KEY",
	},
}

func defaultGlobalEnvPath() (string, error) {
	if cfgDir, err := os.UserConfigDir(); err == nil && strings.TrimSpace(cfgDir) != "" {
		return filepath.Join(cfgDir, "vigil", ".env"), nil
	}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("locate user config dir: %w", err)
	}
	return filepath.Join(homeDir, ".vigil", ".env"), nil
}

func runInitWizard(in io.Reader, out io.Writer, envPath string) error {
	r := bufio.NewReader(in)
	_, _ = fmt.Fprintln(out, "vigil init — global provider setup")
	_, _ = fmt.Fprintln(out, "")
	for i, p := range initProviders {
		_, _ = fmt.Fprintf(out, "  [%d] %s\n", i+1, p.name)
	}
	_, _ = fmt.Fprint(out, "\nSelect provider [1-4] (default 1): ")
	choiceRaw, err := readLine(r)
	if err != nil {
		return err
	}
	choiceIdx := 0
	switch strings.TrimSpace(choiceRaw) {
	case "", "1":
		choiceIdx = 0
	case "2":
		choiceIdx = 1
	case "3":
		choiceIdx = 2
	case "4":
		choiceIdx = 3
	default:
		return fmt.Errorf("invalid provider choice %q (expected 1-4)", strings.TrimSpace(choiceRaw))
	}
	prov := initProviders[choiceIdx]

	_, _ = fmt.Fprintf(out, "Model (default %s): ", prov.defaultModel)
	modelRaw, err := readLine(r)
	if err != nil {
		return err
	}
	model := strings.TrimSpace(modelRaw)
	if model == "" {
		model = prov.defaultModel
	}

	var apiKey string
	if !prov.keyless {
		_, _ = fmt.Fprintf(out, "%s: ", prov.keyEnv)
		var keyRaw string
		if f, ok := in.(*os.File); ok && term.IsTerminal(f.Fd()) {
			var raw []byte
			raw, err = term.ReadPassword(f.Fd())
			fmt.Fprintln(out)
			keyRaw = string(raw)
		} else {
			keyRaw, err = readLine(r)
		}
		if err != nil {
			return err
		}
		apiKey = strings.TrimSpace(keyRaw)
		apiKey = strings.Trim(apiKey, `"'`)
		if apiKey == "" {
			return fmt.Errorf("%s must not be empty (choose option 2 for keyless Ollama)", prov.keyEnv)
		}
	}

	var b strings.Builder
	old, err := os.ReadFile(envPath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, line := range strings.SplitAfter(string(old), "\n") {
		key, _, _ := strings.Cut(line, "=")
		switch strings.TrimSpace(key) {
		case "VIGIL_MODEL", "VIGIL_BASE_URL", "VIGIL_API_KEY", "GEMINI_API_KEY":
			continue
		}
		b.WriteString(line)
	}
	if b.Len() > 0 && !strings.HasSuffix(b.String(), "\n") {
		b.WriteByte('\n')
	}
	if prov.keyEnv != "" && apiKey != "" {
		fmt.Fprintf(&b, "%s=%s\n", prov.keyEnv, apiKey)
	}
	if prov.keyless || prov.baseURL != initProviders[0].baseURL {
		fmt.Fprintf(&b, "VIGIL_BASE_URL=%s\n", prov.baseURL)
	}
	fmt.Fprintf(&b, "VIGIL_MODEL=%s\n", model)

	if err := os.MkdirAll(filepath.Dir(envPath), 0o755); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	if err := config.WritePrivate(envPath, []byte(b.String())); err != nil {
		return fmt.Errorf("write %s: %w", envPath, err)
	}

	keyStatus := "api_key=[REDACTED]"
	if prov.keyless {
		keyStatus = "keyless local mode"
	}
	_, _ = fmt.Fprintf(out, "\nSaved %s (model=%s, %s)\n", envPath, model, keyStatus)
	_, _ = fmt.Fprintln(out, "Next: run `vigil version` to verify, then `vigil` inside your Docker project.")
	return nil
}

func readLine(r *bufio.Reader) (string, error) {
	line, err := r.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}
