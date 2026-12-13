package colors

import (
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kwall/internal/config"
)

func writeTestPNG(t *testing.T, path string, bright bool) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 120, 120))
	bands := []color.RGBA{
		{20, 24, 40, 255},
		{200, 70, 90, 255},
		{60, 180, 120, 255},
		{70, 130, 220, 255},
		{210, 160, 50, 255},
		{160, 90, 200, 255},
	}
	if bright {
		bands[0] = color.RGBA{235, 240, 248, 255}
	}
	for y := 0; y < 120; y++ {
		c := bands[(y/20)%len(bands)]
		for x := 0; x < 120; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestExtractModesAndContrast(t *testing.T) {
	dir := t.TempDir()
	darkImg := filepath.Join(dir, "dark.png")
	lightImg := filepath.Join(dir, "light.png")
	writeTestPNG(t, darkImg, false)
	writeTestPNG(t, lightImg, true)

	pDark, err := Extract(darkImg, "/walls/dark.png", Options{Mode: "dark", Saturation: 1.0, Contrast: 1.0, Alpha: 85})
	if err != nil {
		t.Fatal(err)
	}
	if pDark.Wallpaper != "/walls/dark.png" || pDark.Alpha != 85 {
		t.Fatalf("metadata mismatch: %+v", pDark)
	}
	if relLuminance(pDark.Background) >= relLuminance(pDark.Foreground) {
		t.Fatalf("dark mode bg (%s) should be darker than fg (%s)", pDark.Background.Hex(), pDark.Foreground.Hex())
	}
	if contrastRatio(pDark.Foreground, pDark.Background) < 4.5 {
		t.Fatalf("insufficient fg/bg contrast in dark mode")
	}

	pLight, err := Extract(lightImg, "", Options{Mode: "light", Saturation: 1.1, Contrast: 1.0, Alpha: 100})
	if err != nil {
		t.Fatal(err)
	}
	if relLuminance(pLight.Background) <= relLuminance(pLight.Foreground) {
		t.Fatalf("light mode bg (%s) should be brighter than fg (%s)", pLight.Background.Hex(), pLight.Foreground.Hex())
	}
	if contrastRatio(pLight.Foreground, pLight.Background) < 4.5 {
		t.Fatalf("insufficient fg/bg contrast in light mode")
	}

	pAuto, err := Extract(darkImg, "", Options{Mode: "auto"})
	if err != nil {
		t.Fatal(err)
	}
	if pAuto.Alpha != 100 {
		t.Fatalf("default alpha = %d, want 100", pAuto.Alpha)
	}
}

func TestReplacerModifiersAndRenderAll(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, `wall "1".png`)
	writeTestPNG(t, imgPath, false)

	walCfg := filepath.Join(dir, "config", "wal")
	walCache := filepath.Join(dir, "cache", "wal")
	userTplDir := filepath.Join(walCfg, "templates")
	if err := os.MkdirAll(userTplDir, 0o755); err != nil {
		t.Fatal(err)
	}
	customTpl := "hex={color1}\nstrip={color1.strip}\nrgb={color1.rgb}\nrgba={color1.rgba}\nxrgba={color1.xrgba}\nwp={wallpaper}\n"
	if err := os.WriteFile(filepath.Join(userTplDir, "custom.conf"), []byte(customTpl), 0o644); err != nil {
		t.Fatal(err)
	}
	// Present but unlisted: must not render.
	if err := os.WriteFile(filepath.Join(userTplDir, "unlisted.conf"), []byte("x={color1}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Listed but with an unreplaced placeholder: must be skipped.
	if err := os.WriteFile(filepath.Join(userTplDir, "bad.conf"), []byte("x={color1.strp}\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{
		WalConfigDir: walCfg,
		WalCacheDir:  walCache,
		Colors: config.ColorsConfig{
			Enabled:    true,
			Mode:       "dark",
			Saturation: 1.0,
			Contrast:   1.0,
			Alpha:      85,
		},
	}
	templateNames := []string{"custom.conf", "missing.conf", "bad.conf", "colors.sh", "../evil.conf", "custom.conf"}

	p, err := Extract(imgPath, imgPath, Options{
		Mode:       cfg.Colors.Mode,
		Saturation: cfg.Colors.Saturation,
		Contrast:   cfg.Colors.Contrast,
		Alpha:      cfg.Colors.Alpha,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := RenderAll(cfg, p, templateNames); err != nil {
		t.Fatal(err)
	}

	expectedFiles := []string{
		"colors.sh",
		"colors.json",
		"colors-kitty.conf",
		"colors",
		"sequences",
		"custom.conf",
	}
	for _, name := range expectedFiles {
		data, err := os.ReadFile(filepath.Join(walCache, name))
		if err != nil {
			t.Fatalf("missing rendered file %s: %v", name, err)
		}
		if name != "sequences" && strings.Contains(string(data), "{color") {
			t.Errorf("unreplaced placeholder in %s", name)
		}
	}
	for _, name := range []string{"unlisted.conf", "bad.conf", "missing.conf", "evil.conf"} {
		if _, err := os.Stat(filepath.Join(walCache, name)); !os.IsNotExist(err) {
			t.Errorf("%s should not have been rendered (err=%v)", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(walCache, "..", "evil.conf")); !os.IsNotExist(err) {
		t.Errorf("traversal template escape should not have been written (err=%v)", err)
	}

	// Verify colors.json is valid JSON even with quotes in wallpaper path.
	jsonBytes, err := os.ReadFile(filepath.Join(walCache, "colors.json"))
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(jsonBytes, &parsed); err != nil {
		t.Fatalf("invalid colors.json: %v\n%s", err, jsonBytes)
	}
	if parsed["wallpaper"] != imgPath {
		t.Errorf("colors.json wallpaper = %v, want %q", parsed["wallpaper"], imgPath)
	}

	// Verify custom template modifiers.
	customOut, err := os.ReadFile(filepath.Join(walCache, "custom.conf"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(customOut)
	if !strings.Contains(s, "hex=#") || !strings.Contains(s, "rgba=") || !strings.Contains(s, ",0.85") || !strings.Contains(s, "/d9") {
		t.Errorf("unexpected custom template output:\n%s", s)
	}

	// The plain core output is pywal's format exactly: 16 hex lines.
	plain, err := os.ReadFile(filepath.Join(walCache, "colors"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(plain)), "\n")
	if len(lines) != 16 {
		t.Fatalf("plain colors has %d lines, want 16:\n%s", len(lines), plain)
	}
	for i, line := range lines {
		if line != p.Colors[i].Hex() {
			t.Errorf("plain colors line %d = %q, want %q", i, line, p.Colors[i].Hex())
		}
	}
}

func TestParseProcUnixKittySockets(t *testing.T) {
	data := "Num       RefCount Protocol Flags    Type  St Inode Path\n" +
		"ffff8800: 00000002 00000000 00010000 0001 01  11111 /tmp/mykitty-4524\n" +
		"ffff8801: 00000002 00000000 00010000 0001 01  22222 @kitty-5125-abcdef\n" +
		"ffff8802: 00000002 00000000 00010000 0001 01  33333 /run/user/1000/bus\n" +
		"ffff8803: 00000002 00000000 00010000 0001 01  44444 /run/user/1000/wayland-1\n" +
		"short line\n"
	got := parseProcUnixKittySockets(data)
	want := []string{"unix:/tmp/mykitty-4524", "unix:@kitty-5125-abcdef"}
	if len(got) != len(want) {
		t.Fatalf("parseProcUnixKittySockets = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("target[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestKittySocketTargetsIncludesEnv(t *testing.T) {
	// Isolate socket discovery from the host: point TMPDIR and
	// XDG_RUNTIME_DIR at empty temp dirs so only the env target remains
	// (plus any Linux abstract sockets, which we filter out).
	t.Setenv("KITTY_LISTEN_ON", "unix:/tmp/mykitty-test-1234")
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	t.Setenv("TMPDIR", t.TempDir())

	found := false
	for _, target := range kittySocketTargets() {
		if target == "unix:/tmp/mykitty-test-1234" {
			found = true
		}
	}
	if !found {
		t.Errorf("KITTY_LISTEN_ON target missing from kittySocketTargets() = %v", kittySocketTargets())
	}
}

func TestReloadKittyBroadcastsToDiscoveredSockets(t *testing.T) {
	// Short path: unix socket paths are length-limited (~104 chars).
	dir, err := os.MkdirTemp("/tmp", "kwtest-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	walCache := filepath.Join(dir, "wal")
	if err := os.MkdirAll(walCache, 0o755); err != nil {
		t.Fatal(err)
	}
	conf := filepath.Join(walCache, "colors-kitty.conf")
	if err := os.WriteFile(conf, []byte("background #000000\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// A real unix socket named like a kitty listen socket, discovered via
	// the TMPDIR glob and deduplicated against $KITTY_LISTEN_ON.
	sockPath := filepath.Join(dir, "mykitty-9999")
	ln, err := net.Listen("unix", sockPath)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	binDir := t.TempDir()
	logFile := filepath.Join(t.TempDir(), "log")
	stub := "#!/bin/sh\necho \"$@\" >> \"" + logFile + "\"\n"
	if err := os.WriteFile(filepath.Join(binDir, "kitten"), []byte(stub), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("TMPDIR", dir)
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	t.Setenv("KITTY_LISTEN_ON", "unix:"+sockPath)

	reloadKitty(&config.Config{WalCacheDir: walCache})

	raw, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("stub kitten never invoked: %v", err)
	}
	want := "--to unix:" + sockPath + " set-colors --all --configured " + conf
	if n := strings.Count(string(raw), want); n != 1 {
		t.Errorf("kitten invoked %d times with %q, want exactly 1 (log:\n%s)", n, want, raw)
	}
}

func TestBuiltinTemplatesRender(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "wall.png")
	writeTestPNG(t, imgPath, false)

	// Built-in templates must render with no user files present at all:
	// nothing is copied into the wal config dir here.
	srcDir := filepath.Join("..", "..", "assets", "templates")
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) == 0 {
		t.Fatal("no built-in templates found")
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}

	walCfg := filepath.Join(dir, "config", "wal")
	walCache := filepath.Join(dir, "cache", "wal")
	cfg := &config.Config{
		WalConfigDir: walCfg,
		WalCacheDir:  walCache,
		Colors:       config.ColorsConfig{Enabled: true, Mode: "dark", Saturation: 1.0, Contrast: 1.0, Alpha: 100},
	}
	p, err := Extract(imgPath, imgPath, Options{Mode: "dark", Saturation: 1.0, Contrast: 1.0, Alpha: 100})
	if err != nil {
		t.Fatal(err)
	}
	if err := RenderAll(cfg, p, names); err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(walCache, name))
		if err != nil {
			t.Errorf("built-in template %s did not render: %v", name, err)
			continue
		}
		if hasLeftoverPlaceholder(string(data)) {
			t.Errorf("built-in template %s has unreplaced placeholders", name)
		}
	}
}

func TestRenderAllUserTemplateOverridesBuiltin(t *testing.T) {
	dir := t.TempDir()
	imgPath := filepath.Join(dir, "wall.png")
	writeTestPNG(t, imgPath, false)

	walCfg := filepath.Join(dir, "config", "wal")
	walCache := filepath.Join(dir, "cache", "wal")
	userTplDir := filepath.Join(walCfg, "templates")
	if err := os.MkdirAll(userTplDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Same filename as a built-in template; the user copy must win.
	custom := "/* user override */\n@define-color color0 {color0};\n"
	if err := os.WriteFile(filepath.Join(userTplDir, "colors-waybar.css"), []byte(custom), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		WalConfigDir: walCfg,
		WalCacheDir:  walCache,
		Colors:       config.ColorsConfig{Enabled: true, Mode: "dark", Saturation: 1.0, Contrast: 1.0, Alpha: 100},
	}
	p, err := Extract(imgPath, imgPath, Options{Mode: "dark", Saturation: 1.0, Contrast: 1.0, Alpha: 100})
	if err != nil {
		t.Fatal(err)
	}
	if err := RenderAll(cfg, p, []string{"colors-waybar.css"}); err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile(filepath.Join(walCache, "colors-waybar.css"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "user override") {
		t.Errorf("built-in template won over user copy:\n%s", out)
	}
}
