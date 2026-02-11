package nowplaying

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/Sigumaa/lastfmgo"
)

var ErrInvalidRunner = errors.New("invalid nowplaying runner")

type RecentTracksFetcher interface {
	GetRecentTracks(context.Context, lastfm.UserGetRecentTracksParams) (lastfm.UserGetRecentTracksResponse, error)
}

type Snapshot struct {
	Artist    string
	Track     string
	Album     string
	State     string
	FetchedAt time.Time
}

type Runner struct {
	fetcher  RecentTracksFetcher
	user     string
	interval time.Duration
	out      io.Writer
	errOut   io.Writer
	now      func() time.Time
	wait     func(context.Context, time.Duration) error
}

func NewRunner(fetcher RecentTracksFetcher, user string, interval time.Duration, out io.Writer, errOut io.Writer) (*Runner, error) {
	if fetcher == nil {
		return nil, fmt.Errorf("fetcher is required: %w", ErrInvalidRunner)
	}
	if strings.TrimSpace(user) == "" {
		return nil, fmt.Errorf("user is required: %w", ErrInvalidRunner)
	}
	if interval <= 0 {
		return nil, fmt.Errorf("interval must be greater than zero: %w", ErrInvalidRunner)
	}
	if out == nil {
		return nil, fmt.Errorf("output writer is required: %w", ErrInvalidRunner)
	}
	if errOut == nil {
		return nil, fmt.Errorf("error writer is required: %w", ErrInvalidRunner)
	}

	return &Runner{
		fetcher:  fetcher,
		user:     strings.TrimSpace(user),
		interval: interval,
		out:      out,
		errOut:   errOut,
		now:      time.Now,
		wait:     waitWithContext,
	}, nil
}

func (r *Runner) Run(ctx context.Context) error {
	for {
		if ctx.Err() != nil {
			return nil
		}

		snapshot, err := r.PollOnce(ctx)
		if err != nil {
			_, _ = fmt.Fprintf(r.errOut, "%s error=%v\n", r.now().Format(time.RFC3339), err)
		} else {
			_, _ = fmt.Fprintln(r.out, formatSnapshot(snapshot))
		}

		if err := r.wait(ctx, r.interval); err != nil {
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return nil
			}
			return fmt.Errorf("wait for next poll: %w", err)
		}
	}
}

func (r *Runner) PollOnce(ctx context.Context) (Snapshot, error) {
	response, err := r.fetcher.GetRecentTracks(ctx, lastfm.UserGetRecentTracksParams{
		User:  r.user,
		Page:  1,
		Limit: 1,
	})
	if err != nil {
		return Snapshot{}, fmt.Errorf("call user.getRecentTracks: %w", err)
	}

	snapshot := Snapshot{FetchedAt: r.now()}
	if len(response.RecentTracks.Track) == 0 {
		snapshot.State = "NO_TRACK"
		return snapshot, nil
	}

	track := response.RecentTracks.Track[0]
	snapshot.Artist = strings.TrimSpace(track.Artist.Text)
	snapshot.Track = strings.TrimSpace(track.Name)
	snapshot.Album = strings.TrimSpace(track.Album.Text)
	snapshot.State = playbackState(track.Attr.NowPlaying)
	return snapshot, nil
}

func playbackState(nowPlaying string) string {
	normalized := strings.ToLower(strings.TrimSpace(nowPlaying))
	if normalized == "1" || normalized == "true" {
		return "NOW_PLAYING"
	}
	return "LAST_PLAYED"
}

func formatSnapshot(snapshot Snapshot) string {
	return fmt.Sprintf(
		"%s state=%s artist=%q track=%q album=%q",
		snapshot.FetchedAt.Format(time.RFC3339),
		snapshot.State,
		snapshot.Artist,
		snapshot.Track,
		snapshot.Album,
	)
}

func waitWithContext(ctx context.Context, interval time.Duration) error {
	timer := time.NewTimer(interval)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
