package tools

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DuranGZR/Vigil/internal/redact"
)

func TestGitScope(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "src")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatal(err, string(out))
		}
	}
	run("init", "-q")
	pol, err := redact.NewPolicy(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, staged := range []bool{true, false} {
		for _, file := range []string{"src/ok file.txt", "src/private.key", "outside.txt"} {
			data := "forbidden"
			if strings.Contains(file, "ok") {
				data = "permitted text"
			}
			if !staged {
				data += " changed"
			}
			if err := os.WriteFile(filepath.Join(dir, file), []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
		}
		if staged {
			run("add", "-f", ".")
		}
		out, err := runGitDiff(t.Context(), pol, gitDiffArgs{Staged: staged})
		if err != nil || !strings.Contains(out, "permitted text") || strings.Contains(out, "forbidden") {
			t.Fatal(out, err)
		}
	}
}
