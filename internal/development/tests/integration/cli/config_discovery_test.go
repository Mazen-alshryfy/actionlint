package cli_test

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigDiscoveryStartsAtEachInput(t *testing.T) {
	configured := commandTestRepo(t)
	if err := os.WriteFile(filepath.Join(configured, ".github", "actionlint.yaml"), []byte("lint: {rules: {correctness: {expression-reference: off}}}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	unconfigured := commandTestRepo(t)
	relativeWorkflow, err := filepath.Rel(unconfigured, filepath.Join(configured, ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name       string
		directory  string
		stdin      string
		args       []string
		wantStatus int
	}{
		{"repository from current directory", configured, "", nil, 0},
		{"repository from subdirectory", filepath.Join(configured, ".github", "workflows"), "", nil, 0},
		{"relative path from subdirectory", filepath.Join(configured, ".github"), "", []string{filepath.Join("workflows", "ci.yml")}, 0},
		{"relative path into another repository", unconfigured, "", []string{relativeWorkflow}, 0},
		{"current repository without configuration", unconfigured, "", []string{filepath.Join(".github", "workflows", "ci.yml")}, 1},
		{"stdin without filename", configured, commandBadWorkflow, []string{"-"}, 1},
		{"stdin with existing filename", configured, commandBadWorkflow, []string{"--stdin-filename", filepath.Join(".github", "workflows", "ci.yml"), "-"}, 0},
		{"stdin with missing filename", configured, commandBadWorkflow, []string{"--stdin-filename", filepath.Join(".github", "workflows", "new.yml"), "-"}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(tc.directory)
			got := testRunCommand(tc.stdin, append([]string{"check", "--json"}, tc.args...)...)
			if got.Status != tc.wantStatus || got.Stderr != "" {
				t.Fatalf("status=%d stdout=%s stderr=%s, want status %d", got.Status, got.Stdout, got.Stderr, tc.wantStatus)
			}
		})
	}
}
