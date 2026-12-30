package main

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func createFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func collectWalk(t *testing.T, paths []string, hidden bool) ([]string, []error) {
	t.Helper()
	jobs := make(chan string, 64)
	results := make(chan fileResult, 64)

	w := newWalker(paths, jobs, hidden)
	go w.walk(context.Background(), results)

	var files []string
	for p := range jobs {
		files = append(files, p)
	}
	close(results)

	var errs []error
	for r := range results {
		if r.err != nil {
			errs = append(errs, r.err)
		}
	}
	slices.Sort(files)
	return files, errs
}

func TestWalker_HiddenSkipping(t *testing.T) {
	root := t.TempDir()
	// Hidden file before a normal sibling file to verify SkipDir isn't returned on files.
	createFile(t, filepath.Join(root, ".hidden-file"), "secret")
	createFile(t, filepath.Join(root, "visible.txt"), "hello")
	createFile(t, filepath.Join(root, ".hidden-dir", "inside.txt"), "secret")
	createFile(t, filepath.Join(root, "sub", "nested.txt"), "world")

	t.Run("default skips hidden files and dirs", func(t *testing.T) {
		files, errs := collectWalk(t, []string{root}, false)
		if len(errs) != 0 {
			t.Fatalf("unexpected errors: %v", errs)
		}
		want := []string{
			filepath.Join(root, "sub", "nested.txt"),
			filepath.Join(root, "visible.txt"),
		}
		if !slices.Equal(files, want) {
			t.Errorf("got %v, want %v", files, want)
		}
	})

	t.Run("hidden=true includes hidden files and dirs", func(t *testing.T) {
		files, errs := collectWalk(t, []string{root}, true)
		if len(errs) != 0 {
			t.Fatalf("unexpected errors: %v", errs)
		}
		want := []string{
			filepath.Join(root, ".hidden-dir", "inside.txt"),
			filepath.Join(root, ".hidden-file"),
			filepath.Join(root, "sub", "nested.txt"),
			filepath.Join(root, "visible.txt"),
		}
		if !slices.Equal(files, want) {
			t.Errorf("got %v, want %v", files, want)
		}
	})

	t.Run("explicit hidden root dir is still walked", func(t *testing.T) {
		hiddenRoot := filepath.Join(root, ".hidden-dir")
		files, errs := collectWalk(t, []string{hiddenRoot}, false)
		if len(errs) != 0 {
			t.Fatalf("unexpected errors: %v", errs)
		}
		want := []string{filepath.Join(hiddenRoot, "inside.txt")}
		if !slices.Equal(files, want) {
			t.Errorf("got %v, want %v", files, want)
		}
	})
}

func TestWalker_MissingPathEmitsError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does-not-exist")
	files, errs := collectWalk(t, []string{missing}, false)
	if len(files) != 0 {
		t.Errorf("got files %v, want none", files)
	}
	if len(errs) != 1 {
		t.Errorf("got %d errors, want 1", len(errs))
	}
}
