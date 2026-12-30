# Security Policy

`vigil` is designed for observing local development and staging Docker stacks with clear separation between **read-only AI investigation** and **explicit human actions**.

## Trust Boundary: AI vs. Human Actions

| Capability | Triggered by | Mutates Docker / Disk? |
|---|---|---|
| `read_file` (scoped to source root) | AI detective | No (read-only) |
| `search_code` (scoped to source root) | AI detective | No (read-only) |
| `git_diff` (uncommitted diff in source root) | AI detective | No (read-only) |
| `docker_logs` (attached containers only) | AI detective | No (read-only) |
| `docker_inspect` (attached containers only) | AI detective | No (read-only) |
| `[R]` Restart container | Human (`y/n` confirmation) | Yes (disabled by `--read-only`) |
| `[i]` Save ignore signature to `.vigilignore` | Human keypress | Local disk (in-memory only under `--read-only`) |
| Save Markdown report under `.vigil/history/` | Automatic when enabled | Local disk (disabled by `--no-history` or `--read-only`) |

The LLM **never** receives shell access, file-write tools, or container lifecycle tools. It cannot modify your source code or restart containers.

For strict zero-mutation inspection, start `vigil` with:

```sh
vigil --read-only
```

Under `--read-only`, `[R]` container restarts are blocked, `.vigil/history/` reports are never written, and `[i]` ignores stay in memory for the current session without modifying `.vigilignore`.

## Provider and source scope

The remote provider receives selected, scrubbed context. Read-only mode still permits those requests. Provider credentials are bound to the endpoint in their own configuration layer. Remote endpoints require HTTPS, local HTTP is limited to loopback, and the client declines HTTP redirects. When switching targets with c, source, Git access and report persistence stay off unless the user re-enables the displayed root with s. Docker tools remain available.

Git changes are selected relative to the configured directory. Vigil validates changed paths before requesting patch content and omits host mount sources from the Docker inspection tool.

## Docker Engine Access

To stream container logs, inspect state, and collect CPU/RAM metrics, `vigil` connects to your local Docker Engine through the official Docker SDK (`github.com/docker/docker/client`).

- Because Docker socket access carries broad privileges on a host, we recommend using `vigil` on **local development or staging environments** rather than exposing production hosts unnecessarily.
- When attaching to sensitive stacks, pass `--read-only` to guarantee no container restarts or local disk writes occur.

## Secret Redaction & Filesystem Policy

- **Root-scoped filesystem policy (`internal/redact/policy.go`):** `read_file` and `search_code` resolve paths relative to the configured project root, block path traversal (`../`), resolve symlinks (`filepath.EvalSymlinks`) to prevent escaping the root, and deny sensitive files such as `.env*` (allowing `.env.example`/`.sample`/`.template`), `*.pem`, `*.key`, and credential directories.
- **Regex secret scrubbing (`internal/redact/redact.go`):** Log lines, headlines, error blocks, tool outputs, outbound LLM requests, clipboard Fix Prompts, and saved Markdown reports pass through `redact.Scrub()` to mask recognized patterns (Bearer/Basic headers, JWTs, Google/OpenAI/GitHub tokens, URL credentials, PEM blocks, and key-value secrets).
- **Honest caveat:** Regex scrubbing is **defense-in-depth**, not a mathematical guarantee against every custom or unlabeled secret format. If zero external data egress is required, run `vigil` with a local offline model via Ollama (`VIGIL_BASE_URL=http://localhost:11434/v1`).

## Reproducible Releases & Verification

Starting with `v1.0.3`, official release archives and `checksums.txt` are built and published directly by GitHub Actions ([`.github/workflows/release.yml`](.github/workflows/release.yml)) after `gofmt`, `go vet`, and `go test -race -count=1 ./...` pass.

Verify a downloaded Windows archive against `checksums.txt`:

```powershell
Get-FileHash vigil_vX.Y.Z_windows_amd64.zip -Algorithm SHA256
```

You can also inspect and compile the source directly with Go:

```sh
go install github.com/DuranGZR/Vigil/cmd/vigil@latest
```

## Reporting a Vulnerability

Please report security issues privately through GitHub Security Advisories:

https://github.com/DuranGZR/Vigil/security/advisories/new
