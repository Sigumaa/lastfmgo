package checkall

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/Sigumaa/lastfmgo"
)

func TestClassifyShouldDetectFailureKinds(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
		want FailureKind
	}{
		{name: "api", err: &lastfm.APIError{Code: 6, Message: "not found"}, want: FailureAPI},
		{name: "http by wrapped error", err: fmt.Errorf("wrap: %w", lastfm.ErrHTTPResponse), want: FailureHTTP},
		{name: "parameter", err: fmt.Errorf("wrap: %w", lastfm.ErrInvalidParameter), want: FailureParameter},
		{name: "decode", err: errors.New("decode response json: unexpected EOF"), want: FailureDecode},
		{name: "http", err: errors.New("perform request: timeout"), want: FailureHTTP},
		{name: "unknown", err: errors.New("other error"), want: FailureUnknown},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got := Classify(tc.err)
			if got != tc.want {
				t.Fatalf("unexpected failure kind: got=%s want=%s", got, tc.want)
			}
		})
	}
}

func TestNewRunnerShouldValidateInputs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		client *lastfm.Client
		user   string
	}{
		{name: "missing client", client: nil, user: "alice"},
		{name: "missing user", client: &lastfm.Client{}, user: ""},
		{name: "missing services", client: &lastfm.Client{}, user: "alice"},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewRunner(tc.client, tc.user)
			if !errors.Is(err, ErrInvalidRunner) {
				t.Fatalf("expected ErrInvalidRunner, got %v", err)
			}
		})
	}
}

func TestNewRunnerShouldRegisterAllChecks(t *testing.T) {
	t.Parallel()

	client, err := lastfm.New("api-key")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	runner, err := NewRunner(client, "alice")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(runner.checks) != 44 {
		t.Fatalf("unexpected check count: got=%d want=%d", len(runner.checks), 44)
	}
}

func TestRunnerShouldAggregateResults(t *testing.T) {
	t.Parallel()

	runner := newRunnerWithChecks([]Check{
		{Name: "ok", Run: func(context.Context) error { return nil }},
		{Name: "api", Run: func(context.Context) error { return &lastfm.APIError{Code: 10, Message: "api failed"} }},
		{Name: "decode", Run: func(context.Context) error { return errors.New("decode response json: bad") }},
		{Name: "parameter", Run: func(context.Context) error { return fmt.Errorf("invalid input: %w", lastfm.ErrInvalidParameter) }},
		{Name: "http", Run: func(context.Context) error { return fmt.Errorf("http status failed: %w", lastfm.ErrHTTPResponse) }},
	})

	results, summary := runner.Run(context.Background())
	if summary.Total != 5 || summary.Passed != 1 || summary.Failed != 4 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
	if len(results) != 5 {
		t.Fatalf("unexpected results length: %d", len(results))
	}
	if results[1].FailureKind != FailureAPI {
		t.Fatalf("unexpected failure kind for api result: %s", results[1].FailureKind)
	}
	if results[2].FailureKind != FailureDecode {
		t.Fatalf("unexpected failure kind for decode result: %s", results[2].FailureKind)
	}
	if results[3].FailureKind != FailureParameter {
		t.Fatalf("unexpected failure kind for parameter result: %s", results[3].FailureKind)
	}
	if results[4].FailureKind != FailureHTTP {
		t.Fatalf("unexpected failure kind for http result: %s", results[4].FailureKind)
	}
}
