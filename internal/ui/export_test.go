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
