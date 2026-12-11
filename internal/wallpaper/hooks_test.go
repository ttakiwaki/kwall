package wallpaper

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"kwall/assets"
	"kwall/internal/config"
)

func writeHook(t *testing.T, cfgDir, name, body string, perm os.FileMode) string {
	t.Helper()
	p := filepath.Join(cfgDir, "hooks", name+".sh")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body), perm); err != nil {
		t.Fatal(err)
	}
	return p
}

func hookCfg(dir string, hooks []string) *config.Config {
	return &config.Config{
		ConfigDir:    dir,
		WalCacheDir:  filepath.Join(dir, "walcache"),
		CacheDir:     filepath.Join(dir, "cache"),
		WalConfigDir: filepath.Join(dir, "walconfig"),
		Integrations: config.IntegrationsConfig{Enabled: hooks},
	}
}

func TestRunHooksOrderArgsAndEnv(t *testing.T) {
	dir := t.TempDir()
	cfg := hookCfg(dir, []string{"a", "missing", "fail", "b"})

	body := "printf '%s|%s|%s|%s|%s|%s|%s\\n' \"$KWALL_HOOK\" \"$1\" \"$2\" \"$KWALL_WALLPAPER\" \"$KWALL_THUMBNAIL\" \"$KWALL_PALETTE_READY\" \"$KWALL_WAL_DIR\" >> \"$(dirname \"$0\")/../out.txt\"\n"
	writeHook(t, dir, "a", body, 0o755)
	writeHook(t, dir, "fail", "exit 3\n", 0o755)
	writeHook(t, dir, "b", body, 0o755)

	if !HasHooks(cfg) {
		t.Fatal("HasHooks should be true with configured hooks")
	}

	RunHooks(cfg, []string{"a", "missing", "fail", "b"}, "/x.jpg", "/t.jpg", true)

	out, err := os.ReadFile(filepath.Join(dir, "out.txt"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	wantWal := filepath.Join(dir, "walcache")
	want := []string{
		"a|/x.jpg|/t.jpg|/x.jpg|/t.jpg|1|" + wantWal,
		"b|/x.jpg|/t.jpg|/x.jpg|/t.jpg|1|" + wantWal,
	}
	if len(lines) != len(want) {
		t.Fatalf("hook output lines = %q, want %v", out, want)
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Errorf("line %d = %q, want %q", i, lines[i], want[i])
		}
	}
}

func TestRunHooksSkipsInvalidAndNonExecutable(t *testing.T) {
	dir := t.TempDir()
	cfg := hookCfg(dir, []string{"../evil", "noexec", "ok"})

	writeHook(t, dir, "noexec", "touch \"$(dirname \"$0\")/noexec-ran\"\n", 0o644)
	writeHook(t, dir, "ok", "touch \"$(dirname \"$0\")/ok-ran\"\n", 0o755)

	RunHooks(cfg, []string{"../evil", "noexec", "ok"}, "/x.jpg", "", false)

	if _, err := os.Stat(filepath.Join(dir, "hooks", "noexec-ran")); !os.IsNotExist(err) {
		t.Errorf("non-executable hook should not run (err=%v)", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "hooks", "ok-ran")); err != nil {
		t.Errorf("later hook should still run after skips: %v", err)
	}
}

func TestRunHooksNoHooks(t *testing.T) {
	dir := t.TempDir()
	cfg := hookCfg(dir, nil)
	if HasHooks(cfg) {
		t.Fatal("HasHooks should be false with no hooks configured")
	}
	RunHooks(cfg, nil, "/x.jpg", "", false) // must not panic
}

func TestRunHooksTimeoutKillsProcessGroup(t *testing.T) {
	old := hookTimeout
	hookTimeout = 150 * time.Millisecond
	defer func() { hookTimeout = old }()

	dir := t.TempDir()
	cfg := hookCfg(dir, []string{"slow"})
	writeHook(t, dir, "slow",
		"d=$(dirname \"$0\")\n(sleep 1; touch \"$d/child-survived\") &\nsleep 5\n", 0o755)

	start := time.Now()
	RunHooks(cfg, []string{"slow"}, "/x.jpg", "", true)
	if took := time.Since(start); took > 3*time.Second {
		t.Fatalf("RunHooks took %v, expected timeout near %v", took, hookTimeout)
	}

	// Give the (should be killed) child ample time to prove it survived.
	time.Sleep(1200 * time.Millisecond)
	if _, err := os.Stat(filepath.Join(dir, "hooks", "child-survived")); !os.IsNotExist(err) {
		t.Errorf("child survived process-group kill (err=%v)", err)
	}
}

func TestRunHooksBuiltinFallback(t *testing.T) {
	dir := t.TempDir()
	// No user copies anywhere: "jankyborders" resolves to the built-in leaf.
	cfg := hookCfg(dir, []string{"jankyborders"})
	if !HasHooks(cfg) {
		t.Fatal("HasHooks should be true for a built-in hook with no local file")
	}
	// Palette not ready: the real built-in leaf guards on that and exits 0
	// without needing the borders daemon — proving extraction + exec worked.
	RunHooks(cfg, []string{"jankyborders"}, "/x.jpg", "", false)

	extracted := filepath.Join(dir, "cache", "hooks", "jankyborders.sh")
	fi, err := os.Stat(extracted)
	if err != nil {
		t.Fatalf("built-in leaf not extracted to cache: %v", err)
	}
	if fi.Mode()&0o111 == 0 {
		t.Errorf("extracted leaf is not executable: %v", fi.Mode())
	}
	want, _ := assets.HookScript("jankyborders")
	got, err := os.ReadFile(extracted)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Error("extracted leaf contents differ from built-in source")
	}
	if _, err := os.Stat(filepath.Join(dir, "hooks", "jankyborders.sh")); !os.IsNotExist(err) {
		t.Errorf("fallback must not write into the user hooks dir (err=%v)", err)
	}
}
