package nowplaying

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/Sigumaa/lastfmgo"
)

func TestNewRunnerShouldValidateInputs(t *testing.T) {
	t.Parallel()

	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}
	fetcher := &stubFetcher{}

	tests := []struct {
		name     string
		fetcher  RecentTracksFetcher
		user     string
		interval time.Duration
		out      io.Writer
		errOut   io.Writer
	}{
		{name: "missing fetcher", user: "alice", interval: time.Second, out: out, errOut: errOut},
		{name: "missing user", fetcher: fetcher, user: "", interval: time.Second, out: out, errOut: errOut},
		{name: "invalid interval", fetcher: fetcher, user: "alice", interval: 0, out: out, errOut: errOut},
		{name: "missing out writer", fetcher: fetcher, user: "alice", interval: time.Second, errOut: errOut},
		{name: "missing err writer", fetcher: fetcher, user: "alice", interval: time.Second, out: out},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewRunner(tc.fetcher, tc.user, tc.interval, tc.out, tc.errOut)
			if !errors.Is(err, ErrInvalidRunner) {
				t.Fatalf("expected ErrInvalidRunner, got %v", err)
			}
		})
	}
}

func TestPollOnceShouldReturnNowPlayingState(t *testing.T) {
	t.Parallel()

	now := time.Unix(1700000000, 0).UTC()
	runner, err := NewRunner(
		&stubFetcher{
			responses: []fetchResponse{{
				response: lastfm.UserGetRecentTracksResponse{
					RecentTracks: lastfm.UserRecentTracks{
						Track: lastfm.OneOrMany[lastfm.UserRecentTrack]{
							{
								Name:   "Believe",
								Artist: lastfm.TextReference{Text: "Cher"},
								Album:  lastfm.TextReference{Text: "Believe"},
								Attr:   lastfm.UserRecentTrackAttr{NowPlaying: "true"},
							},
						},
					},
				},
			}},
		},
		"alice",
		time.Second,
		&bytes.Buffer{},
		&bytes.Buffer{},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	runner.now = func() time.Time { return now }

	snapshot, err := runner.PollOnce(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if snapshot.State != "NOW_PLAYING" {
		t.Fatalf("unexpected state: got=%s want=NOW_PLAYING", snapshot.State)
	}
	if snapshot.Artist != "Cher" || snapshot.Track != "Believe" || snapshot.Album != "Believe" {
		t.Fatalf("unexpected snapshot: %+v", snapshot)
	}
	if !snapshot.FetchedAt.Equal(now) {
		t.Fatalf("unexpected fetched at: got=%s want=%s", snapshot.FetchedAt, now)
	}
}

func TestPollOnceShouldReturnNoTrackState(t *testing.T) {
	t.Parallel()

	runner, err := NewRunner(
		&stubFetcher{
			responses: []fetchResponse{{
				response: lastfm.UserGetRecentTracksResponse{RecentTracks: lastfm.UserRecentTracks{}},
			}},
		},
		"alice",
		time.Second,
		&bytes.Buffer{},
		&bytes.Buffer{},
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	snapshot, err := runner.PollOnce(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if snapshot.State != "NO_TRACK" {
		t.Fatalf("unexpected state: got=%s want=NO_TRACK", snapshot.State)
	}
}

func TestRunShouldContinueAfterAPIError(t *testing.T) {
	t.Parallel()

	fetcher := &stubFetcher{
		responses: []fetchResponse{
			{err: fmt.Errorf("temporary failure")},
			{
				response: lastfm.UserGetRecentTracksResponse{
					RecentTracks: lastfm.UserRecentTracks{
						Track: lastfm.OneOrMany[lastfm.UserRecentTrack]{
							{
								Name:   "Believe",
								Artist: lastfm.TextReference{Text: "Cher"},
								Album:  lastfm.TextReference{Text: "Believe"},
							},
						},
					},
				},
			},
		},
	}

	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}
	runner, err := NewRunner(fetcher, "alice", time.Second, out, errOut)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	runner.now = func() time.Time { return time.Unix(1700000000, 0).UTC() }
	waitCalls := 0
	runner.wait = func(context.Context, time.Duration) error {
		waitCalls++
		if waitCalls == 1 {
			return nil
		}
		return context.Canceled
	}

	if err := runner.Run(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(errOut.String(), "temporary failure") {
		t.Fatalf("expected error output to contain API error, got=%q", errOut.String())
	}
	if !strings.Contains(out.String(), "state=LAST_PLAYED") {
		t.Fatalf("expected output to contain successful poll, got=%q", out.String())
	}
}

func TestPollOnceShouldDecodeSingleTrackObjectFromAPIResponse(t *testing.T) {
	t.Parallel()

	httpClient := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			query := req.URL.Query()
			if query.Get("method") != "user.getRecentTracks" {
				t.Fatalf("unexpected method: %s", query.Get("method"))
			}
			if query.Get("user") != "alice" {
				t.Fatalf("unexpected user: %s", query.Get("user"))
			}
			if query.Get("page") != "1" || query.Get("limit") != "1" {
				t.Fatalf("unexpected paging params: page=%s limit=%s", query.Get("page"), query.Get("limit"))
			}

			body := `{
			"recenttracks": {
				"track": {
					"name": "Believe",
					"artist": {"#text": "Cher", "mbid": ""},
					"album": {"#text": "Believe", "mbid": ""},
					"@attr": {"nowplaying": "1"}
				}
			}
		}`
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       io.NopCloser(strings.NewReader(body)),
				Request:    req,
			}, nil
		}),
	}

	client, err := lastfm.New(
		"api-key",
		lastfm.WithBaseURL("https://example.com/2.0/"),
		lastfm.WithHTTPClient(httpClient),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	runner, err := NewRunner(client.User, "alice", time.Second, &bytes.Buffer{}, &bytes.Buffer{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	snapshot, err := runner.PollOnce(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if snapshot.State != "NOW_PLAYING" {
		t.Fatalf("unexpected state: got=%s want=NOW_PLAYING", snapshot.State)
	}
	if snapshot.Artist != "Cher" || snapshot.Track != "Believe" || snapshot.Album != "Believe" {
		t.Fatalf("unexpected snapshot: %+v", snapshot)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

type fetchResponse struct {
	response lastfm.UserGetRecentTracksResponse
	err      error
}

type stubFetcher struct {
	responses []fetchResponse
	index     int
}

func (f *stubFetcher) GetRecentTracks(_ context.Context, _ lastfm.UserGetRecentTracksParams) (lastfm.UserGetRecentTracksResponse, error) {
	if f.index >= len(f.responses) {
		return lastfm.UserGetRecentTracksResponse{}, fmt.Errorf("unexpected fetch call")
	}
	result := f.responses[f.index]
	f.index++
	if result.err != nil {
		return lastfm.UserGetRecentTracksResponse{}, result.err
	}
	return result.response, nil
}
