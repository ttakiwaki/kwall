package wallpaper

import (
	"path/filepath"
	"strings"
	"testing"

	"kwall/internal/config"
)

func TestOsascriptArgsKeepsPathOutOfScript(t *testing.T) {
	nasty := `/Users/me/Pictures/Wallpapers/it's "quoted" \ ünï.png`
	args := osascriptArgs(nasty)
	if args[len(args)-1] != nasty {
		t.Fatal("path must be passed as the final argv entry")
	}
	for _, a := range args[:len(args)-1] {
		if strings.Contains(a, "quoted") {
			t.Fatalf("path leaked into script text: %q", a)
		}
	}
}

func TestStateRoundTrip(t *testing.T) {
	cfg := &config.Config{StateFile: filepath.Join(t.TempDir(), "state", "current")}

	if got, err := ReadCurrent(cfg); err != nil || got != "" {
		t.Fatalf("empty state: got %q, %v", got, err)
	}
	if err := WriteCurrent(cfg, "/a/b.jpg"); err != nil {
		t.Fatal(err)
	}
	if got, err := ReadCurrent(cfg); err != nil || got != "/a/b.jpg" {
		t.Fatalf("got %q, %v", got, err)
	}
}
