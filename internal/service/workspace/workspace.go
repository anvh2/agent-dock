package workspace

import (
	"errors"
	"io"
	"os"
	"path/filepath"
)

const maxFileSize = 256 * 1024

type Workspace struct {
	root *os.Root
}

func Open(path string) (*Workspace, error) {
	if path == "" {
		return nil, errors.New("workspace is required")
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(absolute)
	if err != nil {
		return nil, err
	}
	return &Workspace{root: root}, nil
}

func (w *Workspace) Close() error {
	return w.root.Close()
}

func (w *Workspace) Read(path string) (string, error) {
	if !filepath.IsLocal(path) {
		return "", errors.New("workspace-relative path required")
	}
	file, err := w.root.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("regular file required")
	}
	data, err := io.ReadAll(io.LimitReader(file, maxFileSize+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxFileSize {
		return "", errors.New("file exceeds size limit")
	}
	return string(data), nil
}
