package fzf

import (
	"strings"
	"testing"
)

func TestShellQuote(t *testing.T) {
	cases := map[string]string{
		"/usr/local/bin/kwall": "'/usr/local/bin/kwall'",
		"/with space/kwall":    "'/with space/kwall'",
		"/it's/kwall":          `'/it'\''s/kwall'`,
	}
	for in, want := range cases {
		if got := shellQuote(in); got != want {
			t.Errorf("shellQuote(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestArgs(t *testing.T) {
	args := Args("/opt/my kwall/kwall", "")
	joined := strings.Join(args, " ")
	for _, want := range []string{
		"--ansi", "--cycle", "--layout=reverse", "--border=rounded",
		"--prompt=Wallpaper > ", "--preview-window=right:65%:noborder",
		"--preview='/opt/my kwall/kwall' preview {2}",
		"--delimiter=\t", "--with-nth=1", "--accept-nth=2",
		"--color=header:4",
		"--no-input", "--print-query",
		"j:transform:",
		`put(j)`,
		"h:transform:",
		"ignore",
		"/:transform:",
		"show-input+enable-search",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("args missing %q: %v", want, args)
		}
	}
}

func TestArgsNestedHasUpBinding(t *testing.T) {
	args := Args("kwall", "holiday/2024")
	joined := strings.Join(args, " ")
	if !strings.Contains(joined, upQuery) || !strings.Contains(joined, "accept") {
		t.Fatalf("nested args should contain the go-up marker action: %v", args)
	}
	if !strings.Contains(joined, "Wallpapers/holiday/2024") {
		t.Fatalf("header should show the current folder: %v", args)
	}
}

func TestParseOutput(t *testing.T) {
	cases := []struct {
		out  string
		want string
		err  bool
	}{
		{"\na.jpg\n", "a.jpg", false},
		{"holiday\nsub/a.jpg\n", "sub/a.jpg", false},
		{upQuery + "\nfolder/\n", UpEntry, false},
		{"", "", true},
		{"query\n", "", true},
	}
	for _, c := range cases {
		got, err := parseOutput(c.out)
		if (err != nil) != c.err {
			t.Errorf("parseOutput(%q) err = %v, want error %v", c.out, err, c.err)
			continue
		}
		if got != c.want {
			t.Errorf("parseOutput(%q) = %q, want %q", c.out, got, c.want)
		}
	}
}

func TestNavOrInput(t *testing.T) {
	got := navOrInput("j", "down")
	for _, want := range []string{`FZF_INPUT_STATE`, `put(j)`, `down`} {
		if !strings.Contains(got, want) {
			t.Errorf("navOrInput missing %q: %s", want, got)
		}
	}
}
