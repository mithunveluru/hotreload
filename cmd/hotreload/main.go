package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mithunveluru/hotreload/internal/builder"
	"github.com/mithunveluru/hotreload/internal/logger"
	"github.com/mithunveluru/hotreload/internal/runner"
	"github.com/mithunveluru/hotreload/internal/watcher"
)

type buildResult struct {
	seq int
	err error
}
func printBanner(root, build, exec string) {
    fmt.Println("\033[36m\033[1m")
    fmt.Println(`  _   _  ___  _____   ____  _____ _     ___    _    ____`)
    fmt.Println(` | | | |/ _ \|_   _| |  _ \| ____| |   / _ \  / \  |  _ \`)
    fmt.Println(` | |_| | | | | | |   | |_) |  _| | |  | | | |/ _ \ | | | |`)
    fmt.Println(` |  _  | |_| | | |   |  _ <| |___| |__| |_| / ___ \| |_| |`)
    fmt.Println(` |_| |_|\___/  |_|   |_| \_\_____|_____\___/_/   \_\____/`)
    fmt.Println("\033[0m")
    fmt.Printf("\033[90m  root\033[0m  %s\n", root)
    fmt.Printf("\033[90m  build\033[0m %s\n", build)
    fmt.Printf("\033[90m  exec\033[0m  %s\n", exec)
    fmt.Println()
}

func main() {
	rootDir := flag.String("root", ".", "directory to watch recursively")
	buildCmd := flag.String("build", "", "shell command to build the project (required)")
	execCmd := flag.String("exec", "", "shell command to run the server (required)")
	flag.Parse()
	printBanner(*rootDir, *buildCmd, *execCmd)

	if *buildCmd == "" || *execCmd == "" {
		fmt.Fprintln(os.Stderr, "error: --build and --exec flags are required")
		flag.Usage()
		os.Exit(1)
	}

	if err := run(*rootDir, *buildCmd, *execCmd); err != nil {
		logger.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(rootDir, buildCmd, execCmd string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	w := watcher.NewWatcher(rootDir)
	b := builder.NewBuilder(buildCmd)
	r := runner.NewRunner(execCmd)

	if err := w.Start(); err != nil {
		return fmt.Errorf("watcher: %w", err)
	}
	defer w.Stop()

	var (
		buildDone   = make(chan buildResult, 16)
		buildSeq    int
		buildCancel context.CancelFunc
		crashCh     <-chan error
		crashCount  int
		lastCrash   time.Time
	)

	startBuild := func() {
		if buildCancel != nil {
			buildCancel()
		}
		buildSeq++
		seq := buildSeq
		buildCtx, cancel := context.WithCancel(ctx)
		buildCancel = cancel
		go func() {
			err := b.Build(buildCtx)
			buildDone <- buildResult{seq: seq, err: err}
		}()
		logger.Info("build triggered", "seq", seq)
	}

	orNilCh := func(ch <-chan error) <-chan error {
		if ch == nil {
			return make(chan error)
		}
		return ch
	}

	startBuild()

	for {
		select {
		case <-ctx.Done():
			logger.Info("shutting down...")
			if buildCancel != nil {
				buildCancel()
			}
			return r.Stop()

		case <-w.Events:
			logger.Info("file change detected")
			startBuild()

		case result := <-buildDone:
			if result.seq != buildSeq {
				continue
			}
			if result.err != nil {
				if errors.Is(result.err, context.Canceled) {
					continue
				}
				logger.Error("build failed — waiting for next change")
				continue
			}
			_ = r.Stop()
			ch, err := r.Start()
			if err != nil {
				logger.Error("could not start server", "err", err)
				continue
			}
			crashCh = ch
			crashCount = 0

		case err := <-orNilCh(crashCh):
			crashCh = nil
			logger.Warn("server crashed unexpectedly", "err", err)

			now := time.Now()
			if now.Sub(lastCrash) < 2*time.Second {
				crashCount++
			} else {
				crashCount = 1
			}
			lastCrash = now

			backoff := time.Duration(1<<uint(crashCount-1)) * time.Second
			if backoff > 10*time.Second {
				backoff = 10 * time.Second
			}
			if crashCount >= 3 {
				logger.Warn("crash loop detected — cooling down", "backoff", backoff)
			}

			select {
			case <-ctx.Done():
				return nil
			case <-time.After(backoff):
			}

			ch, startErr := r.Start()
			if startErr != nil {
				logger.Error("could not restart server after crash", "err", startErr)
				continue
			}
			crashCh = ch
		}
	}
}
