package lastfm

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestChartMethodsShouldSendExpectedQueryAndDecodeResponse(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name     string
		method   string
		response any
		call     func(*ChartService) error
	}

	tests := []testCase{
		{
			name:   "GetTopArtists",
			method: "chart.getTopArtists",
			response: map[string]any{
				"artists": map[string]any{"artist": []any{}, "@attr": map[string]string{"page": "1"}},
			},
			call: func(s *ChartService) error {
				_, err := s.GetTopArtists(context.Background(), ChartGetTopParams{Page: 2, Limit: 10})
				return err
			},
		},
		{
			name:   "GetTopTags",
			method: "chart.getTopTags",
			response: map[string]any{
				"tags": map[string]any{"tag": []any{}, "@attr": map[string]string{"page": "1"}},
			},
			call: func(s *ChartService) error {
				_, err := s.GetTopTags(context.Background(), ChartGetTopParams{Page: 3, Limit: 8})
				return err
			},
		},
		{
			name:   "GetTopTracks",
			method: "chart.getTopTracks",
			response: map[string]any{
				"tracks": map[string]any{"track": []any{}, "@attr": map[string]string{"page": "1"}},
			},
			call: func(s *ChartService) error {
				_, err := s.GetTopTracks(context.Background(), ChartGetTopParams{Page: 1, Limit: 5})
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
				if got := r.URL.Query().Get("page"); got == "" {
					t.Fatal("expected page query parameter")
				}
				if got := r.URL.Query().Get("limit"); got == "" {
					t.Fatal("expected limit query parameter")
				}
				writeJSON(t, w, tc.response)
			})

			if err := tc.call(client.Chart); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestChartMethodShouldReturnAPIError(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assertCommonQuery(t, r.URL.Query(), "chart.getTopArtists")
		writeJSON(t, w, map[string]any{"error": 29, "message": "rate limit exceeded"})
	})

	_, err := client.Chart.GetTopArtists(context.Background(), ChartGetTopParams{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %v", err)
	}
}

func TestChartMethodShouldReturnDecodeErrorWhenJSONIsMalformed(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assertCommonQuery(t, r.URL.Query(), "chart.getTopTags")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"tags":`))
	})

	_, err := client.Chart.GetTopTags(context.Background(), ChartGetTopParams{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestChartMethodShouldValidateOptionalParameters(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("request should not be sent for validation errors")
	})

	_, err := client.Chart.GetTopTracks(context.Background(), ChartGetTopParams{Page: -1})
	if !errors.Is(err, ErrInvalidParameter) {
		t.Fatalf("expected ErrInvalidParameter, got %v", err)
	}
}
