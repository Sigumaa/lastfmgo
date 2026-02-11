package lastfm

import (
	"context"
	"fmt"
	"net/url"
)

type GeoService struct {
	client *Client
}

type GeoGetTopArtistsParams struct {
	Country string
	Page    int
	Limit   int
}

type GeoGetTopTracksParams struct {
	Country  string
	Location string
	Page     int
	Limit    int
}

func (s *GeoService) GetTopArtists(ctx context.Context, params GeoGetTopArtistsParams) (GeoGetTopArtistsResponse, error) {
	values, err := buildGeoCountryQuery(params.Country, params.Page, params.Limit)
	if err != nil {
		return GeoGetTopArtistsResponse{}, fmt.Errorf("validate geo.getTopArtists params: %w", err)
	}

	var response GeoGetTopArtistsResponse
	if err := s.client.do(ctx, "geo.getTopArtists", values, &response); err != nil {
		return GeoGetTopArtistsResponse{}, fmt.Errorf("geo.getTopArtists request: %w", err)
	}
	return response, nil
}

func (s *GeoService) GetTopTracks(ctx context.Context, params GeoGetTopTracksParams) (GeoGetTopTracksResponse, error) {
	values, err := buildGeoCountryQuery(params.Country, params.Page, params.Limit)
	if err != nil {
		return GeoGetTopTracksResponse{}, fmt.Errorf("validate geo.getTopTracks params: %w", err)
	}
	setOptional(values, "location", params.Location)

	var response GeoGetTopTracksResponse
	if err := s.client.do(ctx, "geo.getTopTracks", values, &response); err != nil {
		return GeoGetTopTracksResponse{}, fmt.Errorf("geo.getTopTracks request: %w", err)
	}
	return response, nil
}

func buildGeoCountryQuery(country string, page, limit int) (url.Values, error) {
	values := url.Values{}
	if err := requireNonEmpty("country", country); err != nil {
		return nil, err
	}
	values.Set("country", country)
	if err := setOptionalInt(values, "page", page); err != nil {
		return nil, err
	}
	if err := setOptionalInt(values, "limit", limit); err != nil {
		return nil, err
	}
	return values, nil
}
