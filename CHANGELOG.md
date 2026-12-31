# Changelog

## [v1.3.1](https://github.com/DuranGZR/Vigil/releases/tag/v1.3.1)

- **AI follow-ups** get a final answer attempt when the tool budget runs out. Retry a failed question with `?` and scroll through longer answers.
- **Token usage** updates after each model response. Smaller source excerpts and reuse of repeated reads reduce redundant context.
- **Docker Compose** reconnects to services recreated together and separates past incidents from active errors.
- **Terminal** shows local timestamps and analysis duration, distinguishes verification steps from suggested commands, confirms undo and handles Turkish keyboard input for muting.

[Compare v1.3.0 and v1.3.1](https://github.com/DuranGZR/Vigil/compare/v1.3.0...v1.3.1)

## [v1.3.0](https://github.com/DuranGZR/Vigil/releases/tag/v1.3.0)

- Search Docker targets, choose whether to share project context and see incident timing, evidence and model usage in the terminal.
- Cancel a running investigation with `x`, retry with `a` or restore the last removed incident with `U`.
- Recheck container identity before restart, isolate project switches and bind provider credentials to their configured endpoint.
- Limit model requests and log history scans. Keep the previous diagnosis available when a retry is interrupted.
- Try the Docker checkout example, explore the refreshed bilingual site and follow the English or Turkish setup guide.

**Upgrade** · Run `go install github.com/DuranGZR/Vigil/cmd/vigil@v1.3.0` or download the Windows x64 archive. Keep custom provider URLs and keys in the same settings source. Switching targets starts with Docker-only context. Press `s` in the picker to opt back into the displayed source folder.

[Compare v1.2.0 and v1.3.0](https://github.com/DuranGZR/Vigil/compare/v1.2.0...v1.3.0) · [Earlier releases](https://github.com/DuranGZR/Vigil/releases)
