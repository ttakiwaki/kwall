// Package config resolves directories, environment variables and image
// discovery for kwall.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

// Extensions lists the image formats kwall offers as wallpapers
// (lowercase, including the leading dot).
var Extensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".webp": true,
	".heic": true,
}

// ColorsConfig controls native Go palette extraction.
type ColorsConfig struct {
	Enabled     bool
	Mode        string  // "dark" | "light" | "auto"
	Saturation  float64 // multiplier >= 0 (default 1.0)
	Contrast    float64 // multiplier >= 0 (default 1.0)
	Alpha       int     // opacity 0..100 (default 100)
	KittyReload bool    // push palette to open Kitty windows live (default true)
}

// IntegrationsConfig lists enabled integration names (see `kwall hooks`).
// Each name enables a built-in bundle of template renders and/or a hook
// leaf; a name that is not a built-in bundle resolves directly against the
// user's template/hook files and the built-in files of the same name.
type IntegrationsConfig struct {
	Enabled []string
}

// PreviewConfig controls how terminal wallpaper previews are rendered.
type PreviewConfig struct {
	Protocol string // "auto" | "kitty" | "sixel" | "none"
}

// CacheConfig controls thumbnail generation and pruning.
type CacheConfig struct {
	ThumbSize int
	AutoPrune bool
}

// Config holds every path and setting kwall needs.
type Config struct {
	WallpaperDir string // where wallpapers live ($WALLPAPER_DIR)
	AllowGIFs    bool
	Backend      string // "auto" | "macos" | "plist" | "osascript" | "wallpaper" | "awww" | "swww"
	ConfigDir    string // ~/.config/kwall (config.toml and hooks/ live here)
	WalConfigDir string // ~/.config/wal (user templates live here)
	CacheDir     string // ~/.cache/kwall
	WalCacheDir  string // ~/.cache/wal (rendered color files live here)
	ThumbDir     string // ~/.cache/kwall/thumbs
	StateFile    string // ~/.local/state/kwall/current
	ConfigFile   string // ~/.config/kwall/config.toml

	Colors       ColorsConfig
	Integrations IntegrationsConfig
	Preview      PreviewConfig
	Cache        CacheConfig
}

// Load builds a Config from built-in defaults, optional ~/.config/kwall/config.toml,
// and environment variable overrides (CLI flags > env vars > config file > defaults).
func Load() (*Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("cannot determine home directory: %w", err)
	}

	xdgConfig := xdg("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	xdgCache := xdg("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	xdgState := xdg("XDG_STATE_HOME", filepath.Join(home, ".local", "state"))

	configDir := filepath.Join(xdgConfig, "kwall")
	cacheDir := filepath.Join(xdgCache, "kwall")
	stateDir := filepath.Join(xdgState, "kwall")

	cfg := &Config{
		WallpaperDir: filepath.Join(home, "Pictures", "Wallpapers"),
		Backend:      "auto",
		ConfigDir:    configDir,
		WalConfigDir: filepath.Join(xdgConfig, "wal"),
		CacheDir:     cacheDir,
		WalCacheDir:  filepath.Join(xdgCache, "wal"),
		ThumbDir:     filepath.Join(cacheDir, "thumbs"),
		StateFile:    filepath.Join(stateDir, "current"),
		ConfigFile:   filepath.Join(configDir, "config.toml"),
		Colors: ColorsConfig{
			Enabled:     true,
			Mode:        "dark",
			Saturation:  1.0,
			Contrast:    1.0,
			Alpha:       100,
			KittyReload: true,
		},
		Integrations: IntegrationsConfig{},
		Preview: PreviewConfig{
			Protocol: "auto",
		},
		Cache: CacheConfig{
			ThumbSize: 1000,
			AutoPrune: true,
		},
	}

	cfg.scaffold()
	if err := cfg.loadTOML(cfg.ConfigFile); err != nil {
		return nil, err
	}
	cfg.applyEnvOverrides()

	cfg.WallpaperDir = expandHome(cfg.WallpaperDir, home)
	if abs, err := filepath.Abs(cfg.WallpaperDir); err == nil {
		cfg.WallpaperDir = abs
	}
	return cfg, nil
}

// defaultConfigTOML is the starter config written on first run when no
// config file exists yet. It is intentionally all comments: defaults apply
// until the user uncomments or adds settings.
const defaultConfigTOML = `# kwall config — env vars override this file; [*.darwin]/[*.linux] override base lists.

[wallpaper]
# dir     = "~/Pictures/Wallpapers"
# allow_gifs = false       # animated GIFs with awww/swww
# backend = "auto"          # auto | plist | osascript | wallpaper | awww

[colors]
# enabled      = true
# mode         = "dark"     # dark | light | auto
# alpha        = 100
# kitty_reload = true       # push palette to open Kitty windows live

[integrations]              # bundle names; run 'kwall hooks' to list built-ins
# enabled = []
# [integrations.darwin]
# enabled = ["rex", "jankyborders"]

# [integrations.linux]
# enabled = ["waybar"]

[preview]
# protocol = "auto"         # auto | kitty | sixel | none (sixel uses chafa)

[cache]
# thumb_size = 1000
# auto_prune = true
`

// scaffold creates the config directory layout on first run: the kwall
// config dir, its hooks/ subdir, and the wal templates dir, plus a starter
// config.toml when none exists. Existing files are never overwritten, and
// failures (e.g. a read-only declarative config) warn but are not fatal:
// kwall runs fine on built-in defaults without any of these files.
func (c *Config) scaffold() {
	for _, dir := range []string{c.ConfigDir, filepath.Join(c.ConfigDir, "hooks"), filepath.Join(c.WalConfigDir, "templates")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "kwall: warning: could not create %s: %v\n", dir, err)
		}
	}
	if _, err := os.Stat(c.ConfigFile); err == nil {
		return // exists (possibly a symlink): leave it untouched
	} else if !errors.Is(err, fs.ErrNotExist) {
		fmt.Fprintf(os.Stderr, "kwall: warning: could not stat %s: %v\n", c.ConfigFile, err)
		return
	}
	if err := os.WriteFile(c.ConfigFile, []byte(defaultConfigTOML), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "kwall: warning: could not create %s: %v\n", c.ConfigFile, err)
	}
}

func (c *Config) loadTOML(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("read %s: %w", path, err)
	}
	data, err := parseTOML(string(raw))
	if err != nil {
		return fmt.Errorf("parse %s: %w", path, err)
	}

	if v, ok, err := data.getString("wallpaper.dir"); err != nil {
		return err
	} else if ok && v != "" {
		c.WallpaperDir = v
	}
	if v, ok, err := data.getBool("wallpaper.allow_gifs"); err != nil {
		return err
	} else if ok {
		c.AllowGIFs = v
	}
	if v, ok, err := data.getString("wallpaper.backend"); err != nil {
		return err
	} else if ok && v != "" {
		c.Backend = strings.ToLower(strings.TrimSpace(v))
	}

	if v, ok, err := data.getBool("colors.enabled"); err != nil {
		return err
	} else if ok {
		c.Colors.Enabled = v
	}
	if v, ok, err := data.getString("colors.mode"); err != nil {
		return err
	} else if ok && v != "" {
		c.Colors.Mode = strings.ToLower(strings.TrimSpace(v))
	}
	if v, ok, err := data.getFloat("colors.saturation"); err != nil {
		return err
	} else if ok {
		c.Colors.Saturation = v
	}
	if v, ok, err := data.getFloat("colors.contrast"); err != nil {
		return err
	} else if ok {
		c.Colors.Contrast = v
	}
	if v, ok, err := data.getInt("colors.alpha"); err != nil {
		return err
	} else if ok {
		c.Colors.Alpha = clampInt(v, 0, 100)
	}
	kittyReload, kittyReloadSet, err := data.getBool("colors.kitty_reload")
	if err != nil {
		return err
	}
	if kittyReloadSet {
		c.Colors.KittyReload = kittyReload
	}

	for _, section := range unknownOSSections(data) {
		fmt.Fprintf(os.Stderr, "kwall: warning: config: ignoring unknown OS section %q (use darwin or linux)\n", section)
	}

	// Legacy [reload] kitty still applies when the new key is absent.
	if v, ok, err := data.getBool("reload.kitty"); err != nil {
		return err
	} else if ok {
		fmt.Fprintln(os.Stderr, "kwall: warning: config: reload.kitty is deprecated (use colors.kitty_reload instead)")
		if !kittyReloadSet {
			c.Colors.KittyReload = v
		}
	}

	if hasDeprecatedIntegrationKeys(data) {
		fmt.Fprintln(os.Stderr, "kwall: warning: config: [templates] enabled and [reload] hooks are no longer supported; merge those names into [integrations] enabled (run 'kwall hooks' to list built-ins); ignoring them")
	}

	// Per-OS lists override the base list when present (even when empty);
	// the base list is the fallback for an OS with no section of its own.
	integrations, err := resolveList(data, "integrations.enabled", "integrations."+runtime.GOOS+".enabled")
	if err != nil {
		return err
	}
	c.Integrations.Enabled = integrations

	if v, ok, err := data.getString("preview.protocol"); err != nil {
		return err
	} else if ok && v != "" {
		c.Preview.Protocol = strings.ToLower(strings.TrimSpace(v))
	}

	if v, ok, err := data.getInt("cache.thumb_size"); err != nil {
		return err
	} else if ok && v > 0 {
		c.Cache.ThumbSize = v
	}
	if v, ok, err := data.getBool("cache.auto_prune"); err != nil {
		return err
	} else if ok {
		c.Cache.AutoPrune = v
	}
	return nil
}

// resolveList returns the string list at osKey when that key is present
// (even if empty), otherwise the list at baseKey. Entries are trimmed,
// empties dropped, and duplicates removed keeping first occurrence.
func resolveList(data tomlData, baseKey, osKey string) ([]string, error) {
	if v, ok, err := data.getStringSlice(osKey); err != nil {
		return nil, err
	} else if ok {
		return dedupeStrings(v), nil
	}
	v, ok, err := data.getStringSlice(baseKey)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, nil
	}
	return dedupeStrings(v), nil
}

func dedupeStrings(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

// hasDeprecatedIntegrationKeys reports whether the pre-integrations
// [templates] enabled / [reload] hooks (and the even older reload.post_hook)
// keys appear anywhere in the config, including per-OS sections.
func hasDeprecatedIntegrationKeys(data tomlData) bool {
	for key := range data {
		if strings.HasPrefix(key, "templates.") {
			return true
		}
		if strings.HasPrefix(key, "reload.") &&
			(strings.HasSuffix(key, ".hooks") || strings.HasSuffix(key, ".post_hook")) {
			return true
		}
	}
	return false
}

// unknownOSSections returns sorted "<root>.<os>" section names whose <os>
// is neither darwin nor linux, so typos like [integrations.macos] warn
// instead of being silently dormant. The retired templates/reload roots
// are included so typos there are diagnosed too.
func unknownOSSections(data tomlData) []string {
	seen := make(map[string]bool)
	var out []string
	for key := range data {
		parts := strings.Split(key, ".")
		if len(parts) < 3 || (parts[0] != "integrations" && parts[0] != "templates" && parts[0] != "reload") {
			continue
		}
		if parts[1] == "darwin" || parts[1] == "linux" {
			continue
		}
		section := parts[0] + "." + parts[1]
		if !seen[section] {
			seen[section] = true
			out = append(out, section)
		}
	}
	sort.Strings(out)
	return out
}

func (c *Config) applyEnvOverrides() {
	if v := os.Getenv("WALLPAPER_DIR"); v != "" {
		c.WallpaperDir = v
	}
	if v := strings.TrimSpace(os.Getenv("KWALL_BACKEND")); v != "" {
		c.Backend = strings.ToLower(v)
	}
	if b, ok := envBool("KWALL_ALLOW_GIFS"); ok {
		c.AllowGIFs = b
	}
	if b, ok := envBool("KWALL_COLORS"); ok {
		c.Colors.Enabled = b
	} else if b, ok := envBool("KWALL_PYWAL"); ok {
		c.Colors.Enabled = b
	}
	if v := strings.TrimSpace(os.Getenv("KWALL_COLOR_MODE")); v != "" {
		c.Colors.Mode = strings.ToLower(v)
	}
	if v := strings.TrimSpace(os.Getenv("KWALL_ALPHA")); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			c.Colors.Alpha = clampInt(n, 0, 100)
		}
	}
	if b, ok := envBool("KWALL_RELOAD_KITTY"); ok {
		c.Colors.KittyReload = b
	}
	if v := strings.TrimSpace(os.Getenv("KWALL_PREVIEW_PROTOCOL")); v != "" {
		c.Preview.Protocol = strings.ToLower(v)
	}
	if v := strings.TrimSpace(os.Getenv("KWALL_THUMB_SIZE")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			c.Cache.ThumbSize = n
		}
	}
}

func envBool(key string) (bool, bool) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return false, false
	}
	switch strings.ToLower(v) {
	case "1", "true", "yes", "on":
		return true, true
	case "0", "false", "no", "off":
		return false, true
	default:
		return false, false
	}
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func xdg(env, fallback string) string {
	if v := os.Getenv(env); v != "" && filepath.IsAbs(v) {
		return v
	}
	return fallback
}

func expandHome(p, home string) string {
	switch {
	case p == "~":
		return home
	case strings.HasPrefix(p, "~/"):
		return filepath.Join(home, p[2:])
	}
	return p
}

// EffectiveBackend picks the wallpaper setter: $KWALL_BACKEND if set, then the configured backend,
// otherwise the default for this OS (plist on macOS, awww on Linux).
func (c *Config) EffectiveBackend() string {
	b := strings.ToLower(strings.TrimSpace(os.Getenv("KWALL_BACKEND")))
	if b == "" && c != nil {
		b = strings.ToLower(strings.TrimSpace(c.Backend))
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

func (c *Config) supportsImage(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	if ext == ".gif" && c.AllowGIFs {
		b := c.EffectiveBackend()
		return b == "awww" || b == "swww"
	}
	return Extensions[ext]
}

// resolveDir validates dir and resolves symlinks (WalkDir and ReadDir do not
// follow a symlinked root by themselves).
func resolveDir(dir string) (string, error) {
	info, err := os.Stat(dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", fmt.Errorf("wallpaper directory %s does not exist (set $WALLPAPER_DIR to change it)", dir)
		}
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("%s is not a directory", dir)
	}
	return filepath.EvalSymlinks(dir)
}

// ListImages walks dir and returns the supported images as sorted paths
// relative to dir. Hidden files and directories are skipped.
func (c *Config) ListImages(dir string) ([]string, error) {
	root, err := resolveDir(dir)
	if err != nil {
		return nil, err
	}

	var files []string
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d == nil {
			return nil // skip unreadable entries
		}
		if path != root && strings.HasPrefix(d.Name(), ".") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() || !c.supportsImage(d.Name()) {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			if fi, err := os.Stat(path); err != nil || fi.IsDir() {
				return nil
			}
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		files = append(files, rel)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}

// ListEntries returns the supported images and visible subdirectories directly
// inside dir, sorted by name. Hidden entries are skipped. Unlike ListImages it
// does not recurse: the picker browses one directory level at a time so folders
// can be shown without flattening their contents.
func (c *Config) ListEntries(dir string) (files, dirs []string, err error) {
	root, err := resolveDir(dir)
	if err != nil {
		return nil, nil, err
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, nil, err
	}
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		if e.IsDir() {
			dirs = append(dirs, name)
			continue
		}
		// Skip symlinked directories; like ListImages, image symlinks are fine.
		if e.Type()&fs.ModeSymlink != 0 {
			if fi, err := os.Stat(filepath.Join(root, name)); err != nil || fi.IsDir() {
				continue
			}
		}
		if c.supportsImage(name) {
			files = append(files, name)
		}
	}
	sort.Strings(files)
	sort.Strings(dirs)
	return files, dirs, nil
}

// ResolveRel turns a path from fzf (relative to the wallpaper directory)
// into an absolute path. Absolute paths are returned cleaned.
func (c *Config) ResolveRel(p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	return filepath.Join(c.WallpaperDir, p)
}

// ResolveInput resolves a user-supplied path for `kwall set`. It tries the
// path as given (absolute, or relative to the current directory) and then
// relative to the wallpaper directory.
func (c *Config) ResolveInput(p string) (string, error) {
	if home, err := os.UserHomeDir(); err == nil {
		p = expandHome(p, home)
	}

	candidates := []string{}
	if filepath.IsAbs(p) {
		candidates = append(candidates, filepath.Clean(p))
	} else {
		if abs, err := filepath.Abs(p); err == nil {
			candidates = append(candidates, abs)
		}
		candidates = append(candidates, filepath.Join(c.WallpaperDir, p))
	}

	for _, cand := range candidates {
		fi, err := os.Stat(cand)
		if err != nil || fi.IsDir() {
			continue
		}
		if !c.supportsImage(cand) {
			if strings.EqualFold(filepath.Ext(cand), ".gif") {
				return "", fmt.Errorf("%s requires wallpaper.allow_gifs = true and the awww or swww backend", cand)
			}
			return "", fmt.Errorf("%s is not a supported image", cand)
		}
		return cand, nil
	}
	return "", fmt.Errorf("file not found: %s", p)
}
