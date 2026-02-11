package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/Sigumaa/lastfmgo"
	"github.com/Sigumaa/lastfmgo/internal/cli/config"
	"github.com/Sigumaa/lastfmgo/internal/cli/nowplaying"
)

func TestParseOptionsShouldUseDefaults(t *testing.T) {
	t.Parallel()

	opts, err := parseOptions(nil, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opts.envPath != ".env" {
		t.Fatalf("unexpected env path: got=%s want=.env", opts.envPath)
	}
	if opts.interval != defaultIntervalSeconds*time.Second {
		t.Fatalf("unexpected interval: got=%s want=%s", opts.interval, defaultIntervalSeconds*time.Second)
	}
}

func TestParseOptionsShouldParseValues(t *testing.T) {
	t.Parallel()

	opts, err := parseOptions([]string{"--env", "custom.env", "--user", "alice", "--interval", "9"}, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opts.envPath != "custom.env" {
		t.Fatalf("unexpected env path: %s", opts.envPath)
	}
	if opts.user != "alice" {
		t.Fatalf("unexpected user: %s", opts.user)
	}
	if opts.interval != 9*time.Second {
		t.Fatalf("unexpected interval: %s", opts.interval)
	}
}

func TestParseOptionsShouldReturnErrorWhenIntervalIsInvalid(t *testing.T) {
	t.Parallel()

	_, err := parseOptions([]string{"--interval", "0"}, &bytes.Buffer{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestRunShouldReturnExitCodeTwoWhenParseFails(t *testing.T) {
	code := run([]string{"--interval", "0"}, &bytes.Buffer{}, &bytes.Buffer{})
	if code != 2 {
		t.Fatalf("unexpected exit code: got=%d want=2", code)
	}
}

func TestRunShouldReturnExitCodeOneWhenConfigLoadFails(t *testing.T) {
	restore := overrideNowPlayingDependencies()
	defer restore()

	loadNowPlayingConfig = func(string, string, []string) (config.Config, error) {
		return config.Config{}, fmt.Errorf("config failed")
	}

	errOut := &bytes.Buffer{}
	code := run(nil, &bytes.Buffer{}, errOut)
	if code != 1 {
		t.Fatalf("unexpected exit code: got=%d want=1", code)
	}
	if !strings.Contains(errOut.String(), "load config:") {
		t.Fatalf("expected config error output, got=%q", errOut.String())
	}
}

func TestRunShouldReturnExitCodeOneWhenRunnerCreationFails(t *testing.T) {
	restore := overrideNowPlayingDependencies()
	defer restore()

	loadNowPlayingConfig = func(string, string, []string) (config.Config, error) {
		return config.Config{APIKey: "api-key", User: "alice"}, nil
	}
	newNowPlayingClient = func(string, ...lastfm.Option) (*lastfm.Client, error) {
		return &lastfm.Client{User: &lastfm.UserService{}}, nil
	}
	newNowPlayingRunner = func(nowplaying.RecentTracksFetcher, string, time.Duration, io.Writer, io.Writer) (nowPlayingRunner, error) {
		return nil, fmt.Errorf("runner failed")
	}

	errOut := &bytes.Buffer{}
	code := run(nil, &bytes.Buffer{}, errOut)
	if code != 1 {
		t.Fatalf("unexpected exit code: got=%d want=1", code)
	}
	if !strings.Contains(errOut.String(), "create nowplaying runner:") {
		t.Fatalf("expected runner creation error output, got=%q", errOut.String())
	}
}

func TestRunShouldReturnExitCodeOneWhenRunnerFails(t *testing.T) {
	restore := overrideNowPlayingDependencies()
	defer restore()

	loadNowPlayingConfig = func(string, string, []string) (config.Config, error) {
		return config.Config{APIKey: "api-key", User: "alice"}, nil
	}
	newNowPlayingClient = func(string, ...lastfm.Option) (*lastfm.Client, error) {
		return &lastfm.Client{User: &lastfm.UserService{}}, nil
	}
	newNowPlayingRunner = func(nowplaying.RecentTracksFetcher, string, time.Duration, io.Writer, io.Writer) (nowPlayingRunner, error) {
		return stubNowPlayingRunner{runErr: fmt.Errorf("run failed")}, nil
	}

	errOut := &bytes.Buffer{}
	code := run(nil, &bytes.Buffer{}, errOut)
	if code != 1 {
		t.Fatalf("unexpected exit code: got=%d want=1", code)
	}
	if !strings.Contains(errOut.String(), "run nowplaying:") {
		t.Fatalf("expected runner error output, got=%q", errOut.String())
	}
}

func TestRunShouldReturnExitCodeZeroWhenRunnerSucceeds(t *testing.T) {
	restore := overrideNowPlayingDependencies()
	defer restore()

	loadNowPlayingConfig = func(string, string, []string) (config.Config, error) {
		return config.Config{APIKey: "api-key", User: "alice"}, nil
	}
	newNowPlayingClient = func(string, ...lastfm.Option) (*lastfm.Client, error) {
		return &lastfm.Client{User: &lastfm.UserService{}}, nil
	}
	newNowPlayingRunner = func(nowplaying.RecentTracksFetcher, string, time.Duration, io.Writer, io.Writer) (nowPlayingRunner, error) {
		return stubNowPlayingRunner{}, nil
	}

	code := run(nil, &bytes.Buffer{}, &bytes.Buffer{})
	if code != 0 {
		t.Fatalf("unexpected exit code: got=%d want=0", code)
	}
}

type stubNowPlayingRunner struct {
	runErr error
}

func (s stubNowPlayingRunner) Run(context.Context) error {
	return s.runErr
}

func overrideNowPlayingDependencies() func() {
	previousLoad := loadNowPlayingConfig
	previousClient := newNowPlayingClient
	previousRunner := newNowPlayingRunner

	return func() {
		loadNowPlayingConfig = previousLoad
		newNowPlayingClient = previousClient
		newNowPlayingRunner = previousRunner
	}
}
