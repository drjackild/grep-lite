package main

import (
	"bytes"
	"testing"
)

func TestTermPrinter(t *testing.T) {
	var buf bytes.Buffer
	p := &termPrinter{w: &buf}

	p.print(&fileResult{
		path: "a.go",
		fragments: []fragment{
			{lineNum: 1, line: "foo bar foo", indexes: [][]int{{0, 3}, {8, 11}}},
		},
	})
	p.print(&fileResult{
		path: "b.go",
		fragments: []fragment{
			{lineNum: 10, line: "hello foo", indexes: [][]int{{6, 9}}},
		},
	})

	want := colorFile + "a.go" + colorReset + "\n" +
		colorLine + "1" + colorReset + ":" +
		colorMatch + "foo" + colorReset + " bar " + colorMatch + "foo" + colorReset + "\n" +
		"\n" +
		colorFile + "b.go" + colorReset + "\n" +
		colorLine + "10" + colorReset + ":" +
		"hello " + colorMatch + "foo" + colorReset + "\n"

	if got := buf.String(); got != want {
		t.Errorf("termPrinter output mismatch:\ngot:\n%q\nwant:\n%q", got, want)
	}
}

func TestPipePrinter(t *testing.T) {
	var buf bytes.Buffer
	p := &pipePrinter{w: &buf}

	p.print(&fileResult{
		path: "main.go",
		fragments: []fragment{
			{lineNum: 5, line: `fmt.Fprintf(w, "%s: %d", a, b)`},
		},
	})
	p.print(&fileResult{
		path: "other.go",
		fragments: []fragment{
			{lineNum: 1, line: "plain line"},
		},
	})

	want := "main.go:fmt.Fprintf(w, \"%s: %d\", a, b)\n" +
		"other.go:plain line\n"

	if got := buf.String(); got != want {
		t.Errorf("pipePrinter output mismatch:\ngot:\n%q\nwant:\n%q", got, want)
	}
}
