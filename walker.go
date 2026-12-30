package main

import (
	"context"
	"io/fs"
	"path/filepath"
	"strings"
)

type walker struct {
	paths  []string
	jobs   chan<- string
	hidden bool
}

func newWalker(paths []string, jobs chan<- string, hidden bool) walker {
	return walker{paths, jobs, hidden}
}

func (w *walker) walk(ctx context.Context, results chan<- fileResult) {
	defer close(w.jobs)

	for _, rootPath := range w.paths {
		err := filepath.WalkDir(rootPath, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				select {
				case <-ctx.Done():
					return ctx.Err()
				case results <- fileResult{path: path, err: err}:
					return nil
				}
			}

			// skip hidden files and directories
			if !w.hidden {
				if path != rootPath && strings.HasPrefix(d.Name(), ".") {
					if d.IsDir() {
						return filepath.SkipDir
					}
					return nil
				}
			}

			if !d.IsDir() {
				select {
				case <-ctx.Done():
					return ctx.Err()
				case w.jobs <- path:
				}
			}
			return nil
		})
		if err != nil {
			return
		}
	}
}
