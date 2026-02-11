package lastfm

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestUserMethodsShouldSendExpectedQueryAndDecodeResponse(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name     string
		method   string
		response any
		expected map[string]string
		call     func(*UserService) error
	}

	tests := []testCase{
		{
			name:     "GetFriends",
			method:   "user.getFriends",
			response: map[string]any{"friends": map[string]any{"user": []any{}, "@attr": map[string]string{"page": "1"}}},
			expected: map[string]string{"user": "alice", "recenttracks": "1", "page": "2", "limit": "10"},
			call: func(s *UserService) error {
				_, err := s.GetFriends(context.Background(), UserGetFriendsParams{
					User: "alice", RecentTracks: true, Page: 2, Limit: 10,
				})
				return err
			},
		},
		{
			name:     "GetInfo",
			method:   "user.getInfo",
			response: map[string]any{"user": map[string]string{"name": "alice"}},
			expected: map[string]string{"user": "alice"},
			call: func(s *UserService) error {
				_, err := s.GetInfo(context.Background(), UserGetInfoParams{User: "alice"})
				return err
			},
		},
		{
			name:     "GetLovedTracks",
			method:   "user.getLovedTracks",
			response: map[string]any{"lovedtracks": map[string]any{"track": []any{}, "@attr": map[string]string{"page": "1"}}},
			expected: map[string]string{"user": "alice", "page": "1", "limit": "5"},
			call: func(s *UserService) error {
				_, err := s.GetLovedTracks(context.Background(), UserGetLovedTracksParams{User: "alice", Page: 1, Limit: 5})
				return err
			},
		},
		{
			name:   "GetPersonalTags",
			method: "user.getPersonalTags",
			response: map[string]any{
				"taggings": map[string]any{
					"artists": map[string]any{"artist": []any{}},
					"albums":  map[string]any{"album": []any{}},
					"tracks":  map[string]any{"track": []any{}},
					"@attr":   map[string]string{"page": "1"},
				},
			},
			expected: map[string]string{"user": "alice", "tag": "rock", "taggingtype": "artist", "page": "3", "limit": "4"},
			call: func(s *UserService) error {
				_, err := s.GetPersonalTags(context.Background(), UserGetPersonalTagsParams{
					User: "alice", Tag: "rock", TaggingType: "artist", Page: 3, Limit: 4,
				})
				return err
			},
		},
		{
			name:     "GetRecentTracks",
			method:   "user.getRecentTracks",
			response: map[string]any{"recenttracks": map[string]any{"track": []any{}, "@attr": map[string]string{"page": "1"}}},
			expected: map[string]string{"user": "alice", "from": "1", "to": "2", "page": "1", "limit": "50", "extended": "1"},
			call: func(s *UserService) error {
				_, err := s.GetRecentTracks(context.Background(), UserGetRecentTracksParams{
					User: "alice", From: 1, To: 2, Page: 1, Limit: 50, Extended: true,
				})
				return err
			},
		},
		{
			name:     "GetTopAlbums",
			method:   "user.getTopAlbums",
			response: map[string]any{"topalbums": map[string]any{"album": []any{}, "@attr": map[string]string{"page": "1"}}},
			expected: map[string]string{"user": "alice", "period": "7day", "page": "2", "limit": "7"},
			call: func(s *UserService) error {
				_, err := s.GetTopAlbums(context.Background(), UserGetTopParams{User: "alice", Period: "7day", Page: 2, Limit: 7})
				return err
			},
		},
		{
			name:     "GetTopArtists",
			method:   "user.getTopArtists",
			response: map[string]any{"topartists": map[string]any{"artist": []any{}, "@attr": map[string]string{"page": "1"}}},
			expected: map[string]string{"user": "alice", "period": "1month", "page": "3", "limit": "6"},
			call: func(s *UserService) error {
				_, err := s.GetTopArtists(context.Background(), UserGetTopParams{User: "alice", Period: "1month", Page: 3, Limit: 6})
				return err
			},
		},
		{
			name:     "GetTopTags",
			method:   "user.getTopTags",
			response: map[string]any{"toptags": map[string]any{"tag": []any{}, "@attr": map[string]string{"page": "1"}}},
			expected: map[string]string{"user": "alice"},
			call: func(s *UserService) error {
				_, err := s.GetTopTags(context.Background(), UserGetTopTagsParams{User: "alice"})
				return err
			},
		},
		{
			name:     "GetTopTracks",
			method:   "user.getTopTracks",
			response: map[string]any{"toptracks": map[string]any{"track": []any{}, "@attr": map[string]string{"page": "1"}}},
			expected: map[string]string{"user": "alice", "period": "12month", "page": "4", "limit": "9"},
			call: func(s *UserService) error {
				_, err := s.GetTopTracks(context.Background(), UserGetTopParams{User: "alice", Period: "12month", Page: 4, Limit: 9})
				return err
			},
		},
		{
			name:     "GetWeeklyAlbumChart",
			method:   "user.getWeeklyAlbumChart",
			response: map[string]any{"weeklyalbumchart": map[string]any{"album": []any{}, "@attr": map[string]string{"from": "1", "to": "2", "user": "alice"}}},
			expected: map[string]string{"user": "alice", "from": "1", "to": "2"},
			call: func(s *UserService) error {
				_, err := s.GetWeeklyAlbumChart(context.Background(), UserGetWeeklyChartParams{User: "alice", From: 1, To: 2})
				return err
			},
		},
		{
			name:     "GetWeeklyArtistChart",
			method:   "user.getWeeklyArtistChart",
			response: map[string]any{"weeklyartistchart": map[string]any{"artist": []any{}, "@attr": map[string]string{"from": "1", "to": "2", "user": "alice"}}},
			expected: map[string]string{"user": "alice", "from": "1", "to": "2"},
			call: func(s *UserService) error {
				_, err := s.GetWeeklyArtistChart(context.Background(), UserGetWeeklyChartParams{User: "alice", From: 1, To: 2})
				return err
			},
		},
		{
			name:     "GetWeeklyChartList",
			method:   "user.getWeeklyChartList",
			response: map[string]any{"weeklychartlist": map[string]any{"chart": []any{}, "@attr": map[string]string{"user": "alice"}}},
			expected: map[string]string{"user": "alice"},
			call: func(s *UserService) error {
				_, err := s.GetWeeklyChartList(context.Background(), UserGetWeeklyChartListParams{User: "alice"})
				return err
			},
		},
		{
			name:     "GetWeeklyTrackChart",
			method:   "user.getWeeklyTrackChart",
			response: map[string]any{"weeklytrackchart": map[string]any{"track": []any{}, "@attr": map[string]string{"from": "1", "to": "2", "user": "alice"}}},
			expected: map[string]string{"user": "alice", "from": "1", "to": "2"},
			call: func(s *UserService) error {
				_, err := s.GetWeeklyTrackChart(context.Background(), UserGetWeeklyChartParams{User: "alice", From: 1, To: 2})
				return err
			},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assertCommonQuery(t, r.URL.Query(), tc.method)
				for key, want := range tc.expected {
					if got := r.URL.Query().Get(key); got != want {
						t.Fatalf("unexpected query %s: got=%s want=%s", key, got, want)
					}
				}
				writeJSON(t, w, tc.response)
			})

			if err := tc.call(client.User); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestUserMethodShouldReturnAPIError(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assertCommonQuery(t, r.URL.Query(), "user.getInfo")
		writeJSON(t, w, map[string]any{"error": 17, "message": "invalid method"})
	})

	_, err := client.User.GetInfo(context.Background(), UserGetInfoParams{User: "alice"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %v", err)
	}
}

func TestUserMethodShouldReturnDecodeErrorWhenJSONIsMalformed(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assertCommonQuery(t, r.URL.Query(), "user.getRecentTracks")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"recenttracks":`))
	})

	_, err := client.User.GetRecentTracks(context.Background(), UserGetRecentTracksParams{User: "alice"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestUserMethodShouldValidateRequiredParameters(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("request should not be sent for validation errors")
	})

	cases := []struct {
		name string
		call func() error
		want error
	}{
		{
			name: "GetInfo missing user",
			call: func() error {
				_, err := client.User.GetInfo(context.Background(), UserGetInfoParams{})
				return err
			},
			want: ErrMissingParameter,
		},
		{
			name: "GetPersonalTags missing taggingtype",
			call: func() error {
				_, err := client.User.GetPersonalTags(context.Background(), UserGetPersonalTagsParams{User: "alice", Tag: "rock"})
				return err
			},
			want: ErrMissingParameter,
		},
		{
			name: "GetPersonalTags invalid taggingtype",
			call: func() error {
				_, err := client.User.GetPersonalTags(context.Background(), UserGetPersonalTagsParams{
					User: "alice", Tag: "rock", TaggingType: "invalid",
				})
				return err
			},
			want: ErrInvalidParameter,
		},
		{
			name: "GetWeeklyChartList missing user",
			call: func() error {
				_, err := client.User.GetWeeklyChartList(context.Background(), UserGetWeeklyChartListParams{})
				return err
			},
			want: ErrMissingParameter,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call()
			if !errors.Is(err, tc.want) {
				t.Fatalf("expected %v, got %v", tc.want, err)
			}
		})
	}
}

func TestUserGetTopShouldReturnErrorWhenMethodIsUnknown(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("request should not be sent for unknown method")
	})

	err := client.User.getTop(
		context.Background(),
		"user.getTopUnknown",
		UserGetTopParams{User: "alice"},
		&UserGetTopTracksResponse{},
	)
	if !errors.Is(err, ErrInvalidParameter) {
		t.Fatalf("expected ErrInvalidParameter, got %v", err)
	}
}
