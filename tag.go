package lastfm

import (
	"context"
	"fmt"
	"net/url"
)

type TagService struct {
	client *Client
}

type TagBaseParams struct {
	Tag string
}

type TagGetInfoParams struct {
	Tag  string
	Lang string
}

type TagGetTopParams struct {
	Tag   string
	Page  int
	Limit int
}

type TagGetTopTagsParams struct{}

func (s *TagService) GetInfo(ctx context.Context, params TagGetInfoParams) (TagGetInfoResponse, error) {
	values := url.Values{}
	if err := requireNonEmpty("tag", params.Tag); err != nil {
		return TagGetInfoResponse{}, fmt.Errorf("validate tag.getInfo params: %w", err)
	}
	values.Set("tag", params.Tag)
	setOptional(values, "lang", params.Lang)

	var response TagGetInfoResponse
	if err := s.client.do(ctx, "tag.getInfo", values, &response); err != nil {
		return TagGetInfoResponse{}, fmt.Errorf("tag.getInfo request: %w", err)
	}
	return response, nil
}

func (s *TagService) GetSimilar(ctx context.Context, params TagBaseParams) (TagGetSimilarResponse, error) {
	values, err := buildTagBaseQuery(params.Tag)
	if err != nil {
		return TagGetSimilarResponse{}, fmt.Errorf("validate tag.getSimilar params: %w", err)
	}

	var response TagGetSimilarResponse
	if err := s.client.do(ctx, "tag.getSimilar", values, &response); err != nil {
		return TagGetSimilarResponse{}, fmt.Errorf("tag.getSimilar request: %w", err)
	}
	return response, nil
}

func (s *TagService) GetTopAlbums(ctx context.Context, params TagGetTopParams) (TagGetTopAlbumsResponse, error) {
	values, err := buildTagListQuery(params)
	if err != nil {
		return TagGetTopAlbumsResponse{}, fmt.Errorf("validate tag.getTopAlbums params: %w", err)
	}

	var response TagGetTopAlbumsResponse
	if err := s.client.do(ctx, "tag.getTopAlbums", values, &response); err != nil {
		return TagGetTopAlbumsResponse{}, fmt.Errorf("tag.getTopAlbums request: %w", err)
	}
	return response, nil
}

func (s *TagService) GetTopArtists(ctx context.Context, params TagGetTopParams) (TagGetTopArtistsResponse, error) {
	values, err := buildTagListQuery(params)
	if err != nil {
		return TagGetTopArtistsResponse{}, fmt.Errorf("validate tag.getTopArtists params: %w", err)
	}

	var response TagGetTopArtistsResponse
	if err := s.client.do(ctx, "tag.getTopArtists", values, &response); err != nil {
		return TagGetTopArtistsResponse{}, fmt.Errorf("tag.getTopArtists request: %w", err)
	}
	return response, nil
}

func (s *TagService) GetTopTags(ctx context.Context, _ TagGetTopTagsParams) (TagGetTopTagsResponse, error) {
	values := url.Values{}

	var response TagGetTopTagsResponse
	if err := s.client.do(ctx, "tag.getTopTags", values, &response); err != nil {
		return TagGetTopTagsResponse{}, fmt.Errorf("tag.getTopTags request: %w", err)
	}
	return response, nil
}

func (s *TagService) GetTopTracks(ctx context.Context, params TagGetTopParams) (TagGetTopTracksResponse, error) {
	values, err := buildTagListQuery(params)
	if err != nil {
		return TagGetTopTracksResponse{}, fmt.Errorf("validate tag.getTopTracks params: %w", err)
	}

	var response TagGetTopTracksResponse
	if err := s.client.do(ctx, "tag.getTopTracks", values, &response); err != nil {
		return TagGetTopTracksResponse{}, fmt.Errorf("tag.getTopTracks request: %w", err)
	}
	return response, nil
}

func (s *TagService) GetWeeklyChartList(ctx context.Context, params TagBaseParams) (TagGetWeeklyChartListResponse, error) {
	values, err := buildTagBaseQuery(params.Tag)
	if err != nil {
		return TagGetWeeklyChartListResponse{}, fmt.Errorf("validate tag.getWeeklyChartList params: %w", err)
	}

	var response TagGetWeeklyChartListResponse
	if err := s.client.do(ctx, "tag.getWeeklyChartList", values, &response); err != nil {
		return TagGetWeeklyChartListResponse{}, fmt.Errorf("tag.getWeeklyChartList request: %w", err)
	}
	return response, nil
}

func buildTagBaseQuery(tag string) (url.Values, error) {
	values := url.Values{}
	if err := requireNonEmpty("tag", tag); err != nil {
		return nil, err
	}
	values.Set("tag", tag)
	return values, nil
}

func buildTagListQuery(params TagGetTopParams) (url.Values, error) {
	values, err := buildTagBaseQuery(params.Tag)
	if err != nil {
		return nil, err
	}
	if err := setOptionalInt(values, "page", params.Page); err != nil {
		return nil, err
	}
	if err := setOptionalInt(values, "limit", params.Limit); err != nil {
		return nil, err
	}
	return values, nil
}
