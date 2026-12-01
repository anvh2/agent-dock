package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReplace(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	w, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if err := w.Replace("a.txt", "hello", "world"); err != nil {
		t.Fatal(err)
	}
	got, err := w.Read("a.txt")
	if err != nil || got != "world" {
		t.Fatalf("read: %q %v", got, err)
	}
	if err := w.Replace("a.txt", "hello", "again"); err == nil {
		t.Fatal("stale edit accepted")
	}
}
