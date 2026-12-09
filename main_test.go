package main

import (
	"reflect"
	"testing"

	"kwall/internal/fzf"
)

func TestPickerRows(t *testing.T) {
	got := pickerRows("", []string{"a.jpg"}, []string{"folder"})
	want := []string{
		imageIcon + "  a.jpg\ta.jpg",
		folderIcon + "  folder/\tfolder/",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("root rows = %v, want %v", got, want)
	}

	got = pickerRows("sub", []string{"b.jpg"}, []string{"inner"})
	want = []string{
		imageIcon + "  b.jpg\tb.jpg",
		folderIcon + "  inner/\tinner/",
		upIcon + "  " + fzf.UpEntry + "\t" + fzf.UpEntry,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("nested rows = %v, want %v", got, want)
	}
}

func TestParentRel(t *testing.T) {
	cases := map[string]string{
		"":           "",
		"sub":        "",
		"sub/deeper": "sub",
		"a/b/c":      "a/b",
	}
	for in, want := range cases {
		if got := parentRel(in); got != want {
			t.Errorf("parentRel(%q) = %q, want %q", in, got, want)
		}
	}
}
