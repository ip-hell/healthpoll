package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	var interval time.Duration
	var timeout time.Duration
	var once bool
	var asJSON bool

	flag.DurationVar(&interval, "interval", 5*time.Second, "poll interval")
	flag.DurationVar(&timeout, "timeout", 2*time.Second, "per-request timeout")
	flag.BoolVar(&once, "once", false, "poll once and exit")
	flag.BoolVar(&asJSON, "json", false, "emit JSON results")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "usage: healthpoll [flags] endpoints.ini\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	if interval <= 0 || timeout <= 0 {
		fmt.Fprintln(os.Stderr, "healthpoll: interval and timeout must be positive")
		os.Exit(2)
	}
	endpoints, err := LoadEndpoints(flag.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, "healthpoll:", err)
		os.Exit(2)
	}

	poller := NewPoller(timeout)
	if once {
		results := checkAll(context.Background(), poller, endpoints)
		if err := output(os.Stdout, results, asJSON); err != nil {
			fmt.Fprintln(os.Stderr, "healthpoll:", err)
			os.Exit(1)
		}
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		results := checkAll(ctx, poller, endpoints)
		if err := output(os.Stdout, results, asJSON); err != nil {
			fmt.Fprintln(os.Stderr, "healthpoll:", err)
			os.Exit(1)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func checkAll(ctx context.Context, poller *Poller, endpoints []Endpoint) []Result {
	results := make([]Result, 0, len(endpoints))
	for _, endpoint := range endpoints {
		results = append(results, poller.Check(ctx, endpoint))
	}
	return results
}

func output(w io.Writer, results []Result, asJSON bool) error {
	if asJSON {
		return writeJSON(w, results)
	}
	writeTable(w, results)
	return nil
}
