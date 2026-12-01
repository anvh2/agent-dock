package workspace

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var editMu sync.Mutex

// Replace applies a single exact textual replacement to an existing file.
func (w *Workspace) Replace(path, old, replacement string) error {
	if !filepath.IsLocal(path) || old == "" {
		return errors.New("relative path and nonempty old text required")
	}
	editMu.Lock()
	defer editMu.Unlock()
	content, err := w.Read(path)
	if err != nil {
		return err
	}
	if strings.Count(content, old) != 1 {
		return errors.New("old text must match exactly once")
	}
	next := strings.Replace(content, old, replacement, 1)
	if len(next) > maxFileSize {
		return errors.New("file exceeds size limit")
	}
	info, err := w.root.Stat(path)
	if err != nil {
		return err
	}
	// Root-relative rename keeps the final write confined and avoids partial writes.
	temp := filepath.Join(filepath.Dir(path), ".agent-dock-edit-"+filepath.Base(path))
	file, err := w.root.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
	if err != nil {
		return err
	}
	defer w.root.Remove(temp)
	_, err = file.WriteString(next)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return w.root.Rename(temp, path)
}
