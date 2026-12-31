package main

import (
	"net/url"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSpacemacsBranch(t *testing.T) {
	// Use a real local remote whose default branch is develop.
	remote := t.TempDir()
	git := func(dir string, args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git(remote, "init", "-b", "master")
	git(remote, "-c", "user.name=Test", "-c", "user.email=test@example.invalid",
		"commit", "--allow-empty", "-m", "stable")
	git(remote, "checkout", "-b", "develop")

	path := filepath.ToSlash(remote)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	local := (&url.URL{Scheme: "file", Path: path}).String()
	t.Setenv("GIT_ALLOW_PROTOCOL", "file")
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "url."+local+".insteadOf")
	t.Setenv("GIT_CONFIG_VALUE_0", "https://github.com/syl20bnr/spacemacs")

	for _, test := range []struct{ name, want string }{
		{"spacemacs", "master"},
		{"syl20bnr/spacemacs", "develop"},
	} {
		dir := t.TempDir()
		if err := downloadDistro(dir, test.name); err != nil {
			t.Fatal(err)
		}
		repo := filepath.Join(dir, "spacemacs", ".emacs.d")
		if got := git(repo, "rev-parse", "--abbrev-ref", "HEAD"); got != test.want {
			t.Errorf("%s: got branch %q, want %q", test.name, got, test.want)
		}
	}
}
