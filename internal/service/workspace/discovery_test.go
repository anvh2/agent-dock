package workspace

import "testing"

func TestDiscovery(t *testing.T) {
	w, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	if err := w.Create("main.go", "package main\n"); err != nil {
		t.Fatal(err)
	}
	list, err := w.List()
	if err != nil || len(list.Paths) != 1 || list.Paths[0] != "main.go" {
		t.Fatalf("list: %+v %v", list, err)
	}
	result, err := w.Search("package")
	if err != nil || len(result.Matches) != 1 || result.Matches[0].Line != 1 {
		t.Fatalf("search: %+v %v", result, err)
	}
}
