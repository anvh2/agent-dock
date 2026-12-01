package workspace

import "testing"

func TestCreate(t *testing.T) {
	w, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if err := w.Create("new.txt", "original"); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"new.txt", "../outside"} {
		if err := w.Create(path, "overwrite"); err == nil {
			t.Fatalf("unexpected creation: %s", path)
		}
	}
	content, err := w.Read("new.txt")
	if err != nil || content != "original" {
		t.Fatalf("read: %q %v", content, err)
	}
}
