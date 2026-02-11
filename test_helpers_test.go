package lastfm

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()

	httpClient := &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if req.Body != nil {
				_, _ = io.Copy(io.Discard, req.Body)
				req.Body.Close()
			}

			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, req)
			return recorder.Result(), nil
		}),
	}

	client, err := New(
		"test-api-key",
		WithBaseURL("https://example.com/2.0/"),
		WithHTTPClient(httpClient),
	)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	return client
}

func assertCommonQuery(t *testing.T, query url.Values, method string) {
	t.Helper()

	if got := query.Get("method"); got != method {
		t.Fatalf("unexpected method: got=%s want=%s", got, method)
	}
	if got := query.Get("api_key"); got != "test-api-key" {
		t.Fatalf("unexpected api_key: %s", got)
	}
	if got := query.Get("format"); got != "json" {
		t.Fatalf("unexpected format: %s", got)
	}
}

func writeJSON(t *testing.T, w http.ResponseWriter, body any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(body); err != nil {
		t.Fatalf("failed to encode json response: %v", err)
	}
}
