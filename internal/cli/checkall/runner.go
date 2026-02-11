package checkall

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Sigumaa/lastfmgo"
)

var ErrInvalidRunner = errors.New("invalid checkall runner")

type Check struct {
	Name string
	Run  func(context.Context) error
}

type Result struct {
	Name        string
	Passed      bool
	FailureKind FailureKind
	Err         error
}

type Summary struct {
	Total  int
	Passed int
	Failed int
}

type Runner struct {
	checks []Check
}

func NewRunner(client *lastfm.Client, user string) (*Runner, error) {
	if client == nil {
		return nil, fmt.Errorf("client is required: %w", ErrInvalidRunner)
	}
	if strings.TrimSpace(user) == "" {
		return nil, fmt.Errorf("user is required: %w", ErrInvalidRunner)
	}
	if err := validateClient(client); err != nil {
		return nil, err
	}

	checks := buildChecks(client, strings.TrimSpace(user))
	return &Runner{checks: checks}, nil
}

func (r *Runner) Run(ctx context.Context) ([]Result, Summary) {
	summary := Summary{Total: len(r.checks)}
	results := make([]Result, 0, len(r.checks))

	for _, check := range r.checks {
		err := check.Run(ctx)
		if err != nil {
			results = append(results, Result{
				Name:        check.Name,
				Passed:      false,
				FailureKind: Classify(err),
				Err:         err,
			})
			summary.Failed++
			continue
		}

		results = append(results, Result{Name: check.Name, Passed: true})
		summary.Passed++
	}

	return results, summary
}

func newRunnerWithChecks(checks []Check) *Runner {
	return &Runner{checks: checks}
}

func validateClient(client *lastfm.Client) error {
	if client.User == nil {
		return fmt.Errorf("user service is required: %w", ErrInvalidRunner)
	}
	if client.Artist == nil {
		return fmt.Errorf("artist service is required: %w", ErrInvalidRunner)
	}
	if client.Album == nil {
		return fmt.Errorf("album service is required: %w", ErrInvalidRunner)
	}
	if client.Track == nil {
		return fmt.Errorf("track service is required: %w", ErrInvalidRunner)
	}
	if client.Chart == nil {
		return fmt.Errorf("chart service is required: %w", ErrInvalidRunner)
	}
	if client.Tag == nil {
		return fmt.Errorf("tag service is required: %w", ErrInvalidRunner)
	}
	if client.Geo == nil {
		return fmt.Errorf("geo service is required: %w", ErrInvalidRunner)
	}
	if client.Library == nil {
		return fmt.Errorf("library service is required: %w", ErrInvalidRunner)
	}
	return nil
}

func buildChecks(client *lastfm.Client, user string) []Check {
	const (
		sampleArtist  = "Cher"
		sampleAlbum   = "Believe"
		sampleTrack   = "Believe"
		sampleTag     = "rock"
		sampleCountry = "Japan"
		samplePeriod  = "7day"
	)

	return []Check{
		{Name: "user.getFriends", Run: func(ctx context.Context) error {
			_, err := client.User.GetFriends(ctx, lastfm.UserGetFriendsParams{User: user, Limit: 1, Page: 1})
			return err
		}},
		{Name: "user.getInfo", Run: func(ctx context.Context) error {
			_, err := client.User.GetInfo(ctx, lastfm.UserGetInfoParams{User: user})
			return err
		}},
		{Name: "user.getLovedTracks", Run: func(ctx context.Context) error {
			_, err := client.User.GetLovedTracks(ctx, lastfm.UserGetLovedTracksParams{User: user, Limit: 1, Page: 1})
			return err
		}},
		{Name: "user.getPersonalTags", Run: func(ctx context.Context) error {
			_, err := client.User.GetPersonalTags(ctx, lastfm.UserGetPersonalTagsParams{User: user, Tag: sampleTag, TaggingType: "artist", Limit: 1, Page: 1})
			return err
		}},
		{Name: "user.getRecentTracks", Run: func(ctx context.Context) error {
			_, err := client.User.GetRecentTracks(ctx, lastfm.UserGetRecentTracksParams{User: user, Limit: 1, Page: 1})
			return err
		}},
		{Name: "user.getTopAlbums", Run: func(ctx context.Context) error {
			_, err := client.User.GetTopAlbums(ctx, lastfm.UserGetTopParams{User: user, Period: samplePeriod, Limit: 1, Page: 1})
			return err
		}},
		{Name: "user.getTopArtists", Run: func(ctx context.Context) error {
			_, err := client.User.GetTopArtists(ctx, lastfm.UserGetTopParams{User: user, Period: samplePeriod, Limit: 1, Page: 1})
			return err
		}},
		{Name: "user.getTopTags", Run: func(ctx context.Context) error {
			_, err := client.User.GetTopTags(ctx, lastfm.UserGetTopTagsParams{User: user})
			return err
		}},
		{Name: "user.getTopTracks", Run: func(ctx context.Context) error {
			_, err := client.User.GetTopTracks(ctx, lastfm.UserGetTopParams{User: user, Period: samplePeriod, Limit: 1, Page: 1})
			return err
		}},
		{Name: "user.getWeeklyAlbumChart", Run: func(ctx context.Context) error {
			_, err := client.User.GetWeeklyAlbumChart(ctx, lastfm.UserGetWeeklyChartParams{User: user})
			return err
		}},
		{Name: "user.getWeeklyArtistChart", Run: func(ctx context.Context) error {
			_, err := client.User.GetWeeklyArtistChart(ctx, lastfm.UserGetWeeklyChartParams{User: user})
			return err
		}},
		{Name: "user.getWeeklyChartList", Run: func(ctx context.Context) error {
			_, err := client.User.GetWeeklyChartList(ctx, lastfm.UserGetWeeklyChartListParams{User: user})
			return err
		}},
		{Name: "user.getWeeklyTrackChart", Run: func(ctx context.Context) error {
			_, err := client.User.GetWeeklyTrackChart(ctx, lastfm.UserGetWeeklyChartParams{User: user})
			return err
		}},
		{Name: "artist.getCorrection", Run: func(ctx context.Context) error {
			_, err := client.Artist.GetCorrection(ctx, lastfm.ArtistGetCorrectionParams{Artist: sampleArtist})
			return err
		}},
		{Name: "artist.getInfo", Run: func(ctx context.Context) error {
			_, err := client.Artist.GetInfo(ctx, lastfm.ArtistGetInfoParams{Artist: sampleArtist, Username: user})
			return err
		}},
		{Name: "artist.getSimilar", Run: func(ctx context.Context) error {
			_, err := client.Artist.GetSimilar(ctx, lastfm.ArtistGetSimilarParams{Artist: sampleArtist, Limit: 1})
			return err
		}},
		{Name: "artist.getTags", Run: func(ctx context.Context) error {
			_, err := client.Artist.GetTags(ctx, lastfm.ArtistGetTagsParams{Artist: sampleArtist, User: user})
			return err
		}},
		{Name: "artist.getTopAlbums", Run: func(ctx context.Context) error {
			_, err := client.Artist.GetTopAlbums(ctx, lastfm.ArtistListParams{Artist: sampleArtist, Limit: 1, Page: 1})
			return err
		}},
		{Name: "artist.getTopTags", Run: func(ctx context.Context) error {
			_, err := client.Artist.GetTopTags(ctx, lastfm.ArtistGetTopTagsParams{Artist: sampleArtist})
			return err
		}},
		{Name: "artist.getTopTracks", Run: func(ctx context.Context) error {
			_, err := client.Artist.GetTopTracks(ctx, lastfm.ArtistListParams{Artist: sampleArtist, Limit: 1, Page: 1})
			return err
		}},
		{Name: "artist.search", Run: func(ctx context.Context) error {
			_, err := client.Artist.Search(ctx, lastfm.ArtistSearchParams{Artist: sampleArtist, Limit: 1, Page: 1})
			return err
		}},
		{Name: "album.getInfo", Run: func(ctx context.Context) error {
			_, err := client.Album.GetInfo(ctx, lastfm.AlbumGetInfoParams{Artist: sampleArtist, Album: sampleAlbum, Username: user})
			return err
		}},
		{Name: "album.getTags", Run: func(ctx context.Context) error {
			_, err := client.Album.GetTags(ctx, lastfm.AlbumGetTagsParams{Artist: sampleArtist, Album: sampleAlbum, User: user})
			return err
		}},
		{Name: "album.getTopTags", Run: func(ctx context.Context) error {
			_, err := client.Album.GetTopTags(ctx, lastfm.AlbumGetTopTagsParams{Artist: sampleArtist, Album: sampleAlbum})
			return err
		}},
		{Name: "album.search", Run: func(ctx context.Context) error {
			_, err := client.Album.Search(ctx, lastfm.AlbumSearchParams{Album: sampleAlbum, Limit: 1, Page: 1})
			return err
		}},
		{Name: "track.getCorrection", Run: func(ctx context.Context) error {
			_, err := client.Track.GetCorrection(ctx, lastfm.TrackGetCorrectionParams{Artist: sampleArtist, Track: sampleTrack})
			return err
		}},
		{Name: "track.getInfo", Run: func(ctx context.Context) error {
			_, err := client.Track.GetInfo(ctx, lastfm.TrackGetInfoParams{Artist: sampleArtist, Track: sampleTrack, Username: user})
			return err
		}},
		{Name: "track.getSimilar", Run: func(ctx context.Context) error {
			_, err := client.Track.GetSimilar(ctx, lastfm.TrackGetSimilarParams{Artist: sampleArtist, Track: sampleTrack, Limit: 1})
			return err
		}},
		{Name: "track.getTags", Run: func(ctx context.Context) error {
			_, err := client.Track.GetTags(ctx, lastfm.TrackGetTagsParams{Artist: sampleArtist, Track: sampleTrack, User: user})
			return err
		}},
		{Name: "track.getTopTags", Run: func(ctx context.Context) error {
			_, err := client.Track.GetTopTags(ctx, lastfm.TrackGetTopTagsParams{Artist: sampleArtist, Track: sampleTrack})
			return err
		}},
		{Name: "track.search", Run: func(ctx context.Context) error {
			_, err := client.Track.Search(ctx, lastfm.TrackSearchParams{Track: sampleTrack, Artist: sampleArtist, Limit: 1, Page: 1})
			return err
		}},
		{Name: "chart.getTopArtists", Run: func(ctx context.Context) error {
			_, err := client.Chart.GetTopArtists(ctx, lastfm.ChartGetTopParams{Page: 1, Limit: 1})
			return err
		}},
		{Name: "chart.getTopTags", Run: func(ctx context.Context) error {
			_, err := client.Chart.GetTopTags(ctx, lastfm.ChartGetTopParams{Page: 1, Limit: 1})
			return err
		}},
		{Name: "chart.getTopTracks", Run: func(ctx context.Context) error {
			_, err := client.Chart.GetTopTracks(ctx, lastfm.ChartGetTopParams{Page: 1, Limit: 1})
			return err
		}},
		{Name: "tag.getInfo", Run: func(ctx context.Context) error {
			_, err := client.Tag.GetInfo(ctx, lastfm.TagGetInfoParams{Tag: sampleTag})
			return err
		}},
		{Name: "tag.getSimilar", Run: func(ctx context.Context) error {
			_, err := client.Tag.GetSimilar(ctx, lastfm.TagBaseParams{Tag: sampleTag})
			return err
		}},
		{Name: "tag.getTopAlbums", Run: func(ctx context.Context) error {
			_, err := client.Tag.GetTopAlbums(ctx, lastfm.TagGetTopParams{Tag: sampleTag, Page: 1, Limit: 1})
			return err
		}},
		{Name: "tag.getTopArtists", Run: func(ctx context.Context) error {
			_, err := client.Tag.GetTopArtists(ctx, lastfm.TagGetTopParams{Tag: sampleTag, Page: 1, Limit: 1})
			return err
		}},
		{Name: "tag.getTopTags", Run: func(ctx context.Context) error {
			_, err := client.Tag.GetTopTags(ctx, lastfm.TagGetTopTagsParams{})
			return err
		}},
		{Name: "tag.getTopTracks", Run: func(ctx context.Context) error {
			_, err := client.Tag.GetTopTracks(ctx, lastfm.TagGetTopParams{Tag: sampleTag, Page: 1, Limit: 1})
			return err
		}},
		{Name: "tag.getWeeklyChartList", Run: func(ctx context.Context) error {
			_, err := client.Tag.GetWeeklyChartList(ctx, lastfm.TagBaseParams{Tag: sampleTag})
			return err
		}},
		{Name: "geo.getTopArtists", Run: func(ctx context.Context) error {
			_, err := client.Geo.GetTopArtists(ctx, lastfm.GeoGetTopArtistsParams{Country: sampleCountry, Page: 1, Limit: 1})
			return err
		}},
		{Name: "geo.getTopTracks", Run: func(ctx context.Context) error {
			_, err := client.Geo.GetTopTracks(ctx, lastfm.GeoGetTopTracksParams{Country: sampleCountry, Page: 1, Limit: 1})
			return err
		}},
		{Name: "library.getArtists", Run: func(ctx context.Context) error {
			_, err := client.Library.GetArtists(ctx, lastfm.LibraryGetArtistsParams{User: user, Page: 1, Limit: 1})
			return err
		}},
	}
}
