<div align="center">

<img src="docs/assets/banner.svg" alt="vigil — Stop reading Docker logs. See the root cause." width="100%" />

<br />

<p>
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-09090b?style=flat-square&amp;labelColor=18181b" /></a>
  <img alt="Version: v1.2.0" src="https://img.shields.io/badge/version-v1.2.0-10b981?style=flat-square&amp;labelColor=18181b" />
  <a href="https://github.com/DuranGZR/Vigil/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/DuranGZR/Vigil/ci.yml?branch=main&amp;style=flat-square&amp;label=ci&amp;labelColor=18181b" /></a>
  <img alt="Go: 1.26+" src="https://img.shields.io/badge/go-1.26+-a1a1aa?style=flat-square&amp;labelColor=18181b" />
  <img alt="Mode: Read-Only" src="https://img.shields.io/badge/tools-read--only-e11d48?style=flat-square&amp;labelColor=18181b" />
  <img alt="Platform: Windows · macOS · Linux" src="https://img.shields.io/badge/platform-win%20%7C%20mac%20%7C%20linux-71717a?style=flat-square&amp;labelColor=18181b" />
</p>

<p>
  <a href="https://durangzr.github.io/Vigil/">Showcase</a> ·
  <a href="#visual-tour">Tour</a> ·
  <a href="#features">Features</a> ·
  <a href="#architecture">Architecture</a> ·
  <a href="#quickstart">Quickstart</a> ·
  <a href="#security">Security</a> ·
  <a href="#keybindings">Keybindings</a>
</p>

<br />

<img src="docs/assets/demo.gif" alt="vigil live Docker log watchdog &amp; read-only AI detective demo" width="960" />
<br />
<sub>Live TUI capture: <b>Container Picker</b> → <b>0 tokens idle</b> → <code>TypeError ×4</code> dedup → read-only root cause → <code>[p]</code> preview → <code>[y]</code> copy AI Fix Prompt.</sub>

</div>

<br />

## Why vigil?

`vigil` sits in a side terminal beside your editor, spends **0 tokens** while containers are healthy, investigates crashes with **5 read-only tools**, and hands you a redacted, ready-to-paste **AI Fix Prompt** on one keypress.

| | Raw `docker logs` | `vigil` |
|---|---|---|
| **Idle cost** | Manual scrolling | Live stream · **0 LLM tokens** |
| **Crash loops** | Walls of duplicate noise | SHA-256 dedup (`×N`), cooldown, circuit breaker, `.vigilignore` |
| **Root cause** | Manually grep files & diffs | 5-step read-only loop (`read_file`, `search_code`, `git_diff`, `docker_logs`, `docker_inspect`) |
| **Agent handoff** | Write context by hand | Press **`[y]`** (full) or **`[Y]`** (4-line compact) |
| **Safety** | Easy to leak `.env` keys | `redact.Scrub`, `.env*` / `*.pem` / symlink blocking |
| **After exit** | Context lost | Redacted Markdown saved under `.vigil/history/` |

---

## Visual Tour

<table>
  <tr>
    <td width="50%" align="center">
      <img src="docs/assets/prompt-preview.png" alt="Full AI Fix Prompt Preview" /><br />
      <sub><b><code>[p]</code> Full AI Fix Prompt Preview</b> — word-wrapped Markdown with <code>&gt;&gt;&gt;</code> offending line highlight.</sub>
    </td>
    <td width="50%" align="center">
      <img src="docs/assets/followup.png" alt="Inline Follow-Up Q&A" /><br />
      <sub><b><code>[?]</code> Inline Follow-Up Q&amp;A</b> — ask deeper questions without leaving the cockpit.</sub>
    </td>
  </tr>
  <tr>
    <td colspan="2" align="center">
      <img src="docs/assets/picker.png" alt="Docker Compose Project Picker" width="84%" /><br />
      <sub><b>Compose &amp; Container Picker</b> — auto-groups Compose stacks with session-isolated switching.</sub>
    </td>
  </tr>
</table>

<details>
<summary><strong>Preview a real <code>[y]</code> AI Fix Prompt output</strong></summary>

```markdown
# Fix Docker Runtime Error (detected by vigil)

- **Service:** `api`
- **Severity:** `ERROR`
- **Occurrences:** ×4 [SPIKE]
- **Location:** `src/orders.ts:42`
- **Related files:** `src/routes/checkout.ts:19`

## Root Cause
checkoutHandler() passes req.body.cart straight to calculateTotal() after a recent
refactor in git_diff removed the empty-cart guard.

## Code Context (src/orders.ts)
  41 | const shipping = subtotal > 500 ? 0 : 39
>>> 42 | const finalTotal = subtotal + shipping - cart.promo.discount
  43 | return Math.max(0, finalTotal)

## Fix & Verification Instructions
1. Guard optional promo access with `cart.promo?.discount ?? 0`.
2. Return HTTP 400 for missing cart in `src/routes/checkout.ts:19`.
3. Run: `npm test -- orders.spec.ts`
```

</details>

---

## Features

<table>
  <tr>
    <td width="50%" valign="top">
      <strong>0-Token Watchdog</strong><br />
      Direct Docker SDK stream, ANSI stripping, TTY &amp; mux demux, instant <code>CloseOnCancel</code>, auto-reconnect on Compose rebuild, and 0-token initial tail preview.
    </td>
    <td width="50%" valign="top">
      <strong>Read-Only AI Diagnostic Agent</strong><br />
      Bounded 5-step tool calling across host files, <code>git diff</code>, sibling logs, and container state with WSL2 mount translation.
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <strong>Storm Protection &amp; Sparklines</strong><br />
      SHA-256 dedup (<code>×N</code>), cooldown, 5/min circuit breaker, persistent <code>.vigilignore</code>, and 12×10s sparklines (<code>▁▂▃▆█</code>).
    </td>
    <td width="50%" valign="top">
      <strong>Live Telemetry &amp; Ops</strong><br />
      CPU/RAM/PIDs polling with 90% / 95% OOM early alerts, <code>/</code> live filter, <code>[R]</code> confirmed restart, <code>[h]</code> 5m scan.
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <strong>Security by Default</strong><br />
      Masks API keys, JWTs, Bearer tokens, URL passwords &amp; PEM blocks; blocks <code>.env*</code>, keys, <code>..</code> traversal &amp; symlinks.
    </td>
    <td width="50%" valign="top">
      <strong>Any LLM · Persistent History</strong><br />
      Gemini AI Studio, offline keyless Ollama, OpenAI, or OpenRouter; redacted reports saved under <code>.vigil/history/</code>.
    </td>
  </tr>
</table>

---

## Architecture

```mermaid
flowchart LR
    D["Docker Engine SDK"] --> W["Watchdog (0 tokens)"]
    W --> A["Detect, Dedup & Sparkline"]
    A --> I["Read-Only AI Agent (5 Tools)"]
    I --> R["Secret Redaction & Policy"]
    R --> O["[y] Fix Prompt · Toast · .vigil/history"]
```

<details>
<summary><strong>Repository layout</strong></summary>

```text
cmd/vigil/           CLI entrypoint (vigil, list, history, version), .env fallback loader, graceful shutdown
internal/config/     Validated env/flag configuration with Secret redaction wrapper
internal/redact/     Secret scrubber & root-scoped path policy (.env*, keys, traversal, symlinks)
internal/docker/     Official Docker SDK wrapper, compose grouping, WSL2 mount translation, stream, stats, restart
internal/detect/     ANSI stripping, stacktrace assembler, SHA-256 dedup, cooldown, circuit breaker, .vigilignore, sparkline
internal/tools/      Read-only detective tools (scoped fs, git diff, sibling docker logs, inspect with CPU/RAM)
internal/llm/        Provider-agnostic OpenAI-compatible client (Gemini / Ollama / OpenAI / OpenRouter)
internal/agent/      Read-only tool-calling AI agent loop, follow-up Q&A & Markdown Fix Prompt builders
internal/history/    Redacted Markdown diagnosis persistence under .vigil/history/
internal/notify/     Fail-open Windows WinRT Toast, hidden-window UTF-8 clipboard, terminal bell & mute toggle
internal/tui/        Obsidian Minimal Bubble Tea + Lipgloss cockpit (picker, 2-panel live view, prompt preview, filter)
web/                 Bilingual (EN/TR) Swiss Editorial Blueprint showcase site (GitHub Pages ready)
docs/assets/         Custom SVG banner, live TUI demo GIF, and verified screenshots
```

</details>

---

## Quickstart

### 1. Install

```sh
# Go install
go install github.com/DuranGZR/Vigil/cmd/vigil@latest

# Or build from source
git clone https://github.com/DuranGZR/Vigil
cd Vigil
go build -o bin/vigil.exe ./cmd/vigil   # or: make build
```

Don't have Go installed? Download the pre-built Windows binary (`vigil_vX.Y.Z_windows_amd64.zip` + `checksums.txt`) from [GitHub Releases](https://github.com/DuranGZR/Vigil/releases/latest).

### 2. Set your key once

Run the interactive wizard — or edit `.env` manually:

```sh
vigil init
```

`vigil` reads environment variables in order without overwriting existing values: **process env** → **`.env`** → **`%APPDATA%\vigil\.env`** (Windows) or **`~/.vigil/.env`**.

**Gemini AI Studio (default):** Get a free key at [Google AI Studio (`aistudio.google.com/apikey`)](https://aistudio.google.com/apikey) — or skip keys altogether with local Ollama. For daily always-on watching, **`gemini-flash-lite-latest`** is recommended (fast, compact token usage, generous free-tier quota); pass `--model gemini-3-flash-preview` when you want heavier reasoning.

```env
GEMINI_API_KEY=AIza...
VIGIL_MODEL=gemini-flash-lite-latest
```

**Local Ollama (keyless / offline):**

```env
VIGIL_BASE_URL=http://localhost:11434/v1
VIGIL_MODEL=qwen2.5-coder:3b
```

See [`.env.example`](.env.example) for all options.

### 3. Run

```sh
vigil                        # Open picker and attach to a Compose project or container
vigil -c shop-api --src .    # Attach directly with an explicit host source root
vigil --read-only            # Strict mode: disable [R] restart & local disk writes
vigil list                   # List running Compose groups and standalone containers
vigil history --src .        # List recent saved reports from .vigil/history/
vigil version                # Print version and active non-secret config
```

#### How source context (`--src`) works

- **Inside your project folder (`cd my-app && vigil`):** `vigil` automatically uses the current directory as the project root — enabling `read_file`, `search_code`, `git_diff`, `.vigilignore`, and `.vigil/history/`.
- **From any other directory (`vigil --src /path/to/my-app`):** works identically without `cd`-ing into the project.
- **Without matching source files:** Docker log streaming, deduplication, `docker_logs`, `docker_inspect`, CPU/RAM/OOM alerts, and notifications still work — diagnosis relies on container logs and state only.

<details>
<summary><strong>CLI flags, environment variables &amp; <code>.vigilignore</code> syntax</strong></summary>

#### CLI Flags

| Flag | Default | Description |
|---|---|---|
| `--src <path>` | current dir | Host project root for `read_file`, `search_code`, `git_diff`, `.vigilignore`, and `.vigil/history/` |
| `-c, --container <name>` | picker | Attach directly to a container or Compose project name |
| `--model <name>` | `gemini-flash-lite-latest` | Override LLM model (e.g. `gemini-flash-lite-latest`, `gemini-3-flash-preview`, `qwen2.5-coder:3b`) |
| `--base-url <url>` | Gemini endpoint | Override OpenAI-compatible LLM base URL |
| `--read-only` | `false` | Strict mode: disable `[R]` container restarts and all local disk writes |
| `--no-toast` | `false` | Disable native desktop toast notifications |
| `--bell` | `false` | Enable terminal bell on new errors |
| `--no-history` | `false` | Disable saving Markdown reports under `.vigil/history/` |

#### Environment Variables

| Variable | Default | Description |
|---|---|---|
| `VIGIL_API_KEY` | unset | LLM API key (falls back to `GEMINI_API_KEY` if unset) |
| `VIGIL_BASE_URL` | `https://generativelanguage.googleapis.com/v1beta/openai` | OpenAI-compatible endpoint (`http://localhost:11434/v1` for local Ollama) |
| `VIGIL_MODEL` | `gemini-flash-lite-latest` | Model name sent to the provider |
| `VIGIL_COOLDOWN_SEC` | `60` | Per-signature deduplication cooldown in seconds |
| `VIGIL_MAX_ANALYSES_PER_MIN` | `5` | Circuit breaker capping LLM diagnosis calls per minute |
| `VIGIL_RING_BUFFER_SIZE` | `500` | Number of recent log lines kept in memory |
| `VIGIL_TOAST_ENABLED` | `true` | Enable native desktop toast notifications |
| `VIGIL_BELL_ENABLED` | `false` | Enable terminal bell on new errors |
| `VIGIL_HISTORY_ENABLED` | `true` | Save redacted Markdown diagnosis reports under `.vigil/history/` |
| `VIGIL_LOG_LEVEL` | `info` | Structured log level (`debug`, `info`, `warn`, `error`) |

#### `.vigilignore` Rules

One rule per line in `<project>/.vigilignore` (`#` lines are comments):

```text
sig:9f4a21c8b7e103d2     # Exact error signature hash (added automatically by [i])
re:ECONNRESET.*health    # Case-insensitive regex matched against error headline
deprecated warning       # Case-insensitive substring matched against headline or raw block
```

</details>

<details>
<summary><strong>FAQ: Code vs. infra errors, safety &amp; offline mode</strong></summary>

- **What if the crash isn't in my source code (Postgres, Redis, OOM, network, missing env)?**
  The agent inspects sibling `docker_logs` and `docker_inspect` (exit codes, `OOMKilled`, env keys, CPU/RAM/PIDs) alongside 90% / 95% OOM early alerts — no stack trace or host source match is required.
- **Does `vigil` edit my code or restart containers automatically?**
  No. The AI only receives 5 strictly read-only tools (`read_file`, `search_code`, `git_diff`, `docker_logs`, `docker_inspect`). `[R]` container restarts require explicit human `y/n` confirmation, and `--read-only` disables restarts and all local disk writes.
- **Do I need a separate API key per project?**
  No. Save your key once in `%APPDATA%\vigil\.env` (Windows) or `~/.vigil/.env` (macOS/Linux) and it works from every project folder.
- **Can I run completely offline with zero external data egress?**
  Yes. Set `VIGIL_BASE_URL=http://localhost:11434/v1` and `VIGIL_MODEL=qwen2.5-coder:3b` to run against local Ollama with no API key required.

</details>

---

## Keybindings

| Primary | Action | Layout & Utility | Action |
|---|---|---|---|
| `y` / `Y` | Copy full / compact AI Fix Prompt | `Tab` / `S-Tab` | Switch focused pane |
| `p` | Toggle scrollable prompt preview | `←/→` / `Shift+Wheel` | Pan long lines horizontally |
| `?` | Ask inline follow-up question | `z` / double-click title | Zoom single pane (`Esc` restores) |
| `o` | Open `file:line` in editor (`VIGIL_EDITOR` / `cursor` / `code`) | Drag border / `=` | Resize splitters / reset layout |
| `l` | Copy last 50 visible stream logs (redacted) | `End` / `G` | Jump paused `STREAM` back to live |
| `d` / `D` | Resolve selected / clear all incidents | `s` | Cycle service filter (`all → svc`) |
| `i` / `u` | Ignore to `.vigilignore` / manage muted rules | `/` | Live text filter (`Esc` clears) |
| `a` / `h` | Re-analyze / scan last 5 minutes | `R` / `c` / `m` | Restart (`y/n`) / switch / mute alerts |
| `H` / `F1` | Open shortcuts & mouse guide | `q` | Quit cleanly |

---

## Security

- **Read-only AI tools:** The LLM only receives 5 strictly read-only tools (`read_file`, `search_code`, `git_diff`, `docker_logs`, `docker_inspect`) — zero shell, write, or container lifecycle access.
- **Explicit human actions:** Container restart (`[R]`) is strictly human-triggered with `y/n` confirmation. Pass **`--read-only`** to disable `[R]` restarts and all local file writes (`.vigil/history/` and `.vigilignore`).
- **Defense-in-depth redaction:** Secrets are scrubbed at ingest, outbound LLM calls, clipboard export, and history writes; `.env*`, `*.pem`, `*.key`, traversal (`../`), and symlink escapes are blocked. For zero external egress, use local keyless Ollama.
- **Reproducible releases:** Tagged builds and `checksums.txt` are generated publicly by [`.github/workflows/release.yml`](.github/workflows/release.yml).

See [`SECURITY.md`](SECURITY.md) for the full threat model and vulnerability reporting instructions.

---

## Quality Gates

```sh
gofmt -l .
go vet ./...
go test -race -count=1 ./...
go build -o bin/vigil.exe ./cmd/vigil
```

## Showcase Site

A standalone, zero-dependency, bilingual (**EN / TR**) scroll-storytelling showcase site lives in [`web/`](web/) and ships with a ready-to-enable GitHub Pages workflow at [`.github/workflows/pages.yml`](.github/workflows/pages.yml).

## License

Released under the [MIT License](LICENSE) · Built by [Duran Gezer](https://durangezer.com).
