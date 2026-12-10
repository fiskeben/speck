package command

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	api "github.com/fiskeben/microdotblog"
)

func readConfig(t *testing.T, path string) (username, token string) {
	t.Helper()
	a := &app{}
	if err := a.loadConfig(); err != nil {
		t.Fatal(err)
	}
	if used := a.config.ConfigFileUsed(); used != path {
		t.Errorf("config loaded from %q, want %q", used, path)
	}
	return a.config.GetString("username"), a.config.GetString("token")
}

// assertPrivate checks that path is readable only by its owner. Windows has
// no Unix permission bits, so the check is skipped there.
func assertPrivate(t *testing.T, path string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		return
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("%s permissions = %o, want 600", path, perm)
	}
}

func TestSetup(t *testing.T) {
	t.Setenv("SPECK_TOKEN", "")
	t.Setenv("SPECK_USERNAME", "")
	home := t.TempDir()

	out, err := runIn(t, &fakeClient{}, home, "me\nsecret-token\n", "setup")
	if err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(home, ".speck.yml")
	if !strings.Contains(out, "Saved to "+path) {
		t.Errorf("output = %q", out)
	}
	assertPrivate(t, path)
	if u, tok := readConfig(t, path); u != "me" || tok != "secret-token" {
		t.Errorf("config = %q/%q", u, tok)
	}
}

func TestSetupRefusesToOverwrite(t *testing.T) {
	t.Setenv("SPECK_TOKEN", "")
	t.Setenv("SPECK_USERNAME", "")
	home := t.TempDir()
	path := filepath.Join(home, ".speck.yaml")
	if err := os.WriteFile(path, []byte("username: old\ntoken: old\n"), 0o644); err != nil { //nolint:gosec // G306: tests that setup tightens permissions
		t.Fatal(err)
	}

	_, err := runIn(t, &fakeClient{}, home, "new\nnew-token\n", "setup")
	if err == nil || !strings.Contains(err.Error(), "--force") {
		t.Fatalf("error = %v, want refusal mentioning --force", err)
	}

	if _, err := runIn(t, &fakeClient{}, home, "new\nnew-token\n", "setup", "--force"); err != nil {
		t.Fatal(err)
	}
	// The existing .yaml file is reused rather than shadowed by a new .yml.
	if _, err := os.Stat(filepath.Join(home, ".speck.yml")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("setup created a second config file")
	}
	assertPrivate(t, path)
	if u, tok := readConfig(t, path); u != "new" || tok != "new-token" {
		t.Errorf("config = %q/%q", u, tok)
	}
}

func TestSetupRejectsBadToken(t *testing.T) {
	home := t.TempDir()

	_, err := runIn(t, &fakeClient{err: api.ErrUnauthorized}, home, "me\nwrong\n", "setup")
	if err == nil || !strings.Contains(err.Error(), "rejected the token") || strings.Contains(err.Error(), "SPECK_TOKEN") {
		t.Fatalf("error = %v, want setup-specific token error", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".speck.yml")); !errors.Is(err, os.ErrNotExist) {
		t.Error("config written despite a bad token")
	}
}

func TestSetupRequiresToken(t *testing.T) {
	_, err := runIn(t, &fakeClient{}, t.TempDir(), "me\n", "setup")
	if err == nil || !strings.Contains(err.Error(), "required") {
		t.Fatalf("error = %v, want missing token error", err)
	}
}

func TestSetupIgnoresBrokenConfig(t *testing.T) {
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, ".speck.yml"), []byte("not: [valid"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := runIn(t, &fakeClient{}, home, "me\ntoken\n", "setup", "--force"); err != nil {
		t.Fatalf("setup with a broken config: %v", err)
	}
}
