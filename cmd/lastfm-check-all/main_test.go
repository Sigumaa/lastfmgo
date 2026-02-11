package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/Sigumaa/lastfmgo"
	"github.com/Sigumaa/lastfmgo/internal/cli/checkall"
	"github.com/Sigumaa/lastfmgo/internal/cli/config"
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
	if opts.user != "" {
		t.Fatalf("unexpected user: got=%s want=", opts.user)
	}
}

func TestParseOptionsShouldParseValues(t *testing.T) {
	t.Parallel()

	opts, err := parseOptions([]string{"--env", "custom.env", "--user", "alice"}, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if opts.envPath != "custom.env" {
		t.Fatalf("unexpected env path: %s", opts.envPath)
	}
	if opts.user != "alice" {
		t.Fatalf("unexpected user: %s", opts.user)
	}
}

func TestWriteResultsShouldPrintPassFailAndSummary(t *testing.T) {
	t.Parallel()

	buffer := &bytes.Buffer{}
	writeResults(buffer, []checkall.Result{
		{Name: "user.getInfo", Passed: true},
		{Name: "track.getInfo", Passed: false, FailureKind: checkall.FailureAPI, Err: errors.New("api failure")},
	}, checkall.Summary{Total: 2, Passed: 1, Failed: 1})

	output := buffer.String()
	if !strings.Contains(output, "PASS user.getInfo") {
		t.Fatalf("expected PASS line, got=%q", output)
	}
	if !strings.Contains(output, "FAIL track.getInfo kind=API error=api failure") {
		t.Fatalf("expected FAIL line, got=%q", output)
	}
	if !strings.Contains(output, "TOTAL 2 PASS 1 FAIL 1") {
		t.Fatalf("expected summary line, got=%q", output)
	}
}

func TestRunShouldReturnExitCodeTwoWhenParseFails(t *testing.T) {
	code := run([]string{"--unknown"}, &bytes.Buffer{}, &bytes.Buffer{})
	if code != 2 {
		t.Fatalf("unexpected exit code: got=%d want=2", code)
	}
}

func TestRunShouldReturnExitCodeOneWhenConfigLoadFails(t *testing.T) {
	restore := overrideCheckAllDependencies()
	defer restore()

	loadCheckAllConfig = func(string, string, []string) (config.Config, error) {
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
	restore := overrideCheckAllDependencies()
	defer restore()

	loadCheckAllConfig = func(string, string, []string) (config.Config, error) {
		return config.Config{APIKey: "api-key", User: "alice"}, nil
	}
	newCheckAllClient = func(string, ...lastfm.Option) (*lastfm.Client, error) {
		return &lastfm.Client{}, nil
	}
	newCheckAllRunner = func(*lastfm.Client, string) (checkAllRunner, error) {
		return nil, fmt.Errorf("runner failed")
	}

	errOut := &bytes.Buffer{}
	code := run(nil, &bytes.Buffer{}, errOut)
	if code != 1 {
		t.Fatalf("unexpected exit code: got=%d want=1", code)
	}
	if !strings.Contains(errOut.String(), "create check-all runner:") {
		t.Fatalf("expected runner creation error output, got=%q", errOut.String())
	}
}

func TestRunShouldReturnExitCodeOneWhenChecksContainFailures(t *testing.T) {
	restore := overrideCheckAllDependencies()
	defer restore()

	loadCheckAllConfig = func(string, string, []string) (config.Config, error) {
		return config.Config{APIKey: "api-key", User: "alice"}, nil
	}
	newCheckAllClient = func(string, ...lastfm.Option) (*lastfm.Client, error) {
		return &lastfm.Client{}, nil
	}
	newCheckAllRunner = func(*lastfm.Client, string) (checkAllRunner, error) {
		return stubCheckAllRunner{
			results: []checkall.Result{
				{Name: "user.getInfo", Passed: false, FailureKind: checkall.FailureAPI, Err: fmt.Errorf("api failed")},
			},
			summary: checkall.Summary{Total: 1, Passed: 0, Failed: 1},
		}, nil
	}

	out := &bytes.Buffer{}
	code := run(nil, out, &bytes.Buffer{})
	if code != 1 {
		t.Fatalf("unexpected exit code: got=%d want=1", code)
	}
	if !strings.Contains(out.String(), "FAIL user.getInfo") {
		t.Fatalf("expected fail output, got=%q", out.String())
	}
}

func TestRunShouldReturnExitCodeZeroWhenAllChecksPass(t *testing.T) {
	restore := overrideCheckAllDependencies()
	defer restore()

	loadCheckAllConfig = func(string, string, []string) (config.Config, error) {
		return config.Config{APIKey: "api-key", User: "alice"}, nil
	}
	newCheckAllClient = func(string, ...lastfm.Option) (*lastfm.Client, error) {
		return &lastfm.Client{}, nil
	}
	newCheckAllRunner = func(*lastfm.Client, string) (checkAllRunner, error) {
		return stubCheckAllRunner{
			results: []checkall.Result{
				{Name: "user.getInfo", Passed: true},
			},
			summary: checkall.Summary{Total: 1, Passed: 1, Failed: 0},
		}, nil
	}

	code := run(nil, &bytes.Buffer{}, &bytes.Buffer{})
	if code != 0 {
		t.Fatalf("unexpected exit code: got=%d want=0", code)
	}
}

type stubCheckAllRunner struct {
	results []checkall.Result
	summary checkall.Summary
}

func (s stubCheckAllRunner) Run(context.Context) ([]checkall.Result, checkall.Summary) {
	return s.results, s.summary
}

func overrideCheckAllDependencies() func() {
	previousLoad := loadCheckAllConfig
	previousClient := newCheckAllClient
	previousRunner := newCheckAllRunner

	return func() {
		loadCheckAllConfig = previousLoad
		newCheckAllClient = previousClient
		newCheckAllRunner = previousRunner
	}
}
