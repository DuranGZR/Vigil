package main

import (
	"bufio"
	"context"
	"fmt"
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

const version = "v1.1.0"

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
			loadDefaultEnvFiles()
			cfg, err := config.Load()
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
	loadDefaultEnvFiles()
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if strings.TrimSpace(flags.model) != "" {
		cfg.Model = strings.TrimSpace(flags.model)
	}
	if strings.TrimSpace(flags.baseURL) != "" {
		cfg.BaseURL = strings.TrimRight(strings.TrimSpace(flags.baseURL), "/")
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
	isLocal := strings.Contains(cfg.BaseURL, "localhost") || strings.Contains(cfg.BaseURL, "127.0.0.1")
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
	return err
}

// loadDefaultEnvFiles loads project-local .env first, then global user config fallbacks
// without overwriting already-set environment variables.
func loadDefaultEnvFiles() {
	loadDotEnv(".env")
	if cfgDir, err := os.UserConfigDir(); err == nil && strings.TrimSpace(cfgDir) != "" {
		loadDotEnv(filepath.Join(cfgDir, "vigil", ".env"))
	}
	if homeDir, err := os.UserHomeDir(); err == nil && strings.TrimSpace(homeDir) != "" {
		loadDotEnv(filepath.Join(homeDir, ".vigil", ".env"))
	}
}

// loadDotEnv reads KEY=VALUE lines from path without overwriting existing environment variables.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		val = strings.Trim(val, `"'`)
		if key == "" {
			continue
		}
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, val)
		}
	}
}
