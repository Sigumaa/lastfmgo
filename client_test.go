package lastfm

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
)

func TestNewShouldReturnErrorWhenAPIKeyIsMissing(t *testing.T) {
	_, err := New("")
	if !errors.Is(err, ErrMissingParameter) {
		t.Fatalf("expected ErrMissingParameter, got %v", err)
	}
}

func TestNewShouldReturnErrorWhenBaseURLIsInvalid(t *testing.T) {
	_, err := New("api-key", WithBaseURL("://invalid"))
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrInvalidParameter) {
		t.Fatalf("expected ErrInvalidParameter, got %v", err)
	}
}

func TestNewShouldReturnErrorWhenHTTPClientIsNil(t *testing.T) {
	_, err := New("api-key", WithHTTPClient(nil))
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrInvalidParameter) {
		t.Fatalf("expected ErrInvalidParameter, got %v", err)
	}
}

func TestDoShouldReturnAPIErrorWhenResponseContainsErrorPayload(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assertCommonQuery(t, r.URL.Query(), "chart.getTopTags")
		writeJSON(t, w, map[string]any{
			"error":   6,
			"message": "User not found",
		})
	})

	_, err := client.Chart.GetTopTags(context.Background(), ChartGetTopParams{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %v", err)
	}
	if apiErr.Code != 6 || apiErr.Message != "User not found" {
		t.Fatalf("unexpected api error payload: %+v", apiErr)
	}
}

func TestDoShouldReturnHTTPResponseErrorWhenStatusIsNon2xx(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assertCommonQuery(t, r.URL.Query(), "chart.getTopTags")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"message":"internal error"}`))
	})

	_, err := client.Chart.GetTopTags(context.Background(), ChartGetTopParams{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrHTTPResponse) {
		t.Fatalf("expected ErrHTTPResponse, got %v", err)
	}
}

func TestDoShouldReturnDecodeErrorWhenJSONIsInvalid(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assertCommonQuery(t, r.URL.Query(), "chart.getTopArtists")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"artists":`))
	})

	_, err := client.Chart.GetTopArtists(context.Background(), ChartGetTopParams{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "decode response json") {
		t.Fatalf("expected decode error, got %v", err)
	}
}

func TestDoShouldDecodeResponseWithNumberValues(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assertCommonQuery(t, r.URL.Query(), "tag.getInfo")
		writeJSON(t, w, map[string]any{
			"tag": map[string]any{
				"name":  "rock",
				"total": 123456,
				"reach": 789,
				"wiki":  map[string]string{"summary": "rock music"},
			},
		})
	})

	resp, err := client.Tag.GetInfo(context.Background(), TagGetInfoParams{Tag: "rock"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Tag.Total != "123456" {
		t.Fatalf("expected total=%q, got=%q", "123456", resp.Tag.Total)
	}
	if resp.Tag.Reach != "789" {
		t.Fatalf("expected reach=%q, got=%q", "789", resp.Tag.Reach)
	}
}

func TestDoShouldDecodeOneOrManyWithNumberFieldsInElements(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assertCommonQuery(t, r.URL.Query(), "artist.getTopTags")
		writeJSON(t, w, map[string]any{
			"toptags": map[string]any{
				"tag": []any{
					map[string]any{"name": "rock", "count": 100, "url": "https://example.com/rock"},
					map[string]any{"name": "pop", "count": 50, "url": "https://example.com/pop"},
				},
				"@attr": map[string]string{"artist": "Cher"},
			},
		})
	})

	resp, err := client.Artist.GetTopTags(context.Background(), ArtistGetTopTagsParams{Artist: "Cher"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.TopTags.Tag) != 2 {
		t.Fatalf("expected 2 tags, got=%d", len(resp.TopTags.Tag))
	}
	if resp.TopTags.Tag[0].Count != "100" {
		t.Fatalf("expected count=%q, got=%q", "100", resp.TopTags.Tag[0].Count)
	}
}

func TestDoShouldReturnErrorWhenContextIsNil(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("request should not be sent when context is nil")
	})

	_, err := client.Chart.GetTopTracks(nil, ChartGetTopParams{})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrNilContext) {
		t.Fatalf("expected ErrNilContext, got %v", err)
	}
}
