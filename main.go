package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"regexp"
	"runtime"
	"sync"
	"syscall"
)

type grepOpts struct {
	noCase bool
	hidden bool
	query  string
	paths  []string
}

func parseArgs(args []string) (*grepOpts, error) {
	opts := grepOpts{paths: []string{"."}}
	parser := flag.NewFlagSet("grep-lite", flag.ContinueOnError)
	parser.BoolVar(&opts.noCase, "i", false, "Case-insensitive matching")
	parser.BoolVar(&opts.hidden, ".", false, "Include hidden files")
	parser.Usage = func() {
		w := parser.Output()
		fmt.Fprintf(w, "Usage: grep-lite [flags] PATTERN [PATH ...]\n")
		parser.PrintDefaults()
	}

	err := parser.Parse(args)
	if err != nil {
		return nil, err
	}

	if parser.NArg() < 1 {
		return nil, fmt.Errorf("pattern is required")
	}

	opts.query = parser.Arg(0)
	if parser.NArg() >= 2 {
		opts.paths = parser.Args()[1:]
	}

	return &opts, nil
}

func run(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	isTerm := isTTY(stdout)

	opts, err := parseArgs(args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		fmt.Fprintf(stderr, "grep-lite: %v\n", err)
		return 2
	}

	var pattern *regexp.Regexp
	if opts.noCase {
		pattern, err = regexp.Compile("(?i)" + opts.query)
	} else {
		pattern, err = regexp.Compile(opts.query)
	}

	if err != nil {
		fmt.Fprintf(stderr, "grep-lite: %v\n", err)
		return 2
	}

	jobs := make(chan string, 64)
	results := make(chan fileResult)

	walker := newWalker(opts.paths, jobs, opts.hidden)
	go walker.walk(ctx, results)

	var wg sync.WaitGroup
	for range runtime.NumCPU() {
		wg.Add(1)
		go worker(ctx, &wg, jobs, results, pattern)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	var prnt printer
	if isTerm {
		prnt = &termPrinter{w: stdout}
	} else {
		prnt = &pipePrinter{w: stdout}
	}

	var hasMatches bool
	var hasErrors bool
	for result := range results {
		if result.err != nil {
			fmt.Fprintf(stderr, "grep-lite: %v\n", result.err)
			hasErrors = true
			continue
		}

		prnt.print(&result)
		hasMatches = true
	}

	if hasErrors {
		return 2
	}

	if !hasMatches {
		return 1
	}

	return 0
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCode := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	os.Exit(errCode)
}
