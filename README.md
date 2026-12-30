# vigil

A live Docker log watchdog and Level 2 read-only AI root-cause detective with an **Obsidian Minimal** Bubble Tea terminal cockpit.

`vigil` attaches to a running Docker Compose project group or standalone container, streams live logs at zero token cost, detects and deduplicates errors/stacktraces/OOM pressure, investigates root cause with bounded read-only tools (`read_file`, `search_code`, `git_diff`, `docker_logs`, `docker_inspect`), notifies you via the TUI + optional Windows Toast popup / terminal bell, and exports a ready-to-paste **AI Fix Prompt** with one keypress.

## Architecture

```text
cmd/vigil/           CLI entrypoint (vigil, list, history, version), .env loader, graceful shutdown
internal/config/     Env/flag configuration with Secret redaction wrapper
internal/redact/     Secret/PII scrubber & root-scoped path policy (.env*, keys, traversal, symlinks)
internal/docker/     Official Docker SDK wrapper, compose grouping, WSL2 mount translation, live stream, stats, restart
internal/detect/     ANSI stripping, stacktrace assembler, SHA-256 signature dedup, cooldown, circuit breaker, .vigilignore, sparkline
internal/tools/      Read-only detective tools (scoped fs, git diff, sibling docker logs, inspect with CPU/RAM)
internal/llm/        Provider-agnostic OpenAI-compatible client (Gemini / Ollama / OpenAI / OpenRouter)
internal/agent/      Level 2 tool-calling investigator loop, follow-up Q&A & Markdown Fix Prompt builders
internal/history/    Redacted Markdown diagnosis persistence under .vigil/history/
internal/notify/     Fail-open Windows WinRT Toast, hidden-window UTF-8 clipboard, terminal bell & mute toggle
internal/tui/        Obsidian Minimal Bubble Tea + Lipgloss cockpit (picker, 2-panel live view, prompt preview, filter)
```

## Key Features (`v0.2.0`)

- **Zero-Token Live Watchdog:** Streams container logs (`since: now` by default, `[h]` scans the last 5 minutes) with immediate context-cancel cleanup on silent containers, ANSI escape stripping, and a fixed-size ring buffer.
- **Level 2 Read-Only Detective:** Uses bounded 5-step tool-calling to correlate stacktraces with host source code (including Windows Docker Desktop WSL2 mount translation for `/run/desktop/mnt/host/...`, `/host_mnt/...`, and `/mnt/...`), recent `git diff`, sibling compose container logs, and container CPU/RAM/exit/OOM state.
- **One-Key AI Fix Prompt Export:**
  - **`[y]`** copies the full Markdown AI Fix Prompt bundle (offending line marker `>>>`, `git diff`, context logs, live count/spike/stats, guardrails, redacted secrets).
  - **`[Y]`** copies a compact 4-line prompt.
  - **`[p]`** opens the scrollable full prompt preview inside the cockpit with clean word-boundary wrapping.
- **Noise Control & Activity Tracking:** Deduplicates repeated errors with `[xN]`, enforces per-signature cooldown (`VIGIL_COOLDOWN_SEC`) and a per-minute LLM circuit breaker (`VIGIL_MAX_ANALYSES_PER_MIN`), supports **`[i]`** persistent `.vigilignore` rules (`sig:`, `re:`, substring), and renders 12×10s monochrome Unicode sparklines (`▁▂▃▆█`) with spike detection.
- **Live Resource Telemetry & Ops Comfort:** Polls container CPU/RAM/PIDs with OOM early-warning incidents (`>= 90%` WARN, `>= 95%` FATAL), supports **`/`** live incident filtering, **`[R]`** confirmed container restart, **`[?]`** follow-up Q&A, **`[a]`** manual re-analysis, **`[c]`** container switching with session-isolated async state, and **`[m]`** notification mute.
- **Persistent Session History:** Saves redacted Markdown diagnosis reports under `<sourceRoot>/.vigil/history/` and lists them via `vigil history --src <path>`.
- **Security by Default:** Redacts secrets (`Bearer`, Basic, JWT, API keys, URL passwords, PEM blocks) before LLM calls, clipboard export, and history writes; blocks reading `.env*` (except `.env.example`/`.sample`/`.template`), `*.pem`, `*.key`, SSH keys, credential files, `..` traversal, and symlinks escaping the project root or pointing to sensitive files.
- **Provider-Agnostic LLM:** Defaults to Gemini's OpenAI-compatible endpoint (`gemini-2.5-flash`). Switch `VIGIL_BASE_URL` to `http://localhost:11434/v1` to run locally with Ollama (keyless mode supported for `localhost`/`127.0.0.1`).

## CLI Commands & Keybindings

```sh
vigil                        # Open picker and attach to a container or Compose project
vigil -c shop-api --src .    # Attach directly with an explicit host source root
vigil list                   # List running Compose groups and standalone containers
vigil history --src .        # List recent saved reports from .vigil/history/
vigil version                # Print version and active non-secret config
```

| Key | Action |
|---|---|
| `j` / `k` (or arrows) | Move selection / scroll prompt preview |
| `y` / `Y` | Copy full / compact AI Fix Prompt to clipboard |
| `p` | Toggle scrollable full AI Fix Prompt preview |
| `?` | Ask a follow-up question about the selected incident |
| `/` | Live filter incidents (`Esc` clears) |
| `i` | Ignore selected signature in `.vigilignore` |
| `h` | Scan the last 5 minutes of logs |
| `a` | Re-analyze selected incident (bypasses cooldown) |
| `R` | Restart container (asks `y/n` confirmation) |
| `c` | Switch container / Compose group |
| `m` | Mute / unmute notifications and bell |
| `q` | Quit |

## Configuration

`vigil` loads environment variables from the first unset source in this order without overwriting existing env vars:

1. Process environment variables
2. `.env` in the current working directory
3. Global fallback: `%APPDATA%\vigil\.env` (Windows `os.UserConfigDir()`) or `~/.vigil/.env`

Copy `.env.example` to `.env` (gitignored) or to your global config directory. See `.env.example` for all synchronized defaults.

## Quality Gates

```sh
gofmt -l .
go vet ./...
go test -race -count=1 ./...
go build -o bin/vigil.exe ./cmd/vigil
```
