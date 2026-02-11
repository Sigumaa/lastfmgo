package lastfm

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestGeoMethodsShouldSendExpectedQueryAndDecodeResponse(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name     string
		method   string
		response any
		expected map[string]string
		call     func(*GeoService) error
	}

	tests := []testCase{
		{
			name:     "GetTopArtists",
			method:   "geo.getTopArtists",
			response: map[string]any{"topartists": map[string]any{"artist": []any{}, "@attr": map[string]string{"country": "Japan"}}},
			expected: map[string]string{"country": "Japan", "page": "2", "limit": "5"},
			call: func(s *GeoService) error {
				_, err := s.GetTopArtists(context.Background(), GeoGetTopArtistsParams{Country: "Japan", Page: 2, Limit: 5})
				return err
			},
		},
		{
			name:     "GetTopTracks",
			method:   "geo.getTopTracks",
			response: map[string]any{"tracks": map[string]any{"track": []any{}, "@attr": map[string]string{"country": "Japan"}}},
			expected: map[string]string{"country": "Japan", "location": "Tokyo", "page": "3", "limit": "7"},
			call: func(s *GeoService) error {
				_, err := s.GetTopTracks(context.Background(), GeoGetTopTracksParams{Country: "Japan", Location: "Tokyo", Page: 3, Limit: 7})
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

			if err := tc.call(client.Geo); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestGeoMethodShouldReturnAPIError(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assertCommonQuery(t, r.URL.Query(), "geo.getTopTracks")
		writeJSON(t, w, map[string]any{"error": 99, "message": "temporary unavailable"})
	})

	_, err := client.Geo.GetTopTracks(context.Background(), GeoGetTopTracksParams{Country: "Japan"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %v", err)
	}
}

func TestGeoMethodShouldReturnDecodeErrorWhenJSONIsMalformed(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assertCommonQuery(t, r.URL.Query(), "geo.getTopArtists")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"topartists":`))
	})

	_, err := client.Geo.GetTopArtists(context.Background(), GeoGetTopArtistsParams{Country: "Japan"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestGeoMethodShouldValidateRequiredParameters(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("request should not be sent for validation errors")
	})

	_, err := client.Geo.GetTopTracks(context.Background(), GeoGetTopTracksParams{})
	if !errors.Is(err, ErrMissingParameter) {
		t.Fatalf("expected ErrMissingParameter, got %v", err)
	}
}
