package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/Sigumaa/lastfmgo"
	"github.com/Sigumaa/lastfmgo/internal/cli/checkall"
	"github.com/Sigumaa/lastfmgo/internal/cli/config"
)

type checkAllOptions struct {
	envPath string
	user    string
}

type checkAllRunner interface {
	Run(context.Context) ([]checkall.Result, checkall.Summary)
}

var (
	loadCheckAllConfig = config.Load
	newCheckAllClient  = lastfm.New
	newCheckAllRunner  = func(client *lastfm.Client, user string) (checkAllRunner, error) {
		return checkall.NewRunner(client, user)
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

	cfg, err := loadCheckAllConfig(opts.envPath, opts.user, os.Environ())
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "load config: %v\n", err)
		return 1
	}

	client, err := newCheckAllClient(cfg.APIKey)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "create client: %v\n", err)
		return 1
	}

	runner, err := newCheckAllRunner(client, cfg.User)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "create check-all runner: %v\n", err)
		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	results, summary := runner.Run(ctx)
	writeResults(out, results, summary)
	if summary.Failed > 0 {
		return 1
	}
	return 0
}

func parseOptions(args []string, errOut io.Writer) (checkAllOptions, error) {
	flags := flag.NewFlagSet("lastfm-check-all", flag.ContinueOnError)
	flags.SetOutput(errOut)

	envPath := flags.String("env", ".env", "path to .env file")
	user := flags.String("user", "", "last.fm username")

	if err := flags.Parse(args); err != nil {
		return checkAllOptions{}, err
	}

	return checkAllOptions{envPath: *envPath, user: *user}, nil
}

func writeResults(out io.Writer, results []checkall.Result, summary checkall.Summary) {
	for _, result := range results {
		if result.Passed {
			_, _ = fmt.Fprintf(out, "PASS %s\n", result.Name)
			continue
		}
		_, _ = fmt.Fprintf(out, "FAIL %s kind=%s error=%v\n", result.Name, result.FailureKind, result.Err)
	}
	_, _ = fmt.Fprintf(out, "TOTAL %d PASS %d FAIL %d\n", summary.Total, summary.Passed, summary.Failed)
}
