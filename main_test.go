package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    *grepOpts
		wantErr error
		anyErr  bool
	}{
		{
			name: "pattern only defaults to current dir",
			args: []string{"foo"},
			want: &grepOpts{query: "foo", paths: []string{"."}},
		},
		{
			name: "flags and multiple paths",
			args: []string{"-i", "-.", "foo", "dir1", "dir2"},
			want: &grepOpts{noCase: true, hidden: true, query: "foo", paths: []string{"dir1", "dir2"}},
		},
		{
			name:   "missing pattern",
			args:   []string{"-i"},
			anyErr: true,
		},
		{
			name:   "unknown flag",
			args:   []string{"-z", "foo"},
			anyErr: true,
		},
		{
			name:    "help flag",
			args:    []string{"-h"},
			wantErr: flag.ErrHelp,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseArgs(tc.args)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("got err %v, want %v", err, tc.wantErr)
				}
				return
			}
			if tc.anyErr {
				if err == nil {
					t.Fatalf("expected error, got nil (opts=%+v)", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestRun(t *testing.T) {
	root := t.TempDir()
	visible := filepath.Join(root, "hello.txt")
	hidden := filepath.Join(root, ".secret.txt")
	createFile(t, visible, "Hello World\nfoo bar\n")
	createFile(t, hidden, "hello hidden\n")

	t.Run("matches found returns 0", func(t *testing.T) {
		var out, errOut bytes.Buffer
		code := run(context.Background(), []string{"foo", root}, &out, &errOut)
		if code != 0 {
			t.Fatalf("got exit code %d, want 0 (stderr=%q)", code, errOut.String())
		}
		want := visible + ":foo bar\n"
		if out.String() != want {
			t.Errorf("got stdout %q, want %q", out.String(), want)
		}
		if errOut.Len() != 0 {
			t.Errorf("unexpected stderr: %q", errOut.String())
		}
	})

	t.Run("case insensitive -i", func(t *testing.T) {
		var out, errOut bytes.Buffer
		code := run(context.Background(), []string{"-i", "hello", root}, &out, &errOut)
		if code != 0 {
			t.Fatalf("got exit code %d, want 0", code)
		}
		want := visible + ":Hello World\n"
		if out.String() != want {
			t.Errorf("got stdout %q, want %q", out.String(), want)
		}
	})

	t.Run("hidden flag -. includes hidden files", func(t *testing.T) {
		var out, errOut bytes.Buffer
		code := run(context.Background(), []string{"-i", "-.", "hello", root}, &out, &errOut)
		if code != 0 {
			t.Fatalf("got exit code %d, want 0", code)
		}
		got := out.String()
		if !strings.Contains(got, visible+":Hello World\n") || !strings.Contains(got, hidden+":hello hidden\n") {
			t.Errorf("expected both visible and hidden matches, got:\n%s", got)
		}
	})

	t.Run("no matches returns 1", func(t *testing.T) {
		var out, errOut bytes.Buffer
		code := run(context.Background(), []string{"doesnotexist", root}, &out, &errOut)
		if code != 1 {
			t.Fatalf("got exit code %d, want 1", code)
		}
		if out.Len() != 0 || errOut.Len() != 0 {
			t.Errorf("expected empty output, got stdout=%q stderr=%q", out.String(), errOut.String())
		}
	})

	t.Run("missing path returns 2 even with valid matching path", func(t *testing.T) {
		var out, errOut bytes.Buffer
		missing := filepath.Join(root, "nope")
		code := run(context.Background(), []string{"foo", missing, root}, &out, &errOut)
		if code != 2 {
			t.Fatalf("got exit code %d, want 2", code)
		}
		if !strings.Contains(out.String(), visible+":foo bar\n") {
			t.Errorf("expected match from valid path, got stdout=%q", out.String())
		}
		if !strings.Contains(errOut.String(), "nope") {
			t.Errorf("expected error mentioning missing path, got stderr=%q", errOut.String())
		}
	})

	t.Run("invalid regex returns 2", func(t *testing.T) {
		var out, errOut bytes.Buffer
		code := run(context.Background(), []string{"[unclosed", root}, &out, &errOut)
		if code != 2 {
			t.Fatalf("got exit code %d, want 2", code)
		}
		if errOut.Len() == 0 {
			t.Error("expected error message on stderr")
		}
	})

	t.Run("cancelled context exits cleanly", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		var out, errOut bytes.Buffer
		_ = run(ctx, []string{"foo", root}, &out, &errOut)
	})
}
