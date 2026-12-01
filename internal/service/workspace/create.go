package workspace

import (
	"errors"
	"os"
	"path/filepath"
)

func (w *Workspace) Create(path, content string) error {
	if !filepath.IsLocal(path) || len(content) > maxFileSize {
		return errors.New("invalid path or content size")
	}
	editMu.Lock()
	defer editMu.Unlock()
	file, err := w.root.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, err = file.WriteString(content)
	closeErr := file.Close()
	if err != nil || closeErr != nil {
		return errors.Join(err, closeErr, w.root.Remove(path))
	}
	return nil
}
