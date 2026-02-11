package lastfm

import (
	"context"
	"fmt"
	"net/url"
)

type LibraryService struct {
	client *Client
}

type LibraryGetArtistsParams struct {
	User  string
	Page  int
	Limit int
}

func (s *LibraryService) GetArtists(ctx context.Context, params LibraryGetArtistsParams) (LibraryGetArtistsResponse, error) {
	values := url.Values{}
	if err := requireNonEmpty("user", params.User); err != nil {
		return LibraryGetArtistsResponse{}, fmt.Errorf("validate library.getArtists params: %w", err)
	}
	values.Set("user", params.User)
	if err := setOptionalInt(values, "page", params.Page); err != nil {
		return LibraryGetArtistsResponse{}, fmt.Errorf("validate library.getArtists params: %w", err)
	}
	if err := setOptionalInt(values, "limit", params.Limit); err != nil {
		return LibraryGetArtistsResponse{}, fmt.Errorf("validate library.getArtists params: %w", err)
	}

	var response LibraryGetArtistsResponse
	if err := s.client.do(ctx, "library.getArtists", values, &response); err != nil {
		return LibraryGetArtistsResponse{}, fmt.Errorf("library.getArtists request: %w", err)
	}
	return response, nil
}
