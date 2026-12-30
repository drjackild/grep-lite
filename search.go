package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"regexp"
	"sync"
)

type fileResult struct {
	path      string
	fragments []fragment
	err       error
}

type fragment struct {
	lineNum int
	line    string
	indexes [][]int
}

func searchReader(r io.Reader, pattern *regexp.Regexp) ([]fragment, error) {
	scanner := bufio.NewScanner(r)

	// By default scanner limit the buffer size to 64KB. If we grep minified file we'll hit bufio.ErrTooLong err.
	// Raising the buffer size to avoid this
	buf := make([]byte, 64*1024)
	scanner.Buffer(buf, 4*1024*1024)

	var fragments []fragment
	lineNum := 0
	for scanner.Scan() {
		lineNum++

		line := scanner.Bytes()
		indexes := pattern.FindAllIndex(line, -1)
		if len(indexes) > 0 {
			fragments = append(fragments, fragment{lineNum, string(line), indexes})
		}
	}
	if scanner.Err() != nil {
		return nil, scanner.Err()
	}

	return fragments, nil
}

func searchFile(path string, pattern *regexp.Regexp) ([]fragment, error) {
	r, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer r.Close()

	// check that file is not a binary and return early if it is
	reader := bufio.NewReaderSize(r, 8*1024)
	data, err := reader.Peek(8 * 1024)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	if bytes.IndexByte(data, 0) != -1 {
		return nil, nil
	}

	return searchReader(reader, pattern)
}

func worker(ctx context.Context, wg *sync.WaitGroup, jobs <-chan string, results chan<- fileResult, pattern *regexp.Regexp) {
	defer wg.Done()

	for {
		var path string
		var ok bool
		select {
		case path, ok = <-jobs:
			if !ok {
				return
			}
		case <-ctx.Done():
			return
		}

		fragments, err := searchFile(path, pattern)
		if err != nil || len(fragments) > 0 {
			results <- fileResult{path, fragments, err}
		}
	}
}
