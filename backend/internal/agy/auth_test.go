package agy

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Rogue324/AntigravityOnFnOs/backend/internal/config"
)

func newTestManager(t *testing.T) (*Manager, string) {
	t.Helper()
	tmp := t.TempDir()
	paths := config.Paths{
		DataDir:      tmp,
		HomeDir:      filepath.Join(tmp, "home"),
		BinDir:       filepath.Join(tmp, "bin"),
		ConfigFile:   filepath.Join(tmp, "config.json"),
		SessionsFile: filepath.Join(tmp, "sessions.json"),
	}
	store, err := config.NewStore(paths)
	if err != nil {
		t.Fatalf("config.NewStore failed: %v", err)
	}
	return NewManager(store), store.Paths().HomeDir
}

func TestBuildEnvForcesFileTokenStorage(t *testing.T) {
	mgr, _ := newTestManager(t)
	env := mgr.BuildEnv()
	foundCLI := false
	foundACP := false
	for _, kv := range env {
		if kv == "AGY_CLI_FORCE_FILE_TOKEN_STORAGE=1" {
			foundCLI = true
		}
		if kv == "AGY_ACP_FORCE_FILE_STORAGE=1" {
			foundACP = true
		}
	}
	if !foundCLI || !foundACP {
		t.Fatalf("expected file token storage env vars to be set (cli=%v, acp=%v)", foundCLI, foundACP)
	}
}

func TestHasCredentialFilesIgnoresNonTokenFiles(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", "")

	mgr, homeDir := newTestManager(t)
	cliDir := filepath.Join(homeDir, ".gemini", "antigravity-cli")
	if err := os.MkdirAll(filepath.Join(cliDir, "cache"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cliDir, "settings.json"), []byte(`{"theme":"dark"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cliDir, "installation_id"), []byte("abc123"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cliDir, "cache", "acp-auth-state.json"), []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}

	if mgr.hasCredentialFiles(homeDir) {
		t.Fatalf("expected hasCredentialFiles=false when only settings/cache/installation_id exist")
	}

	tokenPath := filepath.Join(cliDir, "antigravity-oauth-token")
	if err := os.WriteFile(tokenPath, []byte(`{"access_token":"tok"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if !mgr.hasCredentialFiles(homeDir) {
		t.Fatalf("expected hasCredentialFiles=true when antigravity-oauth-token exists")
	}
}

func TestCheckAuthenticatedUsesLoginStatusWithFallback(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("GOOGLE_APPLICATION_CREDENTIALS", "")

	mgr, homeDir := newTestManager(t)
	binDir := t.TempDir()

	writeScript := func(name, body string) string {
		p := filepath.Join(binDir, name)
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}

	// 1. `agy login --status` exits 0 => authenticated
	okBin := writeScript("agy-ok", `exit 0`)
	if !mgr.checkAuthenticated(context.Background(), okBin, homeDir) {
		t.Fatalf("expected authenticated=true when agy login --status exits 0")
	}

	// 2. `agy login --status` exits 1 => unauthenticated even if a stale token file exists
	cliDir := filepath.Join(homeDir, ".gemini", "antigravity-cli")
	if err := os.MkdirAll(cliDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cliDir, "antigravity-oauth-token"), []byte("stale"), 0o600); err != nil {
		t.Fatal(err)
	}
	unauthBin := writeScript("agy-unauth", `echo "Not signed in" >&2; exit 1`)
	if mgr.checkAuthenticated(context.Background(), unauthBin, homeDir) {
		t.Fatalf("expected authenticated=false when agy login --status exits 1")
	}

	// 3. Older CLI without `login` subcommand => falls back to strict token file check
	legacyBin := writeScript("agy-legacy", `echo 'Error: unknown command "login" for "agy"' >&2; exit 1`)
	if !mgr.checkAuthenticated(context.Background(), legacyBin, homeDir) {
		t.Fatalf("expected legacy CLI fallback to detect antigravity-oauth-token")
	}
}

func TestFormatACPAuthError(t *testing.T) {
	rpcErr := &rpcError{Code: -32000, Message: "Authentication required"}
	if !isACPAuthError(rpcErr) {
		t.Fatalf("expected -32000 Authentication required to be recognized as auth error")
	}
	formatted := formatACPAuthError(rpcErr).Error()
	if !strings.Contains(formatted, "尚未登录") || !strings.Contains(formatted, "内置 Web 终端") || !strings.Contains(formatted, "Authentication required") {
		t.Fatalf("unexpected formatted auth error: %s", formatted)
	}
}
