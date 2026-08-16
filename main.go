package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const usageLine = "usage: healthpoll endpoints.ini [--interval 5s] [--once] [--json]"

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "healthpoll:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("healthpoll", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	interval := fs.Duration("interval", 5*time.Second, "pause between rounds")
	timeout := fs.Duration("timeout", 10*time.Second, "cap for one round")
	once := fs.Bool("once", false, "run a single round and exit")
	asJSON := fs.Bool("json", false, "emit JSON instead of a table")
	if err := fs.Parse(args); err != nil {
		return errors.New(usageLine)
	}
	if fs.NArg() != 1 {
		return errors.New(usageLine)
	}
	if *interval <= 0 || *timeout <= 0 {
		return errors.New("interval and timeout must be positive")
	}
	endpoints, err := LoadConfig(fs.Arg(0))
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	poller := NewPoller()
	for {
		roundCtx, cancel := context.WithTimeout(ctx, *timeout)
		results := make([]Result, 0, len(endpoints))
		for _, ep := range endpoints {
			results = append(results, poller.Check(roundCtx, ep))
		}
		cancel()

		if *asJSON {
			err = RenderJSON(out, results)
		} else {
			err = RenderTable(out, results)
			sum := Summarize(results)
			fmt.Fprintf(out, "%d/%d healthy\n", sum.OK, sum.Total)
		}
		if err != nil {
			return err
		}
		if *once {
			return nil
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(*interval):
		}
	}
}
