package lastfm

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestArtistMethodsShouldSendExpectedQueryAndDecodeResponse(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name     string
		method   string
		response any
		expected map[string]string
		forbid   []string
		call     func(*ArtistService) error
	}

	tests := []testCase{
		{
			name:     "GetCorrection",
			method:   "artist.getCorrection",
			response: map[string]any{"corrections": map[string]any{"correction": map[string]any{"artist": map[string]string{"name": "Cher", "url": "u"}}}},
			expected: map[string]string{"artist": "Cher"},
			call: func(s *ArtistService) error {
				_, err := s.GetCorrection(context.Background(), ArtistGetCorrectionParams{Artist: "Cher"})
				return err
			},
		},
		{
			name:     "GetInfo",
			method:   "artist.getInfo",
			response: map[string]any{"artist": map[string]string{"name": "Cher"}},
			expected: map[string]string{"artist": "Cher", "lang": "ja", "username": "alice", "autocorrect": "1"},
			call: func(s *ArtistService) error {
				_, err := s.GetInfo(context.Background(), ArtistGetInfoParams{Artist: "Cher", Lang: "ja", Username: "alice", Autocorrect: true})
				return err
			},
		},
		{
			name:     "GetSimilar",
			method:   "artist.getSimilar",
			response: map[string]any{"similarartists": map[string]any{"artist": []any{}, "@attr": map[string]string{"artist": "Cher"}}},
			expected: map[string]string{"mbid": "mbid-1", "limit": "11", "autocorrect": "1"},
			call: func(s *ArtistService) error {
				_, err := s.GetSimilar(context.Background(), ArtistGetSimilarParams{MBID: "mbid-1", Limit: 11, Autocorrect: true})
				return err
			},
		},
		{
			name:     "GetTags",
			method:   "artist.getTags",
			response: map[string]any{"tags": map[string]any{"tag": []any{}, "@attr": map[string]string{"artist": "Cher"}}},
			expected: map[string]string{"artist": "Cher", "user": "alice", "autocorrect": "1"},
			call: func(s *ArtistService) error {
				_, err := s.GetTags(context.Background(), ArtistGetTagsParams{Artist: "Cher", User: "alice", Autocorrect: true})
				return err
			},
		},
		{
			name:     "GetTopAlbums",
			method:   "artist.getTopAlbums",
			response: map[string]any{"topalbums": map[string]any{"album": []any{}, "@attr": map[string]string{"artist": "Cher"}}},
			expected: map[string]string{"artist": "Cher", "page": "2", "limit": "5", "autocorrect": "1"},
			call: func(s *ArtistService) error {
				_, err := s.GetTopAlbums(context.Background(), ArtistListParams{Artist: "Cher", Page: 2, Limit: 5, Autocorrect: true})
				return err
			},
		},
		{
			name:     "GetTopTags",
			method:   "artist.getTopTags",
			response: map[string]any{"toptags": map[string]any{"tag": []any{}, "@attr": map[string]string{"artist": "Cher"}}},
			expected: map[string]string{"artist": "Cher", "autocorrect": "1"},
			forbid:   []string{"page", "limit"},
			call: func(s *ArtistService) error {
				_, err := s.GetTopTags(context.Background(), ArtistGetTopTagsParams{Artist: "Cher", Autocorrect: true})
				return err
			},
		},
		{
			name:     "GetTopTracks",
			method:   "artist.getTopTracks",
			response: map[string]any{"toptracks": map[string]any{"track": []any{}, "@attr": map[string]string{"artist": "Cher"}}},
			expected: map[string]string{"artist": "Cher", "page": "1", "limit": "4"},
			call: func(s *ArtistService) error {
				_, err := s.GetTopTracks(context.Background(), ArtistListParams{Artist: "Cher", Page: 1, Limit: 4})
				return err
			},
		},
		{
			name:   "Search",
			method: "artist.search",
			response: map[string]any{
				"results": map[string]any{
					"artistmatches":           map[string]any{"artist": []any{}},
					"opensearch:Query":        map[string]string{"#text": "", "role": "", "searchTerms": "cher", "startPage": "1"},
					"opensearch:totalResults": "0",
					"opensearch:startIndex":   "0",
					"opensearch:itemsPerPage": "30",
					"@attr":                   map[string]string{"for": "cher"},
				},
			},
			expected: map[string]string{"artist": "cher", "page": "2", "limit": "20"},
			call: func(s *ArtistService) error {
				_, err := s.Search(context.Background(), ArtistSearchParams{Artist: "cher", Page: 2, Limit: 20})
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

			if err := tc.call(client.Artist); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestArtistMethodShouldReturnAPIError(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assertCommonQuery(t, r.URL.Query(), "artist.getInfo")
		writeJSON(t, w, map[string]any{"error": 11, "message": "service offline"})
	})

	_, err := client.Artist.GetInfo(context.Background(), ArtistGetInfoParams{Artist: "Cher"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %v", err)
	}
}

func TestArtistMethodShouldReturnDecodeErrorWhenJSONIsMalformed(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assertCommonQuery(t, r.URL.Query(), "artist.search")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"results":`))
	})

	_, err := client.Artist.Search(context.Background(), ArtistSearchParams{Artist: "cher"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestArtistMethodShouldValidateRequiredParameters(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("request should not be sent for validation errors")
	})

	cases := []struct {
		name string
		call func() error
	}{
		{
			name: "GetCorrection missing artist",
			call: func() error {
				_, err := client.Artist.GetCorrection(context.Background(), ArtistGetCorrectionParams{})
				return err
			},
		},
		{
			name: "GetInfo missing artist and mbid",
			call: func() error {
				_, err := client.Artist.GetInfo(context.Background(), ArtistGetInfoParams{})
				return err
			},
		},
		{
			name: "GetInfo whitespace artist without mbid",
			call: func() error {
				_, err := client.Artist.GetInfo(context.Background(), ArtistGetInfoParams{Artist: "   "})
				return err
			},
		},
		{
			name: "GetInfo whitespace mbid without artist",
			call: func() error {
				_, err := client.Artist.GetInfo(context.Background(), ArtistGetInfoParams{MBID: "   "})
				return err
			},
		},
		{
			name: "Search missing artist",
			call: func() error {
				_, err := client.Artist.Search(context.Background(), ArtistSearchParams{})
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
