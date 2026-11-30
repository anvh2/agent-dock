package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWorkspaceRead(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "hello.txt"), []byte("hello"), 0600); err != nil {
		t.Fatal(err)
	}
	workspace, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer workspace.Close()

	content, err := workspace.Read("hello.txt")
	if err != nil || content != "hello" {
		t.Fatalf("read: %q, %v", content, err)
	}
	for _, path := range []string{"../outside", "/etc/passwd", "."} {
		if _, err := workspace.Read(path); err == nil {
			t.Fatalf("expected rejection: %s", path)
		}
	}
}

func TestWorkspaceRejectsEscapingSymlink(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(outside, []byte("secret"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "link")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	workspace, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer workspace.Close()
	if _, err := workspace.Read("link"); err == nil {
		t.Fatal("escaping symlink was accepted")
	}
}
