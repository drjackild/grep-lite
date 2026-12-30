package main

import (
	"io"
	"os"
	"strconv"
	"strings"
)

const (
	colorFile  = "\x1b[35m"
	colorLine  = "\x1b[32m"
	colorMatch = "\x1b[1;31m"
	colorReset = "\x1b[0m"
)

func isTTY(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}

	stat, err := f.Stat()
	if err != nil {
		return false
	}
	return stat.Mode()&os.ModeCharDevice != 0
}

func colorize(s string, color string) string {
	return color + s + colorReset
}

type printer interface {
	print(result *fileResult)
}

type termPrinter struct {
	w          io.Writer
	hasPrinted bool
}

func (p *termPrinter) print(result *fileResult) {
	var b strings.Builder

	if p.hasPrinted {
		b.WriteString("\n")
	}
	p.hasPrinted = true

	b.WriteString(colorize(result.path, colorFile) + "\n")
	for _, fragment := range result.fragments {
		lineNum := strconv.Itoa(fragment.lineNum)
		b.WriteString(colorize(lineNum, colorLine) + ":")

		lastEnd := 0
		line := fragment.line
		for _, idxs := range fragment.indexes {
			b.WriteString(line[lastEnd:idxs[0]])
			b.WriteString(colorize(line[idxs[0]:idxs[1]], colorMatch))
			lastEnd = idxs[1]
		}
		b.WriteString(line[lastEnd:] + "\n")
	}
	io.WriteString(p.w, b.String())
}

type pipePrinter struct {
	w io.Writer
}

func (p *pipePrinter) print(result *fileResult) {
	var b strings.Builder

	prefix := result.path + ":"
	for _, fragment := range result.fragments {
		b.WriteString(prefix + fragment.line + "\n")
	}
	io.WriteString(p.w, b.String())
}
