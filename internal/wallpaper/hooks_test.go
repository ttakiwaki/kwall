package wallpaper

import (
	"os"
	"os/exec"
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

// stubBin installs an executable stub script in a private PATH entry and
// returns its log file. The stub records its argv, one line per call.
func stubBin(t *testing.T, name, body string) (binDir, logFile string) {
	t.Helper()
	binDir = t.TempDir()
	logFile = filepath.Join(t.TempDir(), "log")
	script := "#!/bin/sh\necho \"$@\" >> \"" + logFile + "\"\n" + body
	if err := os.WriteFile(filepath.Join(binDir, name), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return binDir, logFile
}

func readStubLog(t *testing.T, logFile string) string {
	t.Helper()
	b, err := os.ReadFile(logFile)
	if err != nil {
		if os.IsNotExist(err) {
			return ""
		}
		t.Fatal(err)
	}
	return strings.TrimSpace(string(b))
}

// runBuiltinLeafAt extracts a built-in leaf and runs it directly,
// returning its exit code. PATH is whatever the test set via t.Setenv.
func runBuiltinLeafAt(t *testing.T, cfg *config.Config, name, paletteReady string) int {
	t.Helper()
	script, ok := assets.HookScript(name)
	if !ok {
		t.Fatalf("no built-in leaf %q", name)
	}
	path, err := materializeBuiltinHook(cfg, name, script)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(path, "/x.jpg")
	cmd.Env = append(os.Environ(),
		"KWALL_PALETTE_READY="+paletteReady,
		"KWALL_WALLPAPER=/x.jpg",
		"KWALL_WAL_DIR="+cfg.WalCacheDir,
	)
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	_ = cmd.Run()
	return cmd.ProcessState.ExitCode()
}

func TestHyprlandLeaf(t *testing.T) {
	binDir, logFile := stubBin(t, "hyprctl", "exit 0\n")
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	cfg := hookCfg(t.TempDir(), []string{"hyprland"})

	// Palette not ready: stub must not be invoked, exit 0.
	if code := runBuiltinLeafAt(t, cfg, "hyprland", "0"); code != 0 {
		t.Errorf("palette-not-ready exit = %d, want 0", code)
	}
	if got := readStubLog(t, logFile); got != "" {
		t.Errorf("hyprctl invoked despite palette-not-ready: %q", got)
	}

	// Palette ready: reload invoked exactly once.
	if code := runBuiltinLeafAt(t, cfg, "hyprland", "1"); code != 0 {
		t.Errorf("reload exit = %d, want 0", code)
	}
	if got := readStubLog(t, logFile); got != "reload" {
		t.Errorf("hyprctl log = %q, want %q", got, "reload")
	}

	// hyprctl missing entirely: skip cleanly.
	t.Setenv("PATH", t.TempDir())
	if code := runBuiltinLeafAt(t, cfg, "hyprland", "1"); code != 0 {
		t.Errorf("missing hyprctl exit = %d, want 0", code)
	}
}

func TestHyprlandLeafReloadFailsWithoutDaemonSkips(t *testing.T) {
	binDir, logFile := stubBin(t, "hyprctl", "exit 3\n")
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	cfg := hookCfg(t.TempDir(), []string{"hyprland"})

	// No Hyprland process on this machine: a failing hyprctl means
	// kwall ran outside the session — skip 0, not a hard failure.
	// (If a test machine ever runs Hyprland, this asserts the inverse.)
	if exec.Command("pgrep", "-x", "Hyprland").Run() == nil {
		t.Skip("Hyprland is running on this machine")
	}
	if code := runBuiltinLeafAt(t, cfg, "hyprland", "1"); code != 0 {
		t.Errorf("failed reload without daemon exit = %d, want 0", code)
	}
	if got := readStubLog(t, logFile); got != "reload" {
		t.Errorf("hyprctl log = %q, want %q", got, "reload")
	}
}

func TestDunstLeaf(t *testing.T) {
	binDir, logFile := stubBin(t, "dunstctl", "exit 0\n")
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	cfg := hookCfg(t.TempDir(), []string{"dunst"})

	if code := runBuiltinLeafAt(t, cfg, "dunst", "0"); code != 0 {
		t.Errorf("palette-not-ready exit = %d, want 0", code)
	}
	if got := readStubLog(t, logFile); got != "" {
		t.Errorf("dunstctl invoked despite palette-not-ready: %q", got)
	}

	if code := runBuiltinLeafAt(t, cfg, "dunst", "1"); code != 0 {
		t.Errorf("reload exit = %d, want 0", code)
	}
	if got := readStubLog(t, logFile); got != "reload" {
		t.Errorf("dunstctl log = %q, want %q", got, "reload")
	}

	// dunstctl missing or reload failing (old dunst, daemon down):
	// rendered file is already in place, so the leaf still exits 0.
	t.Setenv("PATH", t.TempDir())
	if code := runBuiltinLeafAt(t, cfg, "dunst", "1"); code != 0 {
		t.Errorf("missing dunstctl exit = %d, want 0", code)
	}
}

func TestSwayLeaf(t *testing.T) {
	binDir, logFile := stubBin(t, "swaymsg", "exit 0\n")
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	cfg := hookCfg(t.TempDir(), []string{"sway"})

	if code := runBuiltinLeafAt(t, cfg, "sway", "0"); code != 0 {
		t.Errorf("palette-not-ready exit = %d, want 0", code)
	}
	if got := readStubLog(t, logFile); got != "" {
		t.Errorf("swaymsg invoked despite palette-not-ready: %q", got)
	}

	if code := runBuiltinLeafAt(t, cfg, "sway", "1"); code != 0 {
		t.Errorf("reload exit = %d, want 0", code)
	}
	if got := readStubLog(t, logFile); got != "reload" {
		t.Errorf("swaymsg log = %q, want %q", got, "reload")
	}

	t.Setenv("PATH", t.TempDir())
	if code := runBuiltinLeafAt(t, cfg, "sway", "1"); code != 0 {
		t.Errorf("missing swaymsg exit = %d, want 0", code)
	}
}

func TestSwayLeafReloadFailsWithoutDaemonSkips(t *testing.T) {
	binDir, logFile := stubBin(t, "swaymsg", "exit 3\n")
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	cfg := hookCfg(t.TempDir(), []string{"sway"})

	if exec.Command("pgrep", "-x", "sway").Run() == nil {
		t.Skip("Sway is running on this machine")
	}
	if code := runBuiltinLeafAt(t, cfg, "sway", "1"); code != 0 {
		t.Errorf("failed reload without daemon exit = %d, want 0", code)
	}
	if got := readStubLog(t, logFile); got != "reload" {
		t.Errorf("swaymsg log = %q, want %q", got, "reload")
	}
}

func TestDunstLeafReloadFailureStillExitsZero(t *testing.T) {
	binDir, _ := stubBin(t, "dunstctl", "exit 1\n")
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	cfg := hookCfg(t.TempDir(), []string{"dunst"})
	if code := runBuiltinLeafAt(t, cfg, "dunst", "1"); code != 0 {
		t.Errorf("failed reload exit = %d, want 0 (rendered file applies at next start)", code)
	}
}
