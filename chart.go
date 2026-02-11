package lastfm

import (
	"context"
	"fmt"
	"net/url"
)

type ChartService struct {
	client *Client
}

type ChartGetTopParams struct {
	Page  int
	Limit int
}

func (s *ChartService) GetTopArtists(ctx context.Context, params ChartGetTopParams) (ChartGetTopArtistsResponse, error) {
	values, err := buildChartListQuery(params)
	if err != nil {
		return ChartGetTopArtistsResponse{}, fmt.Errorf("validate chart.getTopArtists params: %w", err)
	}

	var response ChartGetTopArtistsResponse
	if err := s.client.do(ctx, "chart.getTopArtists", values, &response); err != nil {
		return ChartGetTopArtistsResponse{}, fmt.Errorf("chart.getTopArtists request: %w", err)
	}
	return response, nil
}

func (s *ChartService) GetTopTags(ctx context.Context, params ChartGetTopParams) (ChartGetTopTagsResponse, error) {
	values, err := buildChartListQuery(params)
	if err != nil {
		return ChartGetTopTagsResponse{}, fmt.Errorf("validate chart.getTopTags params: %w", err)
	}

	var response ChartGetTopTagsResponse
	if err := s.client.do(ctx, "chart.getTopTags", values, &response); err != nil {
		return ChartGetTopTagsResponse{}, fmt.Errorf("chart.getTopTags request: %w", err)
	}
	return response, nil
}

func (s *ChartService) GetTopTracks(ctx context.Context, params ChartGetTopParams) (ChartGetTopTracksResponse, error) {
	values, err := buildChartListQuery(params)
	if err != nil {
		return ChartGetTopTracksResponse{}, fmt.Errorf("validate chart.getTopTracks params: %w", err)
	}

	var response ChartGetTopTracksResponse
	if err := s.client.do(ctx, "chart.getTopTracks", values, &response); err != nil {
		return ChartGetTopTracksResponse{}, fmt.Errorf("chart.getTopTracks request: %w", err)
	}
	return response, nil
}

func buildChartListQuery(params ChartGetTopParams) (url.Values, error) {
	values := url.Values{}
	if err := setOptionalInt(values, "page", params.Page); err != nil {
		return nil, err
	}
	if err := setOptionalInt(values, "limit", params.Limit); err != nil {
		return nil, err
	}
	return values, nil
}
