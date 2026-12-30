<div align="center">

<img src="docs/assets/banner.svg" alt="vigil — Stop reading Docker logs. See the root cause." width="100%" />

<br />

<p>
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-09090b?style=flat-square&amp;labelColor=18181b" /></a>
  <img alt="Version: v1.3.0" src="https://img.shields.io/badge/version-v1.3.0-10b981?style=flat-square&amp;labelColor=18181b" />
  <a href="https://github.com/DuranGZR/Vigil/actions/workflows/ci.yml"><img alt="CI" src="https://img.shields.io/github/actions/workflow/status/DuranGZR/Vigil/ci.yml?branch=main&amp;style=flat-square&amp;label=ci&amp;labelColor=18181b" /></a>
  <img alt="Go: 1.26+" src="https://img.shields.io/badge/go-1.26+-a1a1aa?style=flat-square&amp;labelColor=18181b" />
  <img alt="Mode: Read-Only" src="https://img.shields.io/badge/tools-read--only-e11d48?style=flat-square&amp;labelColor=18181b" />
  <img alt="Platform: Windows · macOS · Linux" src="https://img.shields.io/badge/platform-win%20%7C%20mac%20%7C%20linux-71717a?style=flat-square&amp;labelColor=18181b" />
</p>

**Vigil** groups repeated Docker errors, investigates likely causes with read-only tools and puts a fix prompt on your clipboard. Watching logs uses zero model tokens. Analysis and follow-up questions can use your provider’s quota.

[Quickstart](#quickstart) · [Interactive demo](https://durangzr.github.io/Vigil/) · [Docker example](#try-a-real-checkout) · [Providers](#providers-and-cost) · [Security](#security) · [Controls](#keybindings) · [Türkçe](README.tr.md) · [Changelog](CHANGELOG.md)

<img src="docs/assets/demo.gif" alt="vigil groups four checkout errors, identifies a missing promotion guard and copies a fix prompt" width="960" />
<br />
<sub>Vigil TUI with sample data · <b>Container Picker</b> → <b>0 tokens idle</b> → <code>TypeError ×4</code> dedup → read-only root cause → <code>[p]</code> preview → <code>[y]</code> copy AI Fix Prompt.</sub>

</div>

## Quickstart

Start Docker and run these commands from a project folder with a running container. Use Go 1.26+ with its binary directory on your PATH, or extract the [Windows x64 release](https://github.com/DuranGZR/Vigil/releases/tag/v1.3.0) to a directory on your PATH and skip the first command.

```sh
go install github.com/DuranGZR/Vigil/cmd/vigil@v1.3.0
vigil init
vigil
```

Select a Compose project or container and press **Enter**. With no provider configured you can still monitor logs. For AI, choose a provider in the wizard and review [what it receives](#security).

**First incident** · Inspect the highlighted line, press **p** to preview the Markdown, then **y** to copy it. Paste it into Cursor, Claude Code, Codex or another editor and review the proposed patch. Vigil does not apply it.

## Why vigil?

`vigil` sits in a side terminal beside your editor, spends **0 tokens** while containers are healthy, investigates crashes with **5 read-only tools**, and hands you a redacted, ready-to-paste **AI Fix Prompt** on one keypress.

| | Raw `docker logs` | `vigil` |
|---|---|---|
| **Idle cost** | Manual scrolling | Live stream · **0 LLM tokens** |
| **Crash loops** | Walls of duplicate noise | SHA-256 dedup (`×N`), cooldown, circuit breaker, `.vigilignore` |
| **Root cause** | Manually grep files & diffs | Up to 4 tool rounds plus optional synthesis (`read_file`, `search_code`, `git_diff`, `docker_logs`, `docker_inspect`) |
| **Agent handoff** | Write context by hand | Press **`[y]`** (full) or **`[Y]`** (4-line compact) |
| **Safety** | Raw output | `redact.Scrub`, `.env*` / `*.pem` / symlink blocking |
| **After exit** | No diagnosis report | Redacted Markdown saved under `.vigil/history/` |

## Try a real checkout

The [example](examples/shop-api) runs a single Node service without published ports or container networking. It reads the mounted source without modifying it. Docker needs network access for the initial image pull.

```sh
git clone --branch v1.3.0 --depth 1 https://github.com/DuranGZR/Vigil.git
cd Vigil/examples/shop-api
docker compose up -d
vigil -c vigil-shop --src . --read-only
```

A member pays 129. A guest has no promotion, so [line 42](examples/shop-api/src/orders.ts#L42) reads `discount` from an undefined value. Four attempts repeat every minute. Wait for the next cycle or press **h** to scan recent logs. This can trigger AI analysis, even in read-only mode.

To verify a fix, replace `cart.promo.discount` with `(cart.promo?.discount ?? 0)` in your checkout, restart the example with `docker compose restart api` and check `docker compose logs --since 10s api` after a few seconds. Expect 129 and 139. Press **q** to leave Vigil and run `docker compose down` in the example folder.

The walkthrough uses the same failure with simulated services, timings, model output and token counts. Your diagnosis depends on the model and available evidence.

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
<summary>Example fix prompt · excerpt</summary>

```markdown
# Fix Docker Runtime Error (detected by vigil)

- **Service:** `api`
- **Location:** `src/orders.ts:42`
- **Occurrences:** ×4 [SPIKE]

## Root Cause

When a cart has no promotion, cart.promo is undefined. Line 42 reads its discount without a guard.

## Suggested Direction

Subtract (cart.promo?.discount ?? 0). Test both cart types.
```

</details>

## Features

<table>
  <tr>
    <td width="50%" valign="top">
      <strong>0-Token Watchdog</strong><br />
      Direct Docker SDK stream, ANSI stripping, TTY &amp; mux demux, auto-reconnect on Compose rebuild, and 0-token initial tail preview.
    </td>
    <td width="50%" valign="top">
      <strong>Read-Only AI Diagnostic Agent</strong><br />
      Up to four tool rounds and one optional synthesis across host files, <code>git diff</code>, sibling logs, and container state with WSL2 mount translation.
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
      <strong>Model providers and history</strong><br />
      Gemini AI Studio, offline keyless Ollama, OpenAI, or OpenRouter; redacted reports saved under <code>.vigil/history/</code>.
    </td>
  </tr>
</table>

## Providers and cost

Run `vigil init` and select a row below. To configure manually, put the URL, model and key together in one settings file. Replace the model if your account does not offer it.

| Provider | Processing | VIGIL_BASE_URL | VIGIL_MODEL | Prerequisite |
|---|---|---|---|---|
| Gemini | Cloud | Default | `gemini-flash-lite-latest` | [AI Studio](https://aistudio.google.com/apikey) · `GEMINI_API_KEY` |
| Ollama | Local | `http://localhost:11434/v1` | `qwen2.5-coder:3b` | Start Ollama and run `ollama pull qwen2.5-coder:3b` |
| OpenAI | Cloud | `https://api.openai.com/v1` | `gpt-4o-mini` | `VIGIL_API_KEY` with model access |
| OpenRouter | Cloud | `https://openrouter.ai/api/v1` | `anthropic/claude-3.5-sonnet` | `VIGIL_API_KEY` and an available model ID |

Detection is local. Automatic analysis defaults to five incidents per minute and a 60-second cooldown per signature. Each investigation can make multiple requests. Provider pricing and quotas apply. A **+** on the token total means some usage was unreported.

## Security

The provider can receive selected logs, stack traces, source excerpts, Git changes and container metadata. Restrict the source root with `--src`. Redaction can miss secrets. Review exports and reports before sharing. Use local Ollama for local inference.

AI tools cannot edit files, execute shell commands or restart services. **R** requires a human confirmation. **--read-only** blocks restarts, history writes and persistent ignore changes. It still allows model requests. Docker access itself is privileged. See [SECURITY.md](SECURITY.md) for the policy and release verification.

## Keybindings

| Primary | Action | Layout & Utility | Action |
|---|---|---|---|
| `y` / `Y` | Copy full / compact AI Fix Prompt | `Tab` / `S-Tab` | Switch focused pane |
| `p` | Toggle scrollable prompt preview | `←/→` / `Shift+Wheel` | Pan long lines horizontally |
| `?` | Ask inline follow-up question | `z` / double-click title | Zoom single pane (`Esc` restores) |
| `o` | Open `file:line` in editor (`VIGIL_EDITOR` / `cursor` / `code`) | Drag border / `=` | Resize splitters / reset layout |
| `l` | Copy last 50 visible stream logs (redacted) | `End` / `G` | Jump paused `STREAM` back to live |
| `d` / `D` | Remove selected / clear all when unfiltered | `s` | Cycle service filter (`all → svc`) |
| `i` / `u` | Ignore to `.vigilignore` / manage muted rules | `/` | Live text filter (`Esc` clears) |
| `a` / `h` | Re-analyze / scan last 5 minutes | `R` / `c` / `m` | Restart (`y/n`) / switch / mute alerts |
| `x` / `U` | Cancel analysis / undo last removal | `j` / `k` | Scroll down / up |
| `H` / `F1` | Open shortcuts & mouse guide | `q` | Quit cleanly |

## Monitoring and recovery

- In the target picker, press / to search, Enter to finish the search and Enter again to attach. Esc clears the filter. Use s to switch source access. After c, the next target defaults to Docker-only context with no project history or project rules. The model may still receive Docker logs. Check the provider before connecting.
- R requires a visible incident and an exact current container ID. Check the short ID and name before confirming. Rebuilding a container cancels pending confirmation. An obsolete ID cannot be restarted from its old incident.
- Press x to cancel work on an incident. Use a to retry, ? to ask about a completed diagnosis and U to undo the last single dismissal. Interrupted work keeps the previous diagnosis when available.
- The first alert is local. The automatic analysis budget applies separately. Token counts with + are lower bounds and ? indicates unavailable usage. Each analysis has a 90-second deadline, up to ten tool calls and a 128 KiB message budget per request. Follow-ups use the latest ten previous messages and up to eight calls.
- h scans up to 200 lines per container from the last five minutes and can trigger AI analysis. The most recent 32,768 timestamped line fingerprints suppress overlap. Identical lines on the same stream with exactly the same timestamp are indistinguishable. Older entries can be counted again after eviction.
- The session keeps up to 500 incidents, evicting the oldest unselected idle record first. The live log buffer is separate. Sanitized detection lines are capped at 16 KiB. A log snapshot over 8 MiB per container returns an error. Use a terminal of at least 70×20.

## Configuration

`vigil` reads environment variables in order without overwriting existing values: **process environment** → **project .env under --src (default current directory)** → **OS user config directory / vigil / .env** → **~/.vigil/.env**. CLI overrides win. The init wizard updates provider settings in the OS user config directory and preserves unrelated settings.

For a custom provider, set VIGIL_BASE_URL and VIGIL_API_KEY in the same environment or settings file. A URL override never borrows a key belonging to another endpoint. GEMINI_API_KEY is restricted to the default Gemini endpoint. Use HTTPS for remote endpoints. Plain HTTP is available on localhost or a loopback IP. Set VIGIL_EDITOR in your process environment.

See [`.env.example`](.env.example) for all options.

```sh
vigil                        # Open picker and attach to a Compose project or container
vigil -c shop-api --src .    # Attach directly with an explicit host source root
vigil --read-only            # Disable restarts, history and persistent ignores
vigil list                   # List running Compose groups and standalone containers
vigil history --src .        # List recent saved reports from .vigil/history/
vigil version                # Print version and active non-secret config
```

### How source context (`--src`) works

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
| `--read-only` | `false` | Disable restarts, history writes and persistent ignores |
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
| `VIGIL_MAX_ANALYSES_PER_MIN` | `5` | Automatic analyses per minute. One analysis can issue several requests |
| `VIGIL_RING_BUFFER_SIZE` | `500` | Number of recent log lines kept in memory |
| `VIGIL_TOAST_ENABLED` | `true` | Enable native desktop toast notifications |
| `VIGIL_BELL_ENABLED` | `false` | Enable terminal bell on new errors |
| `VIGIL_HISTORY_ENABLED` | `true` | Save redacted Markdown diagnosis reports under `.vigil/history/` |


#### `.vigilignore` Rules

One rule per line in `<project>/.vigilignore` (`#` lines are comments):

```text
# Exact error signature, also added by [i]
sig:9f4a21c8b7e103d2
# Case-insensitive regex against the headline
re:ECONNRESET.*health
# Case-insensitive substring in headline or raw block
deprecated warning
```

</details>

## Troubleshooting

| Symptom | Check |
|---|---|
| Command not found | Add the directory from `go env GOPATH` followed by `/bin` to PATH, or check `go env GOBIN` if set. |
| Empty picker or Docker error | Run `docker ps` and `vigil list` from the same shell. Check the Docker daemon and socket permissions. |
| Logs without AI results | Check `vigil version`, run `vigil init` and verify the endpoint, model access and quota. Press **a** to retry. |
| Local model unavailable | Check `ollama list`, the local server and the exact model name. |
| Missing code context | Check the displayed root and use **s** in the picker or restart with `--src /path/to/project`. |
| No saved reports | Check the selected source, write permissions, `--no-history` and `--read-only`. |

## Architecture

```mermaid
flowchart LR
    D["Docker Engine SDK"] --> W["Watchdog (0 tokens)"]
    W --> A["Detect, Dedup & Sparkline"]
    A --> S["Scrub selected context"]
    S --> I["Read-only AI tools"]
    A --> L["Local alert"]
    I --> O["Review diagnosis · copy prompt · optional report"]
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
internal/tui/        Obsidian Minimal Bubble Tea + Lipgloss cockpit (picker, 3-pane live view, prompt preview, filter)
web/                 Bilingual (EN/TR) Swiss Editorial Blueprint showcase site (GitHub Pages ready)
docs/assets/         Custom SVG banner, sample TUI demo GIF, and verified screenshots
```

</details>

## Development

Build from the repository root. Use a C compiler for race tests. The Docker integration test also needs Compose and a local `alpine:latest` image.

```sh
go build -o bin/vigil ./cmd/vigil
gofmt -l .
go vet ./...
go test -race -count=1 ./...
VIGIL_COMPOSE_TEST=1 go test -count=1 ./internal/tui -run TestLiveCompose
```

For the bilingual [site](web), see the [demo generator and browser checks](scripts/README.md). For contributions, include reproduction steps, a focused regression test and the commands you ran. Remove credentials and private logs from examples. Report sensitive issues via [the security policy](SECURITY.md).

## License

Released under the [MIT License](LICENSE) · Built by [Duran Gezer](https://durangezer.com).
