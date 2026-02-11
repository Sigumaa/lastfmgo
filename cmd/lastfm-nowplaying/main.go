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

	"github.com/Sigumaa/lastfmgo"
	"github.com/Sigumaa/lastfmgo/internal/cli/config"
	"github.com/Sigumaa/lastfmgo/internal/cli/nowplaying"
)

const defaultIntervalSeconds = 15

type nowPlayingOptions struct {
	envPath  string
	user     string
	interval time.Duration
}

type nowPlayingRunner interface {
	Run(context.Context) error
}

var (
	loadNowPlayingConfig = config.Load
	newNowPlayingClient  = lastfm.New
	newNowPlayingRunner  = func(fetcher nowplaying.RecentTracksFetcher, user string, interval time.Duration, out io.Writer, errOut io.Writer) (nowPlayingRunner, error) {
		return nowplaying.NewRunner(fetcher, user, interval, out, errOut)
	}
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, out io.Writer, errOut io.Writer) int {
	opts, err := parseOptions(args, errOut)
	if err != nil {
		return 2
	}

	cfg, err := loadNowPlayingConfig(opts.envPath, opts.user, os.Environ())
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "load config: %v\n", err)
		return 1
	}

	client, err := newNowPlayingClient(cfg.APIKey)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "create client: %v\n", err)
		return 1
	}

	runner, err := newNowPlayingRunner(client.User, cfg.User, opts.interval, out, errOut)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "create nowplaying runner: %v\n", err)
		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := runner.Run(ctx); err != nil {
		_, _ = fmt.Fprintf(errOut, "run nowplaying: %v\n", err)
		return 1
	}
	return 0
}

func parseOptions(args []string, errOut io.Writer) (nowPlayingOptions, error) {
	flags := flag.NewFlagSet("lastfm-nowplaying", flag.ContinueOnError)
	flags.SetOutput(errOut)

	envPath := flags.String("env", ".env", "path to .env file")
	user := flags.String("user", "", "last.fm username")
	interval := flags.Int("interval", defaultIntervalSeconds, "poll interval in seconds")

	if err := flags.Parse(args); err != nil {
		return nowPlayingOptions{}, err
	}
	if *interval <= 0 {
		return nowPlayingOptions{}, fmt.Errorf("interval must be greater than zero")
	}

	return nowPlayingOptions{
		envPath:  *envPath,
		user:     *user,
		interval: time.Duration(*interval) * time.Second,
	}, nil
}
