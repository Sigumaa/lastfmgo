package lastfm

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

type ArtistService struct {
	client *Client
}

type ArtistGetCorrectionParams struct {
	Artist string
}

type ArtistGetInfoParams struct {
	Artist      string
	MBID        string
	Lang        string
	Username    string
	Autocorrect bool
}

type ArtistGetSimilarParams struct {
	Artist      string
	MBID        string
	Limit       int
	Autocorrect bool
}

type ArtistGetTagsParams struct {
	Artist      string
	User        string
	Autocorrect bool
}

type ArtistListParams struct {
	Artist      string
	Limit       int
	Page        int
	Autocorrect bool
}

type ArtistGetTopTagsParams struct {
	Artist      string
	Autocorrect bool
}

type ArtistSearchParams struct {
	Artist string
	Limit  int
	Page   int
}

func (s *ArtistService) GetCorrection(ctx context.Context, params ArtistGetCorrectionParams) (ArtistGetCorrectionResponse, error) {
	values := url.Values{}
	if err := requireNonEmpty("artist", params.Artist); err != nil {
		return ArtistGetCorrectionResponse{}, fmt.Errorf("validate artist.getCorrection params: %w", err)
	}
	values.Set("artist", params.Artist)

	var response ArtistGetCorrectionResponse
	if err := s.client.do(ctx, "artist.getCorrection", values, &response); err != nil {
		return ArtistGetCorrectionResponse{}, fmt.Errorf("artist.getCorrection request: %w", err)
	}
	return response, nil
}

func (s *ArtistService) GetInfo(ctx context.Context, params ArtistGetInfoParams) (ArtistGetInfoResponse, error) {
	values, err := buildArtistIdentityQuery(params.Artist, params.MBID)
	if err != nil {
		return ArtistGetInfoResponse{}, fmt.Errorf("validate artist.getInfo params: %w", err)
	}
	setOptional(values, "lang", params.Lang)
	setOptional(values, "username", params.Username)
	setOptionalBool(values, "autocorrect", params.Autocorrect)

	var response ArtistGetInfoResponse
	if err := s.client.do(ctx, "artist.getInfo", values, &response); err != nil {
		return ArtistGetInfoResponse{}, fmt.Errorf("artist.getInfo request: %w", err)
	}
	return response, nil
}

func (s *ArtistService) GetSimilar(ctx context.Context, params ArtistGetSimilarParams) (ArtistGetSimilarResponse, error) {
	values, err := buildArtistIdentityQuery(params.Artist, params.MBID)
	if err != nil {
		return ArtistGetSimilarResponse{}, fmt.Errorf("validate artist.getSimilar params: %w", err)
	}
	if err := setOptionalInt(values, "limit", params.Limit); err != nil {
		return ArtistGetSimilarResponse{}, fmt.Errorf("validate artist.getSimilar params: %w", err)
	}
	setOptionalBool(values, "autocorrect", params.Autocorrect)

	var response ArtistGetSimilarResponse
	if err := s.client.do(ctx, "artist.getSimilar", values, &response); err != nil {
		return ArtistGetSimilarResponse{}, fmt.Errorf("artist.getSimilar request: %w", err)
	}
	return response, nil
}

func (s *ArtistService) GetTags(ctx context.Context, params ArtistGetTagsParams) (ArtistGetTagsResponse, error) {
	values := url.Values{}
	if err := requireNonEmpty("artist", params.Artist); err != nil {
		return ArtistGetTagsResponse{}, fmt.Errorf("validate artist.getTags params: %w", err)
	}
	if err := requireNonEmpty("user", params.User); err != nil {
		return ArtistGetTagsResponse{}, fmt.Errorf("validate artist.getTags params: %w", err)
	}
	values.Set("artist", params.Artist)
	values.Set("user", params.User)
	setOptionalBool(values, "autocorrect", params.Autocorrect)

	var response ArtistGetTagsResponse
	if err := s.client.do(ctx, "artist.getTags", values, &response); err != nil {
		return ArtistGetTagsResponse{}, fmt.Errorf("artist.getTags request: %w", err)
	}
	return response, nil
}

func (s *ArtistService) GetTopAlbums(ctx context.Context, params ArtistListParams) (ArtistGetTopAlbumsResponse, error) {
	values, err := buildArtistListQuery(params)
	if err != nil {
		return ArtistGetTopAlbumsResponse{}, fmt.Errorf("validate artist.getTopAlbums params: %w", err)
	}

	var response ArtistGetTopAlbumsResponse
	if err := s.client.do(ctx, "artist.getTopAlbums", values, &response); err != nil {
		return ArtistGetTopAlbumsResponse{}, fmt.Errorf("artist.getTopAlbums request: %w", err)
	}
	return response, nil
}

func (s *ArtistService) GetTopTags(ctx context.Context, params ArtistGetTopTagsParams) (ArtistGetTopTagsResponse, error) {
	values := url.Values{}
	if err := requireNonEmpty("artist", params.Artist); err != nil {
		return ArtistGetTopTagsResponse{}, fmt.Errorf("validate artist.getTopTags params: %w", err)
	}
	values.Set("artist", params.Artist)
	setOptionalBool(values, "autocorrect", params.Autocorrect)

	var response ArtistGetTopTagsResponse
	if err := s.client.do(ctx, "artist.getTopTags", values, &response); err != nil {
		return ArtistGetTopTagsResponse{}, fmt.Errorf("artist.getTopTags request: %w", err)
	}
	return response, nil
}

func (s *ArtistService) GetTopTracks(ctx context.Context, params ArtistListParams) (ArtistGetTopTracksResponse, error) {
	values, err := buildArtistListQuery(params)
	if err != nil {
		return ArtistGetTopTracksResponse{}, fmt.Errorf("validate artist.getTopTracks params: %w", err)
	}

	var response ArtistGetTopTracksResponse
	if err := s.client.do(ctx, "artist.getTopTracks", values, &response); err != nil {
		return ArtistGetTopTracksResponse{}, fmt.Errorf("artist.getTopTracks request: %w", err)
	}
	return response, nil
}

func (s *ArtistService) Search(ctx context.Context, params ArtistSearchParams) (ArtistSearchResponse, error) {
	values := url.Values{}
	if err := requireNonEmpty("artist", params.Artist); err != nil {
		return ArtistSearchResponse{}, fmt.Errorf("validate artist.search params: %w", err)
	}
	values.Set("artist", params.Artist)
	if err := setOptionalInt(values, "limit", params.Limit); err != nil {
		return ArtistSearchResponse{}, fmt.Errorf("validate artist.search params: %w", err)
	}
	if err := setOptionalInt(values, "page", params.Page); err != nil {
		return ArtistSearchResponse{}, fmt.Errorf("validate artist.search params: %w", err)
	}

	var response ArtistSearchResponse
	if err := s.client.do(ctx, "artist.search", values, &response); err != nil {
		return ArtistSearchResponse{}, fmt.Errorf("artist.search request: %w", err)
	}
	return response, nil
}

func buildArtistIdentityQuery(artist, mbid string) (url.Values, error) {
	values := url.Values{}
	if strings.TrimSpace(artist) == "" && strings.TrimSpace(mbid) == "" {
		return nil, fmt.Errorf("artist or mbid is required: %w", ErrMissingParameter)
	}
	setOptional(values, "artist", artist)
	setOptional(values, "mbid", mbid)
	return values, nil
}

func buildArtistListQuery(params ArtistListParams) (url.Values, error) {
	values := url.Values{}
	if err := requireNonEmpty("artist", params.Artist); err != nil {
		return nil, err
	}
	values.Set("artist", params.Artist)
	setOptionalBool(values, "autocorrect", params.Autocorrect)
	if err := setOptionalInt(values, "limit", params.Limit); err != nil {
		return nil, err
	}
	if err := setOptionalInt(values, "page", params.Page); err != nil {
		return nil, err
	}
	return values, nil
}
