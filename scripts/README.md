# Demo and browser checks

Run from the repository root. These development tools are independent of the Go binary and static site. Use Node 22+, Chrome, Go, FFmpeg with libx264, and the Consolas, Georgia and Segoe UI Symbol fonts for the reference rendering. Install the optional packages only in the scripts directory.

```sh
npm install --prefix scripts --no-save --package-lock=false @napi-rs/canvas@0.1.100 playwright
node scripts/demo.cjs
node scripts/web-test.cjs
```

The generator reads the version from `cmd/vigil/main.go` and captures the Go terminal using a simulated provider and clipboard. It replaces the video, GIF, poster, social card and three tour screenshots. No Docker daemon or model key is required. Review the results before committing. Keep chapter times in `web/index.html` and `web/app.js` aligned with the 30 fps timeline in `internal/tui/media_test.go`.

The browser test opens the local site in headless Chrome, blocks remote requests and simulates clipboard success and failure. It checks both languages, desktop and mobile layouts, keyboard navigation, comparison controls, provider tabs and video chapters. Chrome closes in the test cleanup.
