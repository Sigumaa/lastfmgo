package lastfm

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestLibraryMethodShouldSendExpectedQueryAndDecodeResponse(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assertCommonQuery(t, r.URL.Query(), "library.getArtists")
		if got := r.URL.Query().Get("user"); got != "alice" {
			t.Fatalf("unexpected user query: %s", got)
		}
		if got := r.URL.Query().Get("page"); got != "2" {
			t.Fatalf("unexpected page query: %s", got)
		}
		if got := r.URL.Query().Get("limit"); got != "5" {
			t.Fatalf("unexpected limit query: %s", got)
		}
		writeJSON(t, w, map[string]any{
			"artists": map[string]any{
				"artist": []any{},
				"@attr":  map[string]string{"user": "alice"},
			},
		})
	})

	_, err := client.Library.GetArtists(context.Background(), LibraryGetArtistsParams{
		User:  "alice",
		Page:  2,
		Limit: 5,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLibraryMethodShouldReturnAPIError(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assertCommonQuery(t, r.URL.Query(), "library.getArtists")
		writeJSON(t, w, map[string]any{"error": 10, "message": "invalid user"})
	})

	_, err := client.Library.GetArtists(context.Background(), LibraryGetArtistsParams{User: "alice"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %v", err)
	}
}

func TestLibraryMethodShouldReturnDecodeErrorWhenJSONIsMalformed(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assertCommonQuery(t, r.URL.Query(), "library.getArtists")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"artists":`))
	})

	_, err := client.Library.GetArtists(context.Background(), LibraryGetArtistsParams{User: "alice"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestLibraryMethodShouldValidateRequiredParameters(t *testing.T) {
	t.Parallel()

	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("request should not be sent for validation errors")
	})

	_, err := client.Library.GetArtists(context.Background(), LibraryGetArtistsParams{})
	if !errors.Is(err, ErrMissingParameter) {
		t.Fatalf("expected ErrMissingParameter, got %v", err)
	}
}
