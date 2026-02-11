package lastfm

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestTagMethodsShouldSendExpectedQueryAndDecodeResponse(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name     string
		method   string
		response any
		expected map[string]string
		forbid   []string
		call     func(*TagService) error
	}

	tests := []testCase{
		{
			name:     "GetInfo",
			method:   "tag.getInfo",
			response: map[string]any{"tag": map[string]string{"name": "rock"}},
			expected: map[string]string{"tag": "rock", "lang": "ja"},
			call: func(s *TagService) error {
				_, err := s.GetInfo(context.Background(), TagGetInfoParams{Tag: "rock", Lang: "ja"})
				return err
			},
		},
		{
			name:     "GetSimilar",
			method:   "tag.getSimilar",
			response: map[string]any{"similartags": map[string]any{"tag": []any{}}},
			expected: map[string]string{"tag": "rock"},
			call: func(s *TagService) error {
				_, err := s.GetSimilar(context.Background(), TagBaseParams{Tag: "rock"})
				return err
			},
		},
		{
			name:     "GetTopAlbums",
			method:   "tag.getTopAlbums",
			response: map[string]any{"albums": map[string]any{"album": []any{}, "@attr": map[string]string{"tag": "rock"}}},
			expected: map[string]string{"tag": "rock", "page": "2", "limit": "9"},
			call: func(s *TagService) error {
				_, err := s.GetTopAlbums(context.Background(), TagGetTopParams{Tag: "rock", Page: 2, Limit: 9})
				return err
			},
		},
		{
			name:     "GetTopArtists",
			method:   "tag.getTopArtists",
			response: map[string]any{"topartists": map[string]any{"artist": []any{}, "@attr": map[string]string{"tag": "rock"}}},
			expected: map[string]string{"tag": "rock", "page": "3", "limit": "6"},
			call: func(s *TagService) error {
				_, err := s.GetTopArtists(context.Background(), TagGetTopParams{Tag: "rock", Page: 3, Limit: 6})
				return err
			},
		},
		{
			name:     "GetTopTags",
			method:   "tag.getTopTags",
			response: map[string]any{"toptags": map[string]any{"tag": []any{}, "@attr": map[string]string{"tag": "rock"}}},
			expected: map[string]string{},
			forbid:   []string{"tag", "page", "limit"},
			call: func(s *TagService) error {
				_, err := s.GetTopTags(context.Background(), TagGetTopTagsParams{})
				return err
			},
		},
		{
			name:     "GetTopTracks",
			method:   "tag.getTopTracks",
			response: map[string]any{"tracks": map[string]any{"track": []any{}, "@attr": map[string]string{"tag": "rock"}}},
			expected: map[string]string{"tag": "rock", "page": "4", "limit": "7"},
			call: func(s *TagService) error {
				_, err := s.GetTopTracks(context.Background(), TagGetTopParams{Tag: "rock", Page: 4, Limit: 7})
				return err
			},
		},
		{
			name:     "GetWeeklyChartList",
			method:   "tag.getWeeklyChartList",
			response: map[string]any{"weeklychartlist": map[string]any{"chart": []any{}, "@attr": map[string]string{"tag": "rock"}}},
			expected: map[string]string{"tag": "rock"},
			call: func(s *TagService) error {
				_, err := s.GetWeeklyChartList(context.Background(), TagBaseParams{Tag: "rock"})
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
				for _, key := range tc.forbid {
					if got := r.URL.Query().Get(key); got != "" {
						t.Fatalf("unexpected query %s: got=%s want empty", key, got)
					}
				}
				writeJSON(t, w, tc.response)
			})

			if err := tc.call(client.Tag); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestTagMethodShouldReturnAPIError(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assertCommonQuery(t, r.URL.Query(), "tag.getInfo")
		writeJSON(t, w, map[string]any{"error": 13, "message": "invalid tag"})
	})

	_, err := client.Tag.GetInfo(context.Background(), TagGetInfoParams{Tag: "rock"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %v", err)
	}
}

func TestTagMethodShouldReturnDecodeErrorWhenJSONIsMalformed(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assertCommonQuery(t, r.URL.Query(), "tag.getTopTracks")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tracks":`))
	})

	_, err := client.Tag.GetTopTracks(context.Background(), TagGetTopParams{Tag: "rock"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestTagMethodShouldValidateRequiredParameters(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("request should not be sent for validation errors")
	})

	cases := []struct {
		name string
		call func() error
	}{
		{
			name: "GetInfo missing tag",
			call: func() error {
				_, err := client.Tag.GetInfo(context.Background(), TagGetInfoParams{})
				return err
			},
		},
		{
			name: "GetTopAlbums missing tag",
			call: func() error {
				_, err := client.Tag.GetTopAlbums(context.Background(), TagGetTopParams{})
				return err
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call()
			if !errors.Is(err, ErrMissingParameter) {
				t.Fatalf("expected ErrMissingParameter, got %v", err)
			}
		})
	}
}
