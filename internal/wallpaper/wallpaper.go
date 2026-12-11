// Package wallpaper applies a wallpaper (macOS or Linux/Wayland), records
// what was set, extracts/applies native colors, and runs configured hooks.
package wallpaper

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"kwall/assets"
	"kwall/internal/colors"
	"kwall/internal/config"
)

var hookTimeout = 15 * time.Second

// backend picks the wallpaper setter: $KWALL_BACKEND if set, then cfgBackend,
// otherwise the default for this OS (plist on macOS, awww on Linux).
func backend(cfgBackend string) string {
	b := strings.ToLower(strings.TrimSpace(os.Getenv("KWALL_BACKEND")))
	if b == "" {
		b = strings.ToLower(strings.TrimSpace(cfgBackend))
	}
	switch b {
	case "", "auto":
		switch runtime.GOOS {
		case "darwin":
			return "plist"
		case "linux":
			return "awww"
		}
		return ""
	case "macos":
		return "plist"
	default:
		return b
	}
}

// Set changes the wallpaper using the environment or OS default backend.
func Set(abs string) error {
	return SetWithConfig(nil, abs)
}

// SetWithConfig changes the wallpaper using cfg's backend (overridden by $KWALL_BACKEND).
func SetWithConfig(cfg *config.Config, abs string) error {
	cfgBackend := ""
	if cfg != nil {
		cfgBackend = cfg.Backend
	}
	switch b := backend(cfgBackend); b {
	case "plist":
		return setPlist(abs)
	case "osascript":
		return setOsascript(abs)
	case "wallpaper":
		return setWallpaperCLI(abs)
	case "awww", "swww":
		return setAwww(abs)
	case "":
		return fmt.Errorf("no wallpaper backend for %s; set KWALL_BACKEND to plist, osascript, wallpaper or awww", runtime.GOOS)
	default:
		return fmt.Errorf("unknown KWALL_BACKEND %q (use plist, osascript, wallpaper or awww)", b)
	}
}

// resolvedIntegrations expands cfg's enabled names into template filenames
// and hook leaf names, warning once per unknown name.
func resolvedIntegrations(cfg *config.Config) assets.Resolved {
	resolved := assets.Resolve(cfg.Integrations.Enabled,
		filepath.Join(cfg.WalConfigDir, "templates"),
		filepath.Join(cfg.ConfigDir, "hooks"))
	for _, name := range resolved.Unknown {
		fmt.Fprintf(os.Stderr, "kwall: warning: integration %q: unknown (no built-in or local template/hook by that name; skipped; run 'kwall hooks' to list built-ins)\n", name)
	}
	return resolved
}

// Finish saves the current wallpaper state, extracts & renders native colors
// when enabled, and runs the configured hooks.
func Finish(cfg *config.Config, abs, thumb string) {
	if err := WriteCurrent(cfg, abs); err != nil {
		fmt.Fprintf(os.Stderr, "kwall: warning: could not save state: %v\n", err)
	}
	resolved := resolvedIntegrations(cfg)
	paletteReady := false
	if cfg.Colors.Enabled {
		img := abs
		if thumb != "" {
			img = thumb
		}
		if err := colors.Run(cfg, img, abs, resolved.Templates); err != nil {
			fmt.Fprintf(os.Stderr, "kwall: warning: colors: %v\n", err)
		} else {
			paletteReady = true
		}
	}
	RunHooks(cfg, resolved.Hooks, abs, thumb, paletteReady)
}

// Apply sets the wallpaper, records it as the current one, generates colors
// when enabled, and runs the configured hooks.
func Apply(cfg *config.Config, abs, thumb string) error {
	if err := SetWithConfig(cfg, abs); err != nil {
		return err
	}
	Finish(cfg, abs, thumb)
	return nil
}

// WriteCurrent stores the last wallpaper set by kwall.
func WriteCurrent(cfg *config.Config, abs string) error {
	if err := os.MkdirAll(filepath.Dir(cfg.StateFile), 0o755); err != nil {
		return err
	}
	return os.WriteFile(cfg.StateFile, []byte(abs+"\n"), 0o644)
}

// ReadCurrent returns the last wallpaper set by kwall, or "" if none.
func ReadCurrent(cfg *config.Config) (string, error) {
	b, err := os.ReadFile(cfg.StateFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}

// HasHooks reports whether any enabled integration resolves to a hook leaf
// (built-in or a local file in the hooks directory).
func HasHooks(cfg *config.Config) bool {
	if cfg == nil {
		return false
	}
	resolved := assets.Resolve(cfg.Integrations.Enabled,
		filepath.Join(cfg.WalConfigDir, "templates"),
		filepath.Join(cfg.ConfigDir, "hooks"))
	return len(resolved.Hooks) > 0
}

// hookPath returns the leaf script path for a hook name:
// ~/.config/kwall/hooks/<name>.sh (ConfigDir honours XDG_CONFIG_HOME).
func hookPath(cfg *config.Config, name string) string {
	return filepath.Join(cfg.ConfigDir, "hooks", name+".sh")
}

// RunHooks runs each named hook leaf sequentially, in listed order, with
// the new wallpaper path as $1 ($KWALL_WALLPAPER) and the cached thumbnail
// as $2 ($KWALL_THUMBNAIL) when non-empty. Leaves also receive $KWALL_OS,
// $KWALL_HOOK, $KWALL_WAL_DIR, and $KWALL_PALETTE_READY ("1" only when this
// run successfully rendered the core palette). A leaf in
// ~/.config/kwall/hooks/<name>.sh (shebang + executable bit required) takes
// precedence; when no such file exists, the built-in leaf embedded in
// kwall/assets is extracted to the cache directory and run instead.
// Missing, invalid, or non-executable leaves are warned about and skipped;
// a failing or timing-out leaf does not stop later hooks.
func RunHooks(cfg *config.Config, hookNames []string, abs, thumb string, paletteReady bool) {
	if cfg == nil {
		return
	}
	for _, name := range hookNames {
		if !assets.ValidHookName(name) {
			fmt.Fprintf(os.Stderr, "kwall: warning: hook %q: invalid hook name (skipped)\n", name)
			continue
		}
		p := hookPath(cfg, name)
		fi, err := os.Stat(p)
		switch {
		case err == nil:
			if fi.IsDir() {
				fmt.Fprintf(os.Stderr, "kwall: warning: hook %q: %s is a directory (skipped)\n", name, p)
				continue
			}
			if fi.Mode()&0o111 == 0 {
				fmt.Fprintf(os.Stderr, "kwall: warning: hook %q: %s exists but is not executable (chmod +x it) (skipped)\n", name, p)
				continue
			}
		case errors.Is(err, os.ErrNotExist):
			script, ok := assets.HookScript(name)
			if !ok {
				fmt.Fprintf(os.Stderr, "kwall: warning: hook %q: not found at %s and no built-in copy (skipped)\n", name, p)
				continue
			}
			extracted, err := materializeBuiltinHook(cfg, name, script)
			if err != nil {
				fmt.Fprintf(os.Stderr, "kwall: warning: hook %q: could not extract built-in leaf (skipped): %v\n", name, err)
				continue
			}
			p = extracted
		default:
			fmt.Fprintf(os.Stderr, "kwall: warning: hook %q: not readable at %s (skipped): %v\n", name, p, err)
			continue
		}
		if err := runHookLeaf(cfg, name, p, abs, thumb, paletteReady); err != nil {
			if errors.Is(err, context.DeadlineExceeded) {
				fmt.Fprintf(os.Stderr, "kwall: warning: hook %q: timed out after %s\n", name, hookTimeout)
			} else {
				fmt.Fprintf(os.Stderr, "kwall: warning: hook %q: failed: %v\n", name, err)
			}
			continue
		}
	}
}

// materializeBuiltinHook writes a built-in leaf to the kwall cache hooks
// directory (~/.cache/kwall/hooks/<name>.sh) and returns its path. The file
// is (re)written only when its contents differ from the embedded copy, so
// an upgraded binary refreshes stale extractions. Executing a real file —
// rather than piping the script to `sh` — keeps $0 meaningful and leaves
// heredocs inside the leaf working.
func materializeBuiltinHook(cfg *config.Config, name string, script []byte) (string, error) {
	base, dirName := cfg.CacheDir, "hooks"
	if base == "" {
		// Hand-built configs (tests) may lack CacheDir.
		base, dirName = cfg.ConfigDir, ".builtin-hooks"
	}
	if base == "" {
		base, dirName = os.TempDir(), "kwall-builtin-hooks"
	}
	dir := filepath.Join(base, dirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	dest := filepath.Join(dir, name+".sh")
	if existing, err := os.ReadFile(dest); err == nil && bytes.Equal(existing, script) {
		if fi, err := os.Stat(dest); err == nil && fi.Mode()&0o111 != 0 {
			return dest, nil
		}
	}
	tmp := fmt.Sprintf("%s.tmp-%d", dest, os.Getpid())
	if err := os.WriteFile(tmp, script, 0o755); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	if err := os.Rename(tmp, dest); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	return dest, nil
}

func runHookLeaf(cfg *config.Config, name, path, abs, thumb string, paletteReady bool) error {
	args := []string{abs}
	env := append(os.Environ(),
		"KWALL_WALLPAPER="+abs,
		"KWALL_OS="+runtime.GOOS,
		"KWALL_HOOK="+name,
		"KWALL_WAL_DIR="+cfg.WalCacheDir,
		"KWALL_PALETTE_READY="+bool01(paletteReady),
	)
	if thumb != "" {
		args = append(args, thumb)
		env = append(env, "KWALL_THUMBNAIL="+thumb)
	}

	ctx, cancel := context.WithTimeout(context.Background(), hookTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env = env
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	// Run the leaf in its own process group so a timeout kills its
	// children too, not just the shell.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		killProcessGroup(cmd)
		<-done
		return ctx.Err()
	}
}

func killProcessGroup(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
}

func bool01(b bool) string {
	if b {
		return "1"
	}
	return "0"
}
