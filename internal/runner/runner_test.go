package runner

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/wasilibs/go-hadolint/internal/wasm"
)

func TestEmbeddedVersion(t *testing.T) {
	tag, err := os.ReadFile("../../buildtools/wasm/version.txt")
	if err != nil {
		t.Fatal(err)
	}
	want := "Haskell Dockerfile Linter " + strings.TrimPrefix(strings.TrimSpace(string(tag)), "v")

	var stdout, stderr bytes.Buffer
	code := Run("hadolint", []string{"--version"}, wasm.Hadolint, nil, &stdout, &stderr, t.TempDir())
	if code != 0 || strings.TrimSpace(stdout.String()) != want {
		t.Fatalf("hadolint --version exited %d with stdout %q and stderr %q, want %q", code, stdout.String(), stderr.String(), want)
	}
}
