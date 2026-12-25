// kwall - Kitty Wallpaper Switcher for macOS and Linux (Wayland/Hyprland).
package main

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"time"

	"kwall/assets"
	"kwall/internal/config"
	"kwall/internal/fzf"
	"kwall/internal/preview"
	"kwall/internal/wallpaper"
)

var version = "dev"

const cacheWorkers = 8

const usage = `kwall - switch wallpapers from the Kitty terminal (macOS and Linux)

Usage:
  kwall                  browse wallpapers with fzf and a live image preview
  kwall set <path>       set a specific image as the wallpaper
  kwall random           set a random wallpaper from the wallpaper directory
  kwall current          show the current wallpaper path (and preview in Kitty)
  kwall hooks            list built-in integrations and local override files
  kwall cache [--prune]  pre-generate thumbnails (and prune stale entries)
  kwall version          print the version

Configuration:
  Optional ~/.config/kwall/config.toml (CLI flags > env vars > config.toml > defaults).

Environment:
  WALLPAPER_DIR          wallpaper directory (default ~/Pictures/Wallpapers)
  KWALL_BACKEND          "auto" (default), "plist"/"macos" (macOS 14+), "osascript",
                         "awww" (Linux), or "wallpaper" (active Space only)
  KWALL_ALLOW_GIFS=1/0   allow animated GIFs with awww/swww (default off)
  KWALL_AWWW_ARGS        extra flags for "awww img", e.g. "--resize fit --outputs DP-1"
  KWALL_COLORS=1/0       enable/disable native color extraction (default on)
  KWALL_COLOR_MODE       "dark" (default), "light", or "auto"
  KWALL_ALPHA            opacity percentage 0..100 (default 100)
  KWALL_THUMB_SIZE       thumbnail longest edge in px (default 1000)
  KWALL_PREVIEW_PROTOCOL "auto" (default), "kitty", "sixel" (uses chafa), or "none"
  KWALL_UNICODE_PLACEHOLDER=0   disable kitty's unicode placeholder mode in previews

Integrations: each name listed under [integrations] enabled (or
[integrations.darwin] / [integrations.linux] on that OS) in
~/.config/kwall/config.toml enables a built-in bundle (run 'kwall hooks'
to list them): its templates render into ~/.cache/wal/ and its hook leaf,
if any, runs after each change with the wallpaper path as $1 and a small
cached JPEG thumbnail as $2. Leaves also receive $KWALL_WALLPAPER,
$KWALL_THUMBNAIL, $KWALL_OS, $KWALL_HOOK, $KWALL_WAL_DIR and
$KWALL_PALETTE_READY (1 only when this run rendered the core palette).
A same-named file in ~/.config/kwall/hooks/<name>.sh or
~/.config/wal/templates/<filename> overrides the built-in copy.
`

func main() {
	err := run(os.Args[1:])
	if err == nil || errors.Is(err, fzf.ErrCancelled) {
		return
	}
	fmt.Fprintln(os.Stderr, "kwall:", err)
	os.Exit(1)
}

func run(args []string) error {
	if len(args) > 0 {
		switch args[0] {
		case "help", "-h", "--help":
			fmt.Print(usage)
			return nil
		case "version", "-v", "--version":
			fmt.Println("kwall", version)
			return nil
		}
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if len(args) == 0 {
		return cmdPick(cfg)
	}
	switch args[0] {
	case "set":
		return cmdSet(cfg, args[1:])
	case "random":
		return cmdRandom(cfg)
	case "current":
		return cmdCurrent(cfg)
	case "hooks":
		return cmdHooks(cfg)
	case "cache":
		return cmdCache(cfg, args[1:])
	case "preview": // hidden: called by fzf --preview
		if len(args) != 2 {
			return errors.New("usage: kwall preview <rel-path>")
		}
		return preview.Render(cfg, args[1])
	default:
		fmt.Fprint(os.Stderr, usage)
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func listImages(cfg *config.Config) ([]string, error) {
	files, err := cfg.ListImages(cfg.WallpaperDir)
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no images found in %s", cfg.WallpaperDir)
	}
	return files, nil
}

func apply(cfg *config.Config, abs string) error {
	// Overlap thumbnail generation (needed for fast color extraction and hooks)
	// with setting the wallpaper so cold-cache runs don't pay both sequentially.
	var thumbCh chan string
	if cfg.Colors.Enabled || wallpaper.HasHooks(cfg) {
		thumbCh = make(chan string, 1)
		go func() {
			t, _, err := preview.EnsureThumb(cfg, abs)
			if err != nil {
				t = ""
			}
			thumbCh <- t
		}()
	}

	if err := wallpaper.SetWithConfig(cfg, abs); err != nil {
		if thumbCh != nil {
			<-thumbCh
		}
		return err
	}

	thumb := ""
	if thumbCh != nil {
		thumb = <-thumbCh
	}
	wallpaper.Finish(cfg, abs, thumb)
	fmt.Println("Wallpaper set:", abs)
	return nil
}

// Nerd Font icons shown in picker rows, coloured with ANSI blue from the
// terminal palette. The raw path follows the tab so icons, colour codes and
// folder slashes never become part of the selection or preview path.
const (
	iconColor  = "\x1b[34m"
	imageIcon  = iconColor + "\uf03e\x1b[0m"
	folderIcon = iconColor + "\uf07b\x1b[0m"
	upIcon     = iconColor + "\uf07c\x1b[0m"
)

// pickerRow builds a display row and its hidden raw value: "icon  name<TAB>value".
func pickerRow(icon, value string) string {
	return icon + "  " + value + "\t" + value
}

// pickerRows builds the fzf rows for one directory: wallpapers first, then
// folders, with the up entry last so images are always at the top.
func pickerRows(relDir string, files, dirs []string) []string {
	rows := make([]string, 0, len(files)+len(dirs)+1)
	for _, f := range files {
		rows = append(rows, pickerRow(imageIcon, f))
	}
	for _, d := range dirs {
		rows = append(rows, pickerRow(folderIcon, d+"/"))
	}
	if relDir != "" {
		rows = append(rows, pickerRow(upIcon, fzf.UpEntry))
	}
	return rows
}

// parentRel returns the parent folder of a wallpaper-relative directory.
func parentRel(relDir string) string {
	parent := filepath.Dir(relDir)
	if parent == "." {
		return ""
	}
	return parent
}

func cmdPick(cfg *config.Config) error {
	relDir := ""
	for {
		files, dirs, err := cfg.ListEntries(filepath.Join(cfg.WallpaperDir, relDir))
		if err != nil {
			return err
		}
		rows := pickerRows(relDir, files, dirs)
		if len(rows) == 0 {
			return fmt.Errorf("no images found in %s", cfg.WallpaperDir)
		}

		sel, err := fzf.Pick(cfg, relDir, rows)
		preview.Clear()
		if err != nil {
			return err
		}

		switch {
		case sel == fzf.UpEntry:
			relDir = parentRel(relDir)
		case strings.HasSuffix(sel, "/"):
			relDir = filepath.Join(relDir, strings.TrimSuffix(sel, "/"))
		default:
			return apply(cfg, cfg.ResolveRel(filepath.Join(relDir, sel)))
		}
	}
}

func cmdSet(cfg *config.Config, args []string) error {
	if len(args) != 1 {
		return errors.New("usage: kwall set <path>")
	}
	abs, err := cfg.ResolveInput(args[0])
	if err != nil {
		return err
	}
	return apply(cfg, abs)
}

func cmdRandom(cfg *config.Config) error {
	files, err := listImages(cfg)
	if err != nil {
		return err
	}
	// Avoid picking the wallpaper that is already set, when there is a choice.
	if cur, _ := wallpaper.ReadCurrent(cfg); cur != "" && len(files) > 1 {
		filtered := files[:0:0]
		for _, f := range files {
			if cfg.ResolveRel(f) != cur {
				filtered = append(filtered, f)
			}
		}
		if len(filtered) > 0 {
			files = filtered
		}
	}
	return apply(cfg, cfg.ResolveRel(files[rand.IntN(len(files))]))
}

func cmdCurrent(cfg *config.Config) error {
	cur, err := wallpaper.ReadCurrent(cfg)
	if err != nil {
		return err
	}
	if cur == "" {
		return errors.New("no wallpaper has been set with kwall yet")
	}
	fmt.Println(cur)
	if preview.DetectProtocol(cfg) != preview.ProtocolNone {
		if _, err := os.Stat(cur); err == nil {
			return preview.Show(cfg, cur)
		}
	}
	return nil
}

// integrationDesc summarises a built-in bundle for `kwall hooks`.
func integrationDesc(b assets.Integration) string {
	switch {
	case len(b.Templates) > 0 && b.Hook != "":
		return fmt.Sprintf("template %s + hook %s", strings.Join(b.Templates, ", "), b.Hook)
	case len(b.Templates) > 0:
		return "template " + strings.Join(b.Templates, ", ")
	case b.Hook != "":
		return "hook " + b.Hook
	default:
		return ""
	}
}

func cmdHooks(cfg *config.Config) error {
	enabled := map[string]bool{}
	for _, name := range cfg.Integrations.Enabled {
		enabled[name] = true
	}
	fmt.Println("Built-in integrations — enable under [integrations] enabled in ~/.config/kwall/config.toml:")
	for _, name := range assets.IntegrationNames() {
		b := assets.Integrations[name]
		osLabel := b.OS
		if osLabel == "" {
			osLabel = "any"
		}
		mark := ""
		if enabled[name] {
			mark = "  (enabled)"
		}
		fmt.Printf("  %-18s %-45s %s%s\n", name, integrationDesc(b), osLabel, mark)
	}

	fmt.Println("\nLocal files (custom names, or overrides of built-ins):")
	hooksDir := filepath.Join(cfg.ConfigDir, "hooks")
	if entries, err := os.ReadDir(hooksDir); err == nil {
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".sh") {
				fmt.Printf("  hook      %-18s %s\n", strings.TrimSuffix(e.Name(), ".sh"), filepath.Join(hooksDir, e.Name()))
			}
		}
	}
	tplDir := filepath.Join(cfg.WalConfigDir, "templates")
	if entries, err := os.ReadDir(tplDir); err == nil {
		for _, e := range entries {
			if !e.IsDir() {
				fmt.Printf("  template  %-18s %s\n", e.Name(), filepath.Join(tplDir, e.Name()))
			}
		}
	}

	if len(cfg.Integrations.Enabled) > 0 {
		fmt.Printf("\nEnabled on this OS: %s\n", strings.Join(cfg.Integrations.Enabled, ", "))
	} else {
		fmt.Println("\nEnabled on this OS: (none)")
	}
	return nil
}

func cmdCache(cfg *config.Config, args []string) error {
	prune := cfg.Cache.AutoPrune
	for _, a := range args {
		switch a {
		case "--prune":
			prune = true
		case "--no-prune":
			prune = false
		default:
			return fmt.Errorf("unknown flag %q for cache (use --prune or --no-prune)", a)
		}
	}
	if !preview.HasThumbnailer() {
		return preview.ErrNoThumbnailer
	}
	files, err := listImages(cfg)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "Caching thumbnails for %d images with %d workers...\n", len(files), cacheWorkers)
	start := time.Now()
	st := preview.WarmCache(cfg, files, cacheWorkers, os.Stderr)
	pruned := 0
	if prune {
		if n, err := preview.PruneCache(cfg, files); err == nil {
			pruned = n
		}
	}
	fmt.Printf("Done in %s: %d created, %d already cached, %d pruned, %d failed\n",
		time.Since(start).Round(time.Millisecond), st.Created, st.Cached, pruned, st.Failed)
	if st.Failed > 0 {
		return fmt.Errorf("%d thumbnails failed", st.Failed)
	}
	return nil
}
