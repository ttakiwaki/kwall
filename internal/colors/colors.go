package colors

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"kwall/internal/config"
)

const kittyReloadTimeout = 5 * time.Second

// Run extracts a 16-color palette from imgPath (preferring a small cached
// thumbnail), writes the core outputs and templateNames to cfg.WalCacheDir,
// and reloads Kitty colors live when enabled and running inside Kitty.
func Run(cfg *config.Config, imgPath, wallpaperPath string, templateNames []string) error {
	p, err := Extract(imgPath, wallpaperPath, Options{
		Mode:       cfg.Colors.Mode,
		Saturation: cfg.Colors.Saturation,
		Contrast:   cfg.Colors.Contrast,
		Alpha:      cfg.Colors.Alpha,
	})
	if err != nil {
		return err
	}
	if err := RenderAll(cfg, p, templateNames); err != nil {
		return err
	}
	if cfg.Colors.KittyReload {
		reloadKitty(cfg)
	}
	return nil
}

// reloadKitty pushes generated colors into every open Kitty window. It needs
// `allow_remote_control` in kitty.conf, so failure is silent.
//
// Kitty remote control is per-instance: `kitten @` without --to only
// reaches the instance named by $KITTY_LISTEN_ON, so separately launched
// kitty processes (each with its own listen socket) never hear the push.
// To cover all of them, broadcast set-colors --all to every discovered
// listen socket: the inherited one, filesystem sockets matching
// *kitty* in the temp and runtime dirs, and (Linux) abstract sockets
// listed in /proc/net/unix. Stale sockets from dead instances just fail
// silently per target.
func reloadKitty(cfg *config.Config) {
	conf := filepath.Join(cfg.WalCacheDir, "colors-kitty.conf")
	if _, err := os.Stat(conf); err != nil {
		return
	}
	for _, target := range kittySocketTargets() {
		ctx, cancel := context.WithTimeout(context.Background(), kittyReloadTimeout)
		_ = exec.CommandContext(ctx, "kitten", "@", "--to", target, "set-colors", "--all", "--configured", conf).Run()
		cancel()
	}
}

// kittySocketTargets returns the deduplicated, sorted `--to` addresses of
// every Kitty listen socket we can find: $KITTY_LISTEN_ON, *kitty*
// sockets in $TMPDIR/$XDG_RUNTIME_DIR, and Linux abstract sockets.
func kittySocketTargets() []string {
	seen := map[string]bool{}
	var out []string
	add := func(addr string) {
		addr = strings.TrimSpace(addr)
		if addr == "" || seen[addr] {
			return
		}
		seen[addr] = true
		out = append(out, addr)
	}

	add(os.Getenv("KITTY_LISTEN_ON"))

	for _, dir := range []string{os.TempDir(), os.Getenv("XDG_RUNTIME_DIR")} {
		if dir == "" {
			continue
		}
		matches, _ := filepath.Glob(filepath.Join(dir, "*kitty*"))
		for _, path := range matches {
			if fi, err := os.Stat(path); err == nil && fi.Mode()&os.ModeSocket != 0 {
				add("unix:" + path)
			}
		}
	}

	if runtime.GOOS == "linux" {
		if data, err := os.ReadFile("/proc/net/unix"); err == nil {
			for _, addr := range parseProcUnixKittySockets(string(data)) {
				add(addr)
			}
		}
	}

	sort.Strings(out)
	return out
}

// parseProcUnixKittySockets extracts `--to` addresses for Kitty listen
// sockets from /proc/net/unix contents: filesystem paths containing
// "kitty" and abstract sockets (@kitty-…).
func parseProcUnixKittySockets(data string) []string {
	var out []string
	for _, line := range strings.Split(data, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 8 {
			continue
		}
		path := fields[7]
		if strings.Contains(path, "kitty") {
			out = append(out, "unix:"+path)
		}
	}
	return out
}
