package lastfm

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestAlbumMethodsShouldSendExpectedQueryAndDecodeResponse(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name     string
		method   string
		response any
		expected map[string]string
		call     func(*AlbumService) error
	}

	tests := []testCase{
		{
			name:     "GetInfo",
			method:   "album.getInfo",
			response: map[string]any{"album": map[string]string{"name": "Believe"}},
			expected: map[string]string{"artist": "Cher", "album": "Believe", "lang": "ja", "username": "alice", "autocorrect": "1"},
			call: func(s *AlbumService) error {
				_, err := s.GetInfo(context.Background(), AlbumGetInfoParams{
					Artist: "Cher", Album: "Believe", Lang: "ja", Username: "alice", Autocorrect: true,
				})
				return err
			},
		},
		{
			name:     "GetTags",
			method:   "album.getTags",
			response: map[string]any{"tags": map[string]any{"tag": []any{}, "@attr": map[string]string{"artist": "Cher", "album": "Believe"}}},
			expected: map[string]string{"artist": "Cher", "album": "Believe", "user": "alice", "autocorrect": "1"},
			call: func(s *AlbumService) error {
				_, err := s.GetTags(context.Background(), AlbumGetTagsParams{
					Artist: "Cher", Album: "Believe", User: "alice", Autocorrect: true,
				})
				return err
			},
		},
		{
			name:     "GetTopTags",
			method:   "album.getTopTags",
			response: map[string]any{"toptags": map[string]any{"tag": []any{}, "@attr": map[string]string{"artist": "Cher", "album": "Believe"}}},
			expected: map[string]string{"artist": "Cher", "album": "Believe", "autocorrect": "1"},
			call: func(s *AlbumService) error {
				_, err := s.GetTopTags(context.Background(), AlbumGetTopTagsParams{Artist: "Cher", Album: "Believe", Autocorrect: true})
				return err
			},
		},
		{
			name:   "Search",
			method: "album.search",
			response: map[string]any{
				"results": map[string]any{
					"albummatches":            map[string]any{"album": []any{}},
					"opensearch:Query":        map[string]string{"#text": "", "role": "", "searchTerms": "believe", "startPage": "1"},
					"opensearch:totalResults": "0",
					"opensearch:startIndex":   "0",
					"opensearch:itemsPerPage": "30",
				},
			},
			expected: map[string]string{"album": "believe", "page": "2", "limit": "30"},
			call: func(s *AlbumService) error {
				_, err := s.Search(context.Background(), AlbumSearchParams{Album: "believe", Page: 2, Limit: 30})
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

			if err := tc.call(client.Album); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestAlbumMethodShouldReturnAPIError(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assertCommonQuery(t, r.URL.Query(), "album.getInfo")
		writeJSON(t, w, map[string]any{"error": 6, "message": "not found"})
	})

	_, err := client.Album.GetInfo(context.Background(), AlbumGetInfoParams{Artist: "Cher", Album: "Believe"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %v", err)
	}
}

func TestAlbumMethodShouldReturnDecodeErrorWhenJSONIsMalformed(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assertCommonQuery(t, r.URL.Query(), "album.search")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"results":`))
	})

	_, err := client.Album.Search(context.Background(), AlbumSearchParams{Album: "believe"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestAlbumMethodShouldValidateRequiredParameters(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("request should not be sent for validation errors")
	})

	cases := []struct {
		name string
		call func() error
	}{
		{
			name: "GetInfo missing artist album and mbid",
			call: func() error {
				_, err := client.Album.GetInfo(context.Background(), AlbumGetInfoParams{})
				return err
			},
		},
		{
			name: "GetInfo whitespace mbid without artist and album",
			call: func() error {
				_, err := client.Album.GetInfo(context.Background(), AlbumGetInfoParams{MBID: "   "})
				return err
			},
		},
		{
			name: "GetTags missing user",
			call: func() error {
				_, err := client.Album.GetTags(context.Background(), AlbumGetTagsParams{Artist: "Cher", Album: "Believe"})
				return err
			},
		},
		{
			name: "Search missing album",
			call: func() error {
				_, err := client.Album.Search(context.Background(), AlbumSearchParams{})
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
