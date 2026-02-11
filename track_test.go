package lastfm

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestTrackMethodsShouldSendExpectedQueryAndDecodeResponse(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name     string
		method   string
		response any
		expected map[string]string
		call     func(*TrackService) error
	}

	tests := []testCase{
		{
			name:     "GetCorrection",
			method:   "track.getCorrection",
			response: map[string]any{"corrections": map[string]any{"correction": map[string]any{"track": map[string]any{"name": "Believe"}}}},
			expected: map[string]string{"artist": "Cher", "track": "Believe"},
			call: func(s *TrackService) error {
				_, err := s.GetCorrection(context.Background(), TrackGetCorrectionParams{Artist: "Cher", Track: "Believe"})
				return err
			},
		},
		{
			name:     "GetInfo",
			method:   "track.getInfo",
			response: map[string]any{"track": map[string]string{"name": "Believe"}},
			expected: map[string]string{"artist": "Cher", "track": "Believe", "username": "alice", "autocorrect": "1"},
			call: func(s *TrackService) error {
				_, err := s.GetInfo(context.Background(), TrackGetInfoParams{
					Artist: "Cher", Track: "Believe", Username: "alice", Autocorrect: true,
				})
				return err
			},
		},
		{
			name:     "GetSimilar",
			method:   "track.getSimilar",
			response: map[string]any{"similartracks": map[string]any{"track": []any{}, "@attr": map[string]string{"artist": "Cher", "track": "Believe"}}},
			expected: map[string]string{"mbid": "mbid-1", "limit": "10", "autocorrect": "1"},
			call: func(s *TrackService) error {
				_, err := s.GetSimilar(context.Background(), TrackGetSimilarParams{MBID: "mbid-1", Limit: 10, Autocorrect: true})
				return err
			},
		},
		{
			name:     "GetTags",
			method:   "track.getTags",
			response: map[string]any{"tags": map[string]any{"tag": []any{}, "@attr": map[string]string{"artist": "Cher", "track": "Believe"}}},
			expected: map[string]string{"artist": "Cher", "track": "Believe", "user": "alice", "autocorrect": "1"},
			call: func(s *TrackService) error {
				_, err := s.GetTags(context.Background(), TrackGetTagsParams{
					Artist: "Cher", Track: "Believe", User: "alice", Autocorrect: true,
				})
				return err
			},
		},
		{
			name:     "GetTopTags",
			method:   "track.getTopTags",
			response: map[string]any{"toptags": map[string]any{"tag": []any{}, "@attr": map[string]string{"artist": "Cher", "track": "Believe"}}},
			expected: map[string]string{"artist": "Cher", "track": "Believe", "autocorrect": "1"},
			call: func(s *TrackService) error {
				_, err := s.GetTopTags(context.Background(), TrackGetTopTagsParams{Artist: "Cher", Track: "Believe", Autocorrect: true})
				return err
			},
		},
		{
			name:   "Search",
			method: "track.search",
			response: map[string]any{
				"results": map[string]any{
					"trackmatches":            map[string]any{"track": []any{}},
					"opensearch:Query":        map[string]string{"#text": "", "role": "", "searchTerms": "believe", "startPage": "1"},
					"opensearch:totalResults": "0",
					"opensearch:startIndex":   "0",
					"opensearch:itemsPerPage": "30",
				},
			},
			expected: map[string]string{"track": "believe", "artist": "cher", "page": "2", "limit": "40"},
			call: func(s *TrackService) error {
				_, err := s.Search(context.Background(), TrackSearchParams{Track: "believe", Artist: "cher", Page: 2, Limit: 40})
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

			if err := tc.call(client.Track); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestTrackMethodShouldReturnAPIError(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assertCommonQuery(t, r.URL.Query(), "track.getInfo")
		writeJSON(t, w, map[string]any{"error": 9, "message": "invalid track"})
	})

	_, err := client.Track.GetInfo(context.Background(), TrackGetInfoParams{Artist: "Cher", Track: "Believe"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %v", err)
	}
}

func TestTrackMethodShouldReturnDecodeErrorWhenJSONIsMalformed(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assertCommonQuery(t, r.URL.Query(), "track.search")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"results":`))
	})

	_, err := client.Track.Search(context.Background(), TrackSearchParams{Track: "believe"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestTrackMethodShouldValidateRequiredParameters(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("request should not be sent for validation errors")
	})

	cases := []struct {
		name string
		call func() error
	}{
		{
			name: "GetCorrection missing track",
			call: func() error {
				_, err := client.Track.GetCorrection(context.Background(), TrackGetCorrectionParams{Artist: "Cher"})
				return err
			},
		},
		{
			name: "GetInfo missing artist/track/mbid",
			call: func() error {
				_, err := client.Track.GetInfo(context.Background(), TrackGetInfoParams{})
				return err
			},
		},
		{
			name: "GetInfo whitespace mbid without artist and track",
			call: func() error {
				_, err := client.Track.GetInfo(context.Background(), TrackGetInfoParams{MBID: "   "})
				return err
			},
		},
		{
			name: "Search missing track",
			call: func() error {
				_, err := client.Track.Search(context.Background(), TrackSearchParams{})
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
