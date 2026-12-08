package ui

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCreateUniqueDoesNotOverwrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "flow.txt")

	first, firstName, err := createUnique(path)
	if err != nil {
		t.Fatal(err)
	}
	_ = first.Close()
	second, secondName, err := createUnique(path)
	if err != nil {
		t.Fatal(err)
	}
	_ = second.Close()

	if firstName != path || secondName == path {
		t.Fatalf("names = %q / %q, want distinct paths", firstName, secondName)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("original export was replaced: %v", err)
	}
}

func TestStripANSISeqRemovesCSISequences(t *testing.T) {
	for in, want := range map[string]string{
		"\x1b[31mred\x1b[0m":                    "red",
		"\x1b[38;2;255;0;0mbright\x1b[0m plain": "bright plain",
		"no escapes":                            "no escapes",
		"trailing\x1b":                          "trailing",
		"\x1b[31":                               "",
	} {
		if got := stripANSISeq(in); got != want {
			t.Errorf("stripANSISeq(%q) = %q, want %q", in, got, want)
		}
	}
}
