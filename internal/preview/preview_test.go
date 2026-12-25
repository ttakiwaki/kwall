package preview

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"kwall/internal/config"
)

func TestIcatArgs(t *testing.T) {
	got := IcatArgs("/img.jpg", "80", "24", true)
	want := []string{
		"icat", "--clear", "--stdin=no", "--transfer-mode=memory",
		"--unicode-placeholder", "--scale-up", "--place=80x24@0x0", "/img.jpg",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	got = IcatArgs("/img.jpg", "", "", false)
	want = []string{"icat", "--clear", "--stdin=no", "--transfer-mode=memory", "--scale-up", "/img.jpg"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestChafaArgs(t *testing.T) {
	got := ChafaArgs("/img.jpg", "80", "24", false)
	want := []string{
		"--format=sixels", "--animate=off", "--polite=on", "--dither=diffusion",
		"--probe=off", "--size=80x24", "/img.jpg",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	got = ChafaArgs("/img.jpg", "", "", true)
	want = []string{
		"--format=sixels", "--animate=off", "--polite=on", "--dither=diffusion", "/img.jpg",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestDetectProtocol(t *testing.T) {
	// Stub chafa in PATH when needed.
	withChafa := t.TempDir()
	if err := os.WriteFile(filepath.Join(withChafa, "chafa"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	noChafa := t.TempDir()

	// Explicit override wins over everything.
	t.Setenv("KWALL_PREVIEW_PROTOCOL", "sixel")
	t.Setenv("KITTY_WINDOW_ID", "1")
	if got := DetectProtocol(&config.Config{}); got != ProtocolSixel {
		t.Fatalf("explicit env = %q, want %q", got, ProtocolSixel)
	}

	// Config override wins in auto detection when env is unset.
	t.Setenv("KWALL_PREVIEW_PROTOCOL", "")
	if got := DetectProtocol(&config.Config{Preview: config.PreviewConfig{Protocol: "none"}}); got != ProtocolNone {
		t.Fatalf("explicit config = %q, want %q", got, ProtocolNone)
	}

	// Auto prefers Kitty over TERM=foot.
	t.Setenv("KITTY_WINDOW_ID", "1")
	t.Setenv("TERM", "foot")
	t.Setenv("TERM_PROGRAM", "")
	t.Setenv("PATH", withChafa)
	if got := DetectProtocol(&config.Config{}); got != ProtocolKitty {
		t.Fatalf("kitty priority = %q, want %q", got, ProtocolKitty)
	}

	// Auto picks sixel in foot when chafa is installed.
	t.Setenv("KITTY_WINDOW_ID", "")
	t.Setenv("TERM", "foot-extra")
	t.Setenv("PATH", withChafa)
	if got := DetectProtocol(&config.Config{}); got != ProtocolSixel {
		t.Fatalf("foot with chafa = %q, want %q", got, ProtocolSixel)
	}

	// Auto picks sixel via TERM_PROGRAM=WezTerm.
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("TERM_PROGRAM", "WezTerm")
	if got := DetectProtocol(&config.Config{}); got != ProtocolSixel {
		t.Fatalf("wezterm with chafa = %q, want %q", got, ProtocolSixel)
	}

	// Auto falls back to none when chafa is missing.
	t.Setenv("TERM", "foot")
	t.Setenv("TERM_PROGRAM", "")
	t.Setenv("PATH", noChafa)
	if got := DetectProtocol(&config.Config{}); got != ProtocolNone {
		t.Fatalf("foot without chafa = %q, want %q", got, ProtocolNone)
	}

	// Unknown terminal in auto mode falls back to none.
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("PATH", withChafa)
	if got := DetectProtocol(&config.Config{}); got != ProtocolNone {
		t.Fatalf("unknown term = %q, want %q", got, ProtocolNone)
	}
}

func TestRenderSixel(t *testing.T) {
	cfg, _ := newTestConfig(t)
	logFile := filepath.Join(t.TempDir(), "chafa.args")
	bin := t.TempDir()
	script := "#!/bin/sh\nprintf '%s\\n' \"$@\" > " + logFile + "\n"
	if err := os.WriteFile(filepath.Join(bin, "chafa"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("KITTY_WINDOW_ID", "")
	t.Setenv("KWALL_PREVIEW_PROTOCOL", "sixel")
	t.Setenv("KWALL_PICK_DIR", "")
	t.Setenv("FZF_PREVIEW_COLUMNS", "80")
	t.Setenv("FZF_PREVIEW_LINES", "24")

	if err := Render(cfg, "a.jpg"); err != nil {
		t.Fatalf("Render sixel failed: %v", err)
	}
	raw, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("chafa stub was not called: %v", err)
	}
	got := strings.Split(strings.TrimSpace(string(raw)), "\n")
	want := ChafaArgs(filepath.Join(cfg.WallpaperDir, "a.jpg"), "80", "24", false)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("chafa args = %v, want %v", got, want)
	}

	// Explicit sixel without chafa returns an error.
	t.Setenv("PATH", t.TempDir())
	if err := Render(cfg, "a.jpg"); err == nil {
		t.Fatal("expected error when chafa is missing for explicit sixel protocol")
	}
}

func TestPreviewTarget(t *testing.T) {
	cfg := &config.Config{WallpaperDir: "/walls"}

	t.Setenv("KWALL_PICK_DIR", "")
	if got, want := previewTarget(cfg, "sub/a.jpg"), filepath.Join("/walls", "sub/a.jpg"); got != want {
		t.Errorf("root target = %q, want %q", got, want)
	}

	t.Setenv("KWALL_PICK_DIR", "sub")
	if got, want := previewTarget(cfg, "a.jpg"), filepath.Join("/walls", "sub/a.jpg"); got != want {
		t.Errorf("nested target = %q, want %q", got, want)
	}
}

// installFakeSips puts a stub `sips` first in PATH that writes its --out file.
func installFakeSips(t *testing.T) {
	t.Helper()
	bin := t.TempDir()
	script := "#!/bin/sh\nfor last; do :; done\necho thumb > \"$last\"\n"
	if err := os.WriteFile(filepath.Join(bin, "sips"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// installOnlyTools makes PATH contain nothing but stub tools that write their
// own name into the output file (the last argument), so the test is hermetic
// on any OS regardless of what is really installed.
func installOnlyTools(t *testing.T, names ...string) {
	t.Helper()
	bin := t.TempDir()
	for _, n := range names {
		script := "#!/bin/sh\nfor last; do :; done\necho " + n + " > \"$last\"\n"
		if err := os.WriteFile(filepath.Join(bin, n), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
}

func TestThumbToolSelection(t *testing.T) {
	cases := []struct {
		tools []string
		want  string
	}{
		{[]string{"sips", "magick", "ffmpeg"}, "sips"},
		{[]string{"magick", "convert", "ffmpeg"}, "magick"},
		{[]string{"convert", "ffmpeg"}, "convert"},
		{[]string{"ffmpeg"}, "ffmpeg"},
	}
	for _, c := range cases {
		installOnlyTools(t, c.tools...)
		cfg, img := newTestConfig(t)
		thumb, _, err := EnsureThumb(cfg, img)
		if err != nil {
			t.Fatalf("%v: %v", c.tools, err)
		}
		b, _ := os.ReadFile(thumb)
		if got := strings.TrimSpace(string(b)); got != c.want {
			t.Errorf("tools %v: used %q, want %q", c.tools, got, c.want)
		}
	}
}

func TestNoThumbnailer(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if HasThumbnailer() {
		t.Fatal("HasThumbnailer should be false")
	}
	cfg, img := newTestConfig(t)
	if _, _, err := EnsureThumb(cfg, img); !errors.Is(err, ErrNoThumbnailer) {
		t.Fatalf("got %v, want ErrNoThumbnailer", err)
	}
}

func TestImageMagickArgs(t *testing.T) {
	got := imageMagickArgs("/in.heic", "/out.jpg")
	want := []string{"/in.heic[0]", "-auto-orient", "-resize", "1000x1000>", "-quality", "85", "/out.jpg"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func newTestConfig(t *testing.T) (*config.Config, string) {
	t.Helper()
	wd := t.TempDir()
	img := filepath.Join(wd, "a.jpg")
	if err := os.WriteFile(img, []byte("img"), 0o644); err != nil {
		t.Fatal(err)
	}
	return &config.Config{WallpaperDir: wd, ThumbDir: filepath.Join(t.TempDir(), "thumbs")}, img
}

func TestThumbPathDependsOnMtime(t *testing.T) {
	cfg, img := newTestConfig(t)
	p1, err := ThumbPath(cfg, img)
	if err != nil {
		t.Fatal(err)
	}
	p1b, _ := ThumbPath(cfg, img)
	if p1 != p1b {
		t.Fatal("thumb path should be stable")
	}
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(img, later, later); err != nil {
		t.Fatal(err)
	}
	p2, _ := ThumbPath(cfg, img)
	if p1 == p2 {
		t.Fatal("thumb path should change when mtime changes")
	}
}

func TestEnsureThumb(t *testing.T) {
	installFakeSips(t)
	cfg, img := newTestConfig(t)

	thumb, created, err := EnsureThumb(cfg, img)
	if err != nil || !created {
		t.Fatalf("first call: created=%v err=%v", created, err)
	}
	if _, err := os.Stat(thumb); err != nil {
		t.Fatalf("thumbnail missing: %v", err)
	}
	if _, created, err := EnsureThumb(cfg, img); err != nil || created {
		t.Fatalf("second call should hit cache: created=%v err=%v", created, err)
	}

	entries, _ := os.ReadDir(cfg.ThumbDir)
	if len(entries) != 1 {
		t.Fatalf("expected exactly one file in cache (no temp leftovers), got %d", len(entries))
	}
}

func TestWarmCache(t *testing.T) {
	installFakeSips(t)
	cfg, _ := newTestConfig(t)
	var files []string
	for _, n := range []string{"b.jpg", "c.png", "d.heic"} {
		if err := os.WriteFile(filepath.Join(cfg.WallpaperDir, n), []byte(n), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	files = []string{"a.jpg", "b.jpg", "c.png", "d.heic", "missing.jpg"}

	var log bytes.Buffer
	st := WarmCache(cfg, files, 4, &log)
	if st.Created != 4 || st.Failed != 1 || st.Cached != 0 {
		t.Fatalf("unexpected stats: %+v (log: %s)", st, log.String())
	}
	st = WarmCache(cfg, files[:4], 4, &log)
	if st.Cached != 4 || st.Created != 0 {
		t.Fatalf("second run should be all cached: %+v", st)
	}
}

func TestPruneCacheAndCustomThumbSize(t *testing.T) {
	installFakeSips(t)
	cfg, img := newTestConfig(t)
	p1000, err := ThumbPath(cfg, img)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Cache.ThumbSize = 256
	p256, err := ThumbPath(cfg, img)
	if err != nil {
		t.Fatal(err)
	}
	if p1000 == p256 {
		t.Fatal("thumb path should vary with custom ThumbSize")
	}

	if _, _, err := EnsureThumb(cfg, img); err != nil {
		t.Fatal(err)
	}
	stale := filepath.Join(cfg.ThumbDir, "deadbeef.jpg")
	if err := os.WriteFile(stale, []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	removed, err := PruneCache(cfg, []string{"a.jpg"})
	if err != nil {
		t.Fatal(err)
	}
	if removed != 1 {
		t.Fatalf("removed = %d, want 1", removed)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("stale thumbnail was not pruned")
	}
	if _, err := os.Stat(p256); err != nil {
		t.Fatalf("active thumbnail was pruned: %v", err)
	}
}
