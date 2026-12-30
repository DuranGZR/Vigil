<div align="center">

<h1>vigil</h1>

<p><strong>Live Docker log watchdog &amp; Level 2 read-only AI root-cause detective.</strong></p>
<p>Watches your running Docker Compose containers at <strong>zero token cost</strong>, investigates crashes with <strong>5 read-only tools</strong>, and exports a ready-to-paste <strong>AI Fix Prompt</strong> on one keypress.</p>

<p>
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-09090b?style=flat-square&amp;labelColor=18181b" /></a>
  <img alt="Version: v0.2.0" src="https://img.shields.io/badge/version-v0.2.0-10b981?style=flat-square&amp;labelColor=18181b" />
  <img alt="Go: 1.24+" src="https://img.shields.io/badge/go-1.24+-a1a1aa?style=flat-square&amp;labelColor=18181b" />
  <img alt="Mode: Read-Only" src="https://img.shields.io/badge/tools-read--only-e11d48?style=flat-square&amp;labelColor=18181b" />
  <img alt="Platform: Windows · macOS · Linux" src="https://img.shields.io/badge/platform-win%20%7C%20mac%20%7C%20linux-71717a?style=flat-square&amp;labelColor=18181b" />
</p>

<br />

<img src="docs/assets/cockpit.png" alt="vigil Obsidian Minimal TUI Cockpit" width="940" />

</div>

<br />

## Why vigil?

Scrolling through hundreds of raw `docker compose logs` lines and pasting half a stacktrace into a coding agent wastes minutes on every crash. `vigil` sits quietly beside your editor, spends **0 tokens** while things are healthy, and hands you a complete, redacted, evidence-backed Markdown prompt the moment something breaks.

| Workflow | Raw `docker logs` | `vigil` |
|---|---|---|
| Idle monitoring | Manual terminal scrolling | Live stream · **0 LLM tokens** |
| Repeated crash loops | Walls of duplicate noise | SHA-256 dedup (`×N`), cooldown, circuit breaker, `.vigilignore` |
| Root-cause context | Copy/paste trace, then manually find files & diffs | Automatic 5-step **read-only** investigation (`read_file`, `search_code`, `git_diff`, `docker_logs`, `docker_inspect`) |
| Handoff to Cursor / Claude Code / Codex / Antigravity | Write context by hand | Press **`[y]`** (full bundle) or **`[Y]`** (4-line compact) |
| Secrets & safety | Easy to leak `.env` keys in copy/paste | Automatic `redact.Scrub`, `.env*`/`*.pem`/symlink blocking |
| After closing the terminal | Logs lost | Redacted Markdown reports persisted under `.vigil/history/` |

---

## Visual Tour

<table>
  <tr>
    <td width="50%" align="center">
      <img src="docs/assets/prompt-preview.png" alt="Full AI Fix Prompt Preview" /><br />
      <sub><b><code>[p]</code> Full AI Fix Prompt Preview</b> — word-wrapped Markdown bundle with <code>&gt;&gt;&gt;</code> offending line highlight.</sub>
    </td>
    <td width="50%" align="center">
      <img src="docs/assets/followup.png" alt="Inline Follow-Up Q&A" /><br />
      <sub><b><code>[?]</code> Inline Follow-Up Q&amp;A</b> — ask deeper questions about the selected incident without leaving the cockpit.</sub>
    </td>
  </tr>
  <tr>
    <td colspan="2" align="center">
      <img src="docs/assets/picker.png" alt="Docker Compose Project Picker" width="84%" /><br />
      <sub><b>Compose &amp; Container Picker</b> — groups Docker Compose stacks automatically and isolates state cleanly on every switch.</sub>
    </td>
  </tr>
</table>

---

## Key Features (`v0.2.0`)

- **Zero-Token Live Watchdog** — Connects straight to the Docker Engine SDK, strips ANSI escape clutter, demuxes TTY & 8-byte multiplexed streams, cancels silent streams cleanly via `CloseOnCancel`, and keeps memory flat with a fixed-size ring buffer.
- **Level 2 Read-Only Detective** — Runs a bounded 5-step tool-calling loop with 5 strictly read-only tools: `read_file`, `search_code`, `git_diff`, `docker_logs` (sibling Compose services), and `docker_inspect` (live CPU/RAM/exit/OOM state). Includes Windows Docker Desktop WSL2 mount path translation (`/run/desktop/mnt/host/...`, `/host_mnt/...`, `/mnt/...` → `C:\...`).
- **One-Key AI Fix Prompt Export**
  - **`[y]`** copies the full redacted Markdown bundle (summary, root cause, `>>>` offending line marker, `git diff`, context logs, live count/spike/stats, verification command).
  - **`[Y]`** copies a compact 4-line prompt.
  - **`[p]`** opens the scrollable preview inside the cockpit with clean word-boundary wrapping.
- **Noise Control & Activity Sparklines** — SHA-256 signature deduplication (`×N`), per-signature cooldown (`VIGIL_COOLDOWN_SEC`), per-minute LLM circuit breaker (`VIGIL_MAX_ANALYSES_PER_MIN`), persistent **`.vigilignore`** (`[i]`, supporting `sig:`, `re:`, substring), and 12×10s monochrome Unicode sparklines (`▁▂▃▆█`) with spike detection.
- **Live Resource Telemetry & Ops Comfort** — Continuous CPU/RAM/PIDs polling with OOM early-warning incidents (`>= 90%` WARN, `>= 95%` FATAL), **`/`** live incident filtering, **`[R]`** confirmed container restart, **`[h]`** 5-minute history scan, **`[a]`** manual re-analysis, **`[c]`** session-isolated switching, and **`[m]`** notification mute.
- **Security by Default** — Masks `Bearer`, Basic, JWT, API keys, URL passwords, and PEM blocks before every LLM request, clipboard write, and `.vigil/history/` save. Enforces root-scoped path policy blocking `.env*` (except `.env.example`/`.sample`/`.template`), `*.pem`, `*.key`, SSH keys, credential files, `..` traversal, and symlinks escaping the project root.
- **Persistent Session History** — Saves redacted Markdown diagnosis reports under `<sourceRoot>/.vigil/history/` and lists them via `vigil history --src <path>`.
- **Fail-Open Native Notifications** — Windows WinRT Toast notifications, hidden-window UTF-8 clipboard copying, and working optional terminal bell (`--bell`).
- **Provider-Agnostic LLM** — Defaults to Gemini AI Studio's OpenAI-compatible endpoint (`gemini-2.5-flash`). Switch `VIGIL_BASE_URL` to `http://localhost:11434/v1` to run locally with Ollama (keyless mode supported for `localhost`/`127.0.0.1`), or point to OpenAI / OpenRouter.

---

## Architecture

```text
cmd/vigil/           CLI entrypoint (vigil, list, history, version), .env fallback loader, graceful shutdown
internal/config/     Validated env/flag configuration with Secret redaction wrapper
internal/redact/     Secret/PII scrubber & root-scoped path policy (.env*, keys, traversal, symlinks)
internal/docker/     Official Docker SDK wrapper, compose grouping, WSL2 mount translation, live stream, stats, restart
internal/detect/     ANSI stripping, stacktrace assembler, SHA-256 dedup, cooldown, circuit breaker, .vigilignore, sparkline
internal/tools/      Read-only detective tools (scoped fs, git diff, sibling docker logs, inspect with CPU/RAM)
internal/llm/        Provider-agnostic OpenAI-compatible client (Gemini / Ollama / OpenAI / OpenRouter)
internal/agent/      Level 2 tool-calling investigator loop, follow-up Q&A & Markdown Fix Prompt builders
internal/history/    Redacted Markdown diagnosis persistence under .vigil/history/
internal/notify/     Fail-open Windows WinRT Toast, hidden-window UTF-8 clipboard, terminal bell & mute toggle
internal/tui/        Obsidian Minimal Bubble Tea + Lipgloss cockpit (picker, 2-panel live view, prompt preview, filter)
web/                 Bilingual (EN/TR) Swiss Editorial Blueprint showcase site (GitHub Pages ready)
docs/assets/         Verified TUI screenshots
```

---

## Quickstart

### 1. Build or Install

```sh
# From source
git clone https://github.com/DuranGZR/Vigil
cd Vigil
go build -o bin/vigil.exe ./cmd/vigil   # or: make build

# Or via go install
go install github.com/DuranGZR/Vigil/cmd/vigil@latest
```

### 2. Configure Your LLM Key Once (Global Fallback)

`vigil` loads environment variables without overwriting existing values in this order:
1. Process environment variables
2. `.env` in the current working directory
3. Global fallback: `%APPDATA%\vigil\.env` (Windows) or `~/.vigil/.env`

**Gemini AI Studio (recommended default):**

```env
GEMINI_API_KEY=AIza...
VIGIL_MODEL=gemini-2.5-flash
```

**Local Ollama (100% offline / keyless):**

```env
VIGIL_BASE_URL=http://localhost:11434/v1
VIGIL_MODEL=qwen2.5-coder:3b
```

See [`.env.example`](.env.example) for all configuration options.

### 3. Run

```sh
vigil                        # Open picker and attach to a Compose project or container
vigil -c shop-api --src .    # Attach directly with an explicit host source root
vigil list                   # List running Compose groups and standalone containers
vigil history --src .        # List recent saved reports from .vigil/history/
vigil version                # Print version and active non-secret config
```

---

## Keybindings

| Key | Action |
|---|---|
| `j` / `k` (or arrows) | Move selection / scroll prompt preview |
| `y` / `Y` | Copy full / compact AI Fix Prompt to clipboard |
| `p` | Toggle scrollable full AI Fix Prompt preview |
| `?` | Ask an inline follow-up question about the selected incident |
| `/` | Live filter incidents (`Esc` clears) |
| `i` | Ignore selected signature permanently in `.vigilignore` |
| `h` | Scan the last 5 minutes of logs |
| `a` | Re-analyze selected incident (bypasses cooldown) |
| `R` | Restart container (asks `y/n` confirmation) |
| `c` | Switch container / Compose group |
| `m` | Mute / unmute notifications and bell |
| `q` | Quit |

---

## Quality Gates

```sh
gofmt -l .
go vet ./...
go test -race -count=1 ./...
go build -o bin/vigil.exe ./cmd/vigil
```

## Showcase Site (`web/`)

A standalone, zero-dependency, bilingual (**EN / TR**) scroll-storytelling showcase site lives in [`web/`](web/) and ships with a ready-to-enable GitHub Pages workflow at [`.github/workflows/pages.yml`](.github/workflows/pages.yml).

## License

Released under the [MIT License](LICENSE) · Built by [Duran Gezer](https://durangezer.com).
