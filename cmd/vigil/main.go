package main

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/DuranGZR/Vigil/internal/config"
	"github.com/DuranGZR/Vigil/internal/docker"
	"github.com/DuranGZR/Vigil/internal/history"
	"github.com/DuranGZR/Vigil/internal/llm"
	"github.com/DuranGZR/Vigil/internal/notify"
	"github.com/DuranGZR/Vigil/internal/tui"
)

const version = "v1.3.0"

type cliFlags struct {
	sourceRoot string
	container  string
	model      string
	baseURL    string
	noToast    bool
	bell       bool
	noHistory  bool
	readOnly   bool
}

func main() {
	if err := newRootCmd().Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "vigil: %v\n", err)
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	var flags cliFlags

	root := &cobra.Command{
		Use:   "vigil",
		Short: "Live Docker log watchdog and AI root-cause detective cockpit",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runCockpit(flags)
		},
		SilenceUsage: true,
	}

	root.PersistentFlags().StringVar(&flags.sourceRoot, "src", "", "Host project root for code context, search_code, and git_diff")
	root.Flags().StringVarP(&flags.container, "container", "c", "", "Attach directly to a container or Compose project name")
	root.Flags().StringVar(&flags.model, "model", "", "Override LLM model (e.g. gemini-flash-lite-latest, gemini-3-flash-preview, qwen2.5-coder:3b)")
	root.Flags().StringVar(&flags.baseURL, "base-url", "", "Override OpenAI-compatible LLM base URL")
	root.Flags().BoolVar(&flags.noToast, "no-toast", false, "Disable native desktop toast notifications")
	root.Flags().BoolVar(&flags.bell, "bell", false, "Enable terminal bell on new errors")
	root.Flags().BoolVar(&flags.noHistory, "no-history", false, "Disable saving Markdown diagnosis reports under .vigil/history")
	root.Flags().BoolVar(&flags.readOnly, "read-only", false, "Strict read-only mode: disable container restart ([R]) and local file writes")

	root.AddCommand(&cobra.Command{
		Use:   "init",
		Short: "Interactive setup wizard to configure your global vigil .env",
		RunE: func(cmd *cobra.Command, args []string) error {
			envPath, err := defaultGlobalEnvPath()
			if err != nil {
				return err
			}
			return runInitWizard(os.Stdin, os.Stdout, envPath)
		},
	})

	root.AddCommand(&cobra.Command{
		Use:   "history",
		Short: "List recent Markdown diagnosis reports saved in .vigil/history",
		RunE: func(cmd *cobra.Command, args []string) error {
			src := strings.TrimSpace(flags.sourceRoot)
			if src == "" {
				if cwd, err := os.Getwd(); err == nil {
					src = cwd
				}
			}
			recs, err := history.NewStore(src).ListRecent(20)
			if err != nil {
				return err
			}
			if len(recs) == 0 {
				fmt.Println("No saved reports found in .vigil/history.")
				return nil
			}
			for _, r := range recs {
				fmt.Printf("%s  [%-5s]  %-14s  %s\n", r.ModTime.Format("2006-01-02 15:04"), r.Severity, r.Service, r.Summary)
			}
			return nil
		},
	})

	root.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print vigil version and active non-secret config",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := resolveConfig(flags)
			if err != nil {
				return err
			}
			keyState := "unset"
			if cfg.APIKey.IsSet() {
				keyState = cfg.APIKey.String()
			}
			fmt.Printf("vigil %s (model=%s, base_url=%s, api_key=%s)\n", version, cfg.Model, cfg.BaseURL, keyState)
			return nil
		},
	})

	root.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List running Docker Compose groups and standalone containers",
		RunE: func(cmd *cobra.Command, args []string) error {
			cli, err := docker.NewClient()
			if err != nil {
				return err
			}
			defer func() { _ = cli.Close() }()

			targets, err := cli.ListTargets(cmd.Context())
			if err != nil {
				return err
			}
			if len(targets) == 0 {
				fmt.Println("No running Docker containers found.")
				return nil
			}
			for _, t := range targets {
				fmt.Printf("[%s] %s (%d container(s))\n", t.Kind, t.Name, len(t.Containers))
				for _, c := range t.Containers {
					svc := c.ComposeService
					if svc == "" {
						svc = c.Name
					}
					fmt.Printf("  - %s (%s) %s\n", svc, c.ShortID, c.Image)
				}
			}
			return nil
		},
	})

	return root
}

func runCockpit(flags cliFlags) error {
	cfg, err := resolveConfig(flags)
	if err != nil {
		return err
	}
	if flags.noToast {
		cfg.ToastEnabled = false
	}
	if flags.bell {
		cfg.BellEnabled = true
	}
	if flags.noHistory || flags.readOnly {
		cfg.HistoryEnabled = false
	}

	sourceRoot := strings.TrimSpace(flags.sourceRoot)
	if sourceRoot == "" {
		if cwd, err := os.Getwd(); err == nil {
			sourceRoot = cwd
		}
	}

	dockerCli, err := docker.NewClient()
	if err != nil {
		return err
	}
	defer func() { _ = dockerCli.Close() }()

	// Allow keyless mode when pointing at a local endpoint (e.g. Ollama on localhost).
	var provider llm.Provider
	endpoint, _ := url.Parse(cfg.BaseURL)
	isLocal := localHost(endpoint.Hostname())
	if cfg.APIKey.IsSet() || isLocal {
		provider = llm.NewOpenAICompatClient(cfg.BaseURL, cfg.APIKey, nil)
	}

	notifier := notify.NewDispatcher(cfg.ToastEnabled, cfg.BellEnabled, nil)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	model := tui.NewAppModel(ctx, tui.Options{
		Config:        cfg,
		Docker:        dockerCli,
		Provider:      provider,
		Notifier:      notifier,
		Clipboard:     notify.NewSystemClipboard(),
		SourceRoot:    sourceRoot,
		InitialTarget: flags.container,
		ReadOnly:      flags.readOnly,
	})

	prog := tea.NewProgram(model, tea.WithAltScreen(), tea.WithMouseCellMotion())
	_, err = prog.Run()
	if saveErr := model.WaitForHistory(); saveErr != nil && err == nil {
		return saveErr
	}
	return err
}

func localHost(host string) bool {
	return strings.EqualFold(host, "localhost") || net.ParseIP(host).IsLoopback()
}

type settings map[string]string

func readSettings(path string) (settings, error) {
	out := settings{}
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		k, v, ok := strings.Cut(sc.Text(), "=")
		k = strings.TrimSpace(k)
		if ok && (strings.HasPrefix(k, "VIGIL_") || k == "GEMINI_API_KEY") {
			out[k] = strings.Trim(strings.TrimSpace(v), "'\"")
		}
	}
	return out, sc.Err()
}

func resolveConfig(flags cliFlags) (config.Config, error) {
	env := settings{}
	for _, entry := range os.Environ() {
		k, v, _ := strings.Cut(entry, "=")
		env[k] = v
	}
	paths := []string{filepath.Join(flags.sourceRoot, ".env")}
	if dir, err := os.UserConfigDir(); err == nil {
		paths = append(paths, filepath.Join(dir, "vigil", ".env"))
	}
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".vigil", ".env"))
	}
	layers := []settings{env}
	for _, path := range paths {
		v, err := readSettings(path)
		if err != nil {
			return config.Config{}, fmt.Errorf("read %s: %w", path, err)
		}
		layers = append(layers, v)
	}
	return mergeSettings(flags, layers...)
}

func mergeSettings(flags cliFlags, layers ...settings) (config.Config, error) {
	merged := settings{}
	for _, layer := range layers {
		for k, v := range layer {
			if _, ok := merged[k]; !ok {
				merged[k] = v
			}
		}
	}
	if flags.baseURL != "" {
		merged["VIGIL_BASE_URL"] = flags.baseURL
	}
	if flags.model != "" {
		merged["VIGIL_MODEL"] = flags.model
	}
	delete(merged, "VIGIL_API_KEY")
	delete(merged, "GEMINI_API_KEY")
	cfg, err := config.LoadFromEnv(func(k string) (string, bool) { v, ok := merged[k]; return v, ok })
	if err != nil {
		return cfg, err
	}
	u, err := url.Parse(cfg.BaseURL)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "https" && !(u.Scheme == "http" && localHost(u.Hostname()))) {
		return cfg, fmt.Errorf("expected HTTPS provider URL or local HTTP endpoint without credentials, query or fragment")
	}
	// A key is bound to the endpoint declared in its own settings layer.
	for i, layer := range layers {
		base := strings.TrimRight(strings.TrimSpace(layer["VIGIL_BASE_URL"]), "/")
		if base == "" {
			base = config.DefaultBaseURL
		}
		if base != cfg.BaseURL {
			continue
		}
		key, exists := layer["VIGIL_API_KEY"]
		if strings.TrimSpace(key) == "" && base == config.DefaultBaseURL {
			key, exists = layer["GEMINI_API_KEY"]
		}
		if exists && strings.TrimSpace(key) != "" {
			cfg.APIKey = config.NewSecret(strings.TrimSpace(key))
			cfg.KeySource = "global"
			if i == 0 {
				cfg.KeySource = "environment"
			} else if i == 1 {
				cfg.KeySource = "project"
			}
			break
		}
	}
	return cfg, nil
}
