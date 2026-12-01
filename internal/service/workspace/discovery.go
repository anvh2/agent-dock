package workspace

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
)

const maxEntries = 1000

type Listing struct {
	Paths []string `json:"paths"`
	Truncated bool `json:"truncated"`
}

func (w *Workspace) List() (Listing, error) {
	result := Listing{Paths: []string{}}
	err := fs.WalkDir(w.root.FS(), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if path != "." && (strings.HasPrefix(entry.Name(), ".") || entry.Name() == "node_modules" || entry.Name() == "vendor") {
				return fs.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		if len(result.Paths) == maxEntries {
			result.Truncated = true
			return fs.SkipAll
		}
		result.Paths = append(result.Paths, filepath.ToSlash(path))
		return nil
	})
	return result, err
}

type Match struct {
	Path string `json:"path"`
	Line int `json:"line"`
	Text string `json:"text"`
}

type SearchResult struct {
	Matches []Match `json:"matches"`
	Truncated bool `json:"truncated"`
	Skipped int `json:"skipped"`
}

func (w *Workspace) Search(query string) (SearchResult, error) {
	result := SearchResult{Matches: []Match{}}
	if query == "" {
		return result, errors.New("query is required")
	}
	list, err := w.List()
	if err != nil {
		return result, err
	}
	result.Truncated = list.Truncated
	for _, path := range list.Paths {
		content, err := w.Read(path)
		if err != nil || strings.ContainsRune(content, 0) {
			result.Skipped++
			continue
		}
		for i, line := range strings.Split(content, "\n") {
			if !strings.Contains(line, query) {
				continue
			}
			if len(result.Matches) == 100 {
				result.Truncated = true
				return result, nil
			}
			if len(line) > 2048 {
				line = line[:2048]
				result.Truncated = true
			}
			result.Matches = append(result.Matches, Match{Path: path, Line: i+1, Text: line})
		}
	}
	return result, nil
}
