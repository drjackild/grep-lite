package main

import (
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func TestSearchReader(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		pattern string
		want    []fragment
	}{
		{
			name:    "single match",
			input:   "alpha\nbeta\ngamma\n",
			pattern: "beta",
			want: []fragment{
				{lineNum: 2, line: "beta", indexes: [][]int{{0, 4}}},
			},
		},
		{
			name:    "multiple matches across lines and same line",
			input:   "foo bar foo\nno match\nfoo\n",
			pattern: "foo",
			want: []fragment{
				{lineNum: 1, line: "foo bar foo", indexes: [][]int{{0, 3}, {8, 11}}},
				{lineNum: 3, line: "foo", indexes: [][]int{{0, 3}}},
			},
		},
		{
			name:    "case insensitive regex",
			input:   "Hello\nWORLD\nhello world\n",
			pattern: "(?i)hello",
			want: []fragment{
				{lineNum: 1, line: "Hello", indexes: [][]int{{0, 5}}},
				{lineNum: 3, line: "hello world", indexes: [][]int{{0, 5}}},
			},
		},
		{
			name:    "no matches",
			input:   "alpha\nbeta\n",
			pattern: "zzz",
			want:    nil,
		},
		{
			name:    "empty input",
			input:   "",
			pattern: "foo",
			want:    nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			re := regexp.MustCompile(tc.pattern)
			got, err := searchReader(strings.NewReader(tc.input), re)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestSearchReader_LongLine(t *testing.T) {
	// Line longer than bufio.Scanner's default 64KB limit
	prefix := strings.Repeat("a", 100*1024)
	input := prefix + "needle" + strings.Repeat("b", 100) + "\n"
	re := regexp.MustCompile("needle")

	got, err := searchReader(strings.NewReader(input), re)
	if err != nil {
		t.Fatalf("unexpected error on long line: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d fragments, want 1", len(got))
	}
	if got[0].lineNum != 1 {
		t.Errorf("got lineNum %d, want 1", got[0].lineNum)
	}
	wantIdx := [][]int{{len(prefix), len(prefix) + len("needle")}}
	if !reflect.DeepEqual(got[0].indexes, wantIdx) {
		t.Errorf("got indexes %v, want %v", got[0].indexes, wantIdx)
	}
}

func TestSearchFile_SkipsBinary(t *testing.T) {
	binPath := filepath.Join(t.TempDir(), "app.bin")
	createFile(t, binPath, "\x7fELF\x00\x01\x02needle\n")

	got, err := searchFile(binPath, regexp.MustCompile("needle"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected binary file to be skipped, got %+v", got)
	}
}
