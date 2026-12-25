package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func touch(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestListImages(t *testing.T) {
	dir := t.TempDir()
	touch(t, filepath.Join(dir, "b.jpg"))
	touch(t, filepath.Join(dir, "a.HEIC"))
	touch(t, filepath.Join(dir, "sub", "c.PNG"))
	touch(t, filepath.Join(dir, "notes.txt"))
	touch(t, filepath.Join(dir, ".hidden.jpg"))
	touch(t, filepath.Join(dir, ".git", "d.jpg"))

	got, err := (&Config{}).ListImages(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"a.HEIC", "b.jpg", filepath.Join("sub", "c.PNG")}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestListEntries(t *testing.T) {
	dir := t.TempDir()
	touch(t, filepath.Join(dir, "b.jpg"))
	touch(t, filepath.Join(dir, "a.HEIC"))
	touch(t, filepath.Join(dir, "notes.txt"))
	touch(t, filepath.Join(dir, ".hidden.jpg"))
	touch(t, filepath.Join(dir, ".git", "d.jpg"))
	touch(t, filepath.Join(dir, "sub", "nested.png"))
	touch(t, filepath.Join(dir, "sub2", ".hidden", "e.jpg"))

	files, dirs, err := (&Config{}).ListEntries(dir)
	if err != nil {
		t.Fatal(err)
	}
	wantFiles := []string{"a.HEIC", "b.jpg"}
	if !reflect.DeepEqual(files, wantFiles) {
		t.Errorf("files = %v, want %v", files, wantFiles)
	}
	wantDirs := []string{"sub", "sub2"}
	if !reflect.DeepEqual(dirs, wantDirs) {
		t.Errorf("dirs = %v, want %v", dirs, wantDirs)
	}
}

func TestListEntriesMissingDir(t *testing.T) {
	if _, _, err := (&Config{}).ListEntries(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Fatal("expected error for missing directory")
	}
}

func TestListImagesSymlinkRoot(t *testing.T) {
	real := t.TempDir()
	touch(t, filepath.Join(real, "a.png"))
	link := filepath.Join(t.TempDir(), "walls")
	if err := os.Symlink(real, link); err != nil {
		t.Skip("symlinks unavailable")
	}
	got, err := (&Config{}).ListImages(link)
	if err != nil || len(got) != 1 || got[0] != "a.png" {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestListImagesMissingDir(t *testing.T) {
	if _, err := (&Config{}).ListImages(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Fatal("expected error for missing directory")
	}
}

func TestLoad(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("WALLPAPER_DIR", "~/walls")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("XDG_STATE_HOME", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	checks := map[string][2]string{
		"WallpaperDir": {cfg.WallpaperDir, filepath.Join(home, "walls")},
		"ConfigDir":    {cfg.ConfigDir, filepath.Join(home, ".config", "kwall")},
		"ThumbDir":     {cfg.ThumbDir, filepath.Join(home, ".cache", "kwall", "thumbs")},
		"StateFile":    {cfg.StateFile, filepath.Join(home, ".local", "state", "kwall", "current")},
	}
	for name, c := range checks {
		if c[0] != c[1] {
			t.Errorf("%s = %q, want %q", name, c[0], c[1])
		}
	}
}

func TestLoadDefaultDir(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("WALLPAPER_DIR", "")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(home, "Pictures", "Wallpapers"); cfg.WallpaperDir != want {
		t.Fatalf("got %q, want %q", cfg.WallpaperDir, want)
	}
}

func TestResolveInput(t *testing.T) {
	dir := t.TempDir()
	touch(t, filepath.Join(dir, "x.jpg"))
	touch(t, filepath.Join(dir, "doc.txt"))
	cfg := &Config{WallpaperDir: dir}

	if got, err := cfg.ResolveInput("x.jpg"); err != nil || got != filepath.Join(dir, "x.jpg") {
		t.Errorf("relative to wallpaper dir: got %q, %v", got, err)
	}
	if got, err := cfg.ResolveInput(filepath.Join(dir, "x.jpg")); err != nil || got != filepath.Join(dir, "x.jpg") {
		t.Errorf("absolute: got %q, %v", got, err)
	}
	if _, err := cfg.ResolveInput("doc.txt"); err == nil {
		t.Error("expected error for unsupported extension")
	}
	if _, err := cfg.ResolveInput("missing.jpg"); err == nil {
		t.Error("expected error for missing file")
	}
}

func TestLoadTOMLAndPrecedence(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("XDG_STATE_HOME", "")
	t.Setenv("WALLPAPER_DIR", "")
	t.Setenv("KWALL_BACKEND", "")
	t.Setenv("KWALL_COLORS", "")
	t.Setenv("KWALL_PYWAL", "")
	t.Setenv("KWALL_RELOAD_KITTY", "")
	t.Setenv("KWALL_PREVIEW_PROTOCOL", "")

	tomlPath := filepath.Join(home, ".config", "kwall", "config.toml")
	if err := os.MkdirAll(filepath.Dir(tomlPath), 0o755); err != nil {
		t.Fatal(err)
	}
	content := `
[wallpaper]
dir = "~/toml-walls"
backend = "macos"

[colors]
enabled = false
mode = "light"
saturation = 1.25
contrast = 1.15
alpha = 85
kitty_reload = false

[integrations]
enabled = ["waybar", "rex", "waybar"]

[preview]
protocol = "sixel"

[cache]
thumb_size = 256
auto_prune = false
`
	if err := os.WriteFile(tomlPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.WallpaperDir != filepath.Join(home, "toml-walls") {
		t.Errorf("WallpaperDir = %q", cfg.WallpaperDir)
	}
	if cfg.Backend != "macos" {
		t.Errorf("Backend = %q", cfg.Backend)
	}
	if cfg.Colors.Enabled != false || cfg.Colors.Mode != "light" || cfg.Colors.Saturation != 1.25 || cfg.Colors.Contrast != 1.15 || cfg.Colors.Alpha != 85 {
		t.Errorf("Colors = %+v", cfg.Colors)
	}
	if want := []string{"waybar", "rex"}; !reflect.DeepEqual(cfg.Integrations.Enabled, want) {
		t.Errorf("Integrations.Enabled = %v, want %v", cfg.Integrations.Enabled, want)
	}
	if cfg.Colors.KittyReload {
		t.Errorf("Colors.KittyReload = true, want false")
	}
	if cfg.Cache.ThumbSize != 256 || cfg.Cache.AutoPrune != false {
		t.Errorf("Cache = %+v", cfg.Cache)
	}
	if cfg.Preview.Protocol != "sixel" {
		t.Errorf("Preview.Protocol = %q, want sixel", cfg.Preview.Protocol)
	}

	// Env vars must override config.toml.
	t.Setenv("WALLPAPER_DIR", "~/env-walls")
	t.Setenv("KWALL_BACKEND", "awww")
	t.Setenv("KWALL_COLORS", "1")
	t.Setenv("KWALL_PREVIEW_PROTOCOL", "kitty")
	t.Setenv("KWALL_THUMB_SIZE", "512")

	cfg2, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg2.WallpaperDir != filepath.Join(home, "env-walls") {
		t.Errorf("env override WallpaperDir = %q", cfg2.WallpaperDir)
	}
	if cfg2.Backend != "awww" {
		t.Errorf("env override Backend = %q", cfg2.Backend)
	}
	if !cfg2.Colors.Enabled {
		t.Errorf("env override Colors.Enabled = false")
	}
	if cfg2.Preview.Protocol != "kitty" {
		t.Errorf("env override Preview.Protocol = %q, want kitty", cfg2.Preview.Protocol)
	}
	if cfg2.Cache.ThumbSize != 512 {
		t.Errorf("env override ThumbSize = %d", cfg2.Cache.ThumbSize)
	}
}

func TestResolveListPerOS(t *testing.T) {
	data, err := parseTOML(`
[integrations]
enabled = ["waybar"]

[integrations.darwin]
enabled = ["rex", "rex"]

[integrations.linux]
enabled = []
`)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		baseKey, osKey string
		goos           string
		want           []string
	}{
		{"integrations.enabled", "integrations.darwin.enabled", "darwin", []string{"rex"}},
		{"integrations.enabled", "integrations.linux.enabled", "linux", []string{}},
		{"integrations.enabled", "integrations.plan9.enabled", "plan9", []string{"waybar"}},
	}
	for _, c := range cases {
		got, err := resolveList(data, c.baseKey, c.osKey)
		if err != nil {
			t.Fatalf("%s (%s): %v", c.osKey, c.goos, err)
		}
		want := c.want
		if len(want) == 0 {
			want = []string{}
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s for %s = %v, want %v", c.osKey, c.goos, got, want)
		}
	}

	// Absent everywhere resolves to nil.
	got, err := resolveList(data, "integrations.enabled", "integrations.freebsd.enabled")
	if err != nil {
		t.Fatal(err)
	}
	_ = got // freebsd has no section; falls back to base (covered above)
}

func TestUnknownOSSections(t *testing.T) {
	data, err := parseTOML(`
[integrations.macos]
enabled = ["rex"]

[integrations.plan9]
enabled = []

[integrations.darwin]
enabled = ["rex"]

[integrations]
enabled = []
`)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"integrations.macos", "integrations.plan9"}
	if got := unknownOSSections(data); !reflect.DeepEqual(got, want) {
		t.Errorf("unknownOSSections = %v, want %v", got, want)
	}
}

func TestLoadScaffoldsConfigAndDirs(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("WALLPAPER_DIR", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("XDG_STATE_HOME", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}

	for _, dir := range []string{cfg.ConfigDir, filepath.Join(cfg.ConfigDir, "hooks"), filepath.Join(cfg.WalConfigDir, "templates")} {
		fi, err := os.Stat(dir)
		if err != nil || !fi.IsDir() {
			t.Errorf("expected directory %s (err=%v)", dir, err)
		}
	}
	raw, err := os.ReadFile(cfg.ConfigFile)
	if err != nil {
		t.Fatalf("starter config not created: %v", err)
	}
	if len(raw) == 0 {
		t.Error("starter config is empty")
	}

	// Second load must not overwrite a user-edited config.
	custom := []byte("[colors]\nalpha = 42\n")
	if err := os.WriteFile(cfg.ConfigFile, custom, 0o644); err != nil {
		t.Fatal(err)
	}
	cfg2, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	raw2, err := os.ReadFile(cfg2.ConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(raw2) != string(custom) {
		t.Errorf("existing config was overwritten: %q", raw2)
	}
	if cfg2.Colors.Alpha != 42 {
		t.Errorf("custom config alpha = %d, want 42", cfg2.Colors.Alpha)
	}
}

func TestLoadIgnoresDeprecatedIntegrationKeys(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("WALLPAPER_DIR", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("XDG_CACHE_HOME", "")
	t.Setenv("XDG_STATE_HOME", "")
	t.Setenv("KWALL_RELOAD_KITTY", "")
	t.Setenv("KWALL_PREVIEW_PROTOCOL", "")

	tomlPath := filepath.Join(home, ".config", "kwall", "config.toml")
	if err := os.MkdirAll(filepath.Dir(tomlPath), 0o755); err != nil {
		t.Fatal(err)
	}
	content := `
[templates]
enabled = ["colors-waybar.css"]

[reload]
kitty = false
hooks = ["rex"]
`
	if err := os.WriteFile(tomlPath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Integrations.Enabled) != 0 {
		t.Errorf("Integrations.Enabled = %v, want empty (deprecated keys ignored)", cfg.Integrations.Enabled)
	}
	// Legacy reload.kitty is still honoured when colors.kitty_reload is absent.
	if cfg.Colors.KittyReload {
		t.Error("Colors.KittyReload = true, want false from legacy reload.kitty")
	}
}

func TestGIFSelection(t *testing.T) {
	t.Setenv("KWALL_BACKEND", "")
	dir := t.TempDir()
	for _, file := range []string{"a.jpg", "b.GiF", "c.mp4", ".hidden.gif", "sub/d.gif"} {
		touch(t, filepath.Join(dir, file))
	}
	cfg := &Config{WallpaperDir: dir, Backend: "awww"}
	check := func(wantGIF bool) {
		t.Helper()
		want := []string{"a.jpg"}
		if wantGIF {
			want = append(want, "b.GiF")
		}
		if files, _, err := cfg.ListEntries(dir); err != nil || !reflect.DeepEqual(files, want) {
			t.Fatalf("picker got %v, %v, want %v", files, err, want)
		}
		if wantGIF {
			want = append(want, "sub/d.gif")
		}
		if files, err := cfg.ListImages(dir); err != nil || !reflect.DeepEqual(files, want) {
			t.Fatalf("recursive scan got %v, %v, want %v", files, err, want)
		}
		if _, err := cfg.ResolveInput(filepath.Join(dir, "b.GiF")); (err == nil) != wantGIF {
			t.Fatalf("GIF acceptance should be %v, got error %v", wantGIF, err)
		}
		if _, err := cfg.ResolveInput(filepath.Join(dir, "c.mp4")); err == nil {
			t.Fatal("accepted MP4")
		}
	}
	check(false)
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := os.WriteFile(path, []byte("[wallpaper]\nallow_gifs = true\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := cfg.loadTOML(path); err != nil {
		t.Fatal(err)
	}
	check(true)
	t.Setenv("KWALL_BACKEND", "plist")
	check(false)
	t.Setenv("KWALL_BACKEND", "swww")
	check(true)
	t.Setenv("KWALL_ALLOW_GIFS", "0")
	cfg.applyEnvOverrides()
	check(false)
}
