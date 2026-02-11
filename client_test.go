package lastfm

import (
	"errors"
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
