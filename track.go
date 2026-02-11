package lastfm

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

type TrackService struct {
	client *Client
}

type TrackGetCorrectionParams struct {
	Artist string
	Track  string
}

type TrackGetInfoParams struct {
	Artist      string
	Track       string
	MBID        string
	Username    string
	Autocorrect bool
}

type TrackGetSimilarParams struct {
	Artist      string
	Track       string
	MBID        string
	Limit       int
	Autocorrect bool
}

type TrackGetTagsParams struct {
	Artist      string
	Track       string
	User        string
	Autocorrect bool
}

type TrackGetTopTagsParams struct {
	Artist      string
	Track       string
	Autocorrect bool
}

type TrackSearchParams struct {
	Track  string
	Artist string
	Limit  int
	Page   int
}

func (s *TrackService) GetCorrection(ctx context.Context, params TrackGetCorrectionParams) (TrackGetCorrectionResponse, error) {
	values, err := buildTrackArtistQuery(params.Artist, params.Track)
	if err != nil {
		return TrackGetCorrectionResponse{}, fmt.Errorf("validate track.getCorrection params: %w", err)
	}

	var response TrackGetCorrectionResponse
	if err := s.client.do(ctx, "track.getCorrection", values, &response); err != nil {
		return TrackGetCorrectionResponse{}, fmt.Errorf("track.getCorrection request: %w", err)
	}
	return response, nil
}

func (s *TrackService) GetInfo(ctx context.Context, params TrackGetInfoParams) (TrackGetInfoResponse, error) {
	values, err := buildTrackIdentityQuery(params.Artist, params.Track, params.MBID)
	if err != nil {
		return TrackGetInfoResponse{}, fmt.Errorf("validate track.getInfo params: %w", err)
	}
	setOptional(values, "username", params.Username)
	setOptionalBool(values, "autocorrect", params.Autocorrect)

	var response TrackGetInfoResponse
	if err := s.client.do(ctx, "track.getInfo", values, &response); err != nil {
		return TrackGetInfoResponse{}, fmt.Errorf("track.getInfo request: %w", err)
	}
	return response, nil
}

func (s *TrackService) GetSimilar(ctx context.Context, params TrackGetSimilarParams) (TrackGetSimilarResponse, error) {
	values, err := buildTrackIdentityQuery(params.Artist, params.Track, params.MBID)
	if err != nil {
		return TrackGetSimilarResponse{}, fmt.Errorf("validate track.getSimilar params: %w", err)
	}
	if err := setOptionalInt(values, "limit", params.Limit); err != nil {
		return TrackGetSimilarResponse{}, fmt.Errorf("validate track.getSimilar params: %w", err)
	}
	setOptionalBool(values, "autocorrect", params.Autocorrect)

	var response TrackGetSimilarResponse
	if err := s.client.do(ctx, "track.getSimilar", values, &response); err != nil {
		return TrackGetSimilarResponse{}, fmt.Errorf("track.getSimilar request: %w", err)
	}
	return response, nil
}

func (s *TrackService) GetTags(ctx context.Context, params TrackGetTagsParams) (TrackGetTagsResponse, error) {
	values, err := buildTrackArtistQuery(params.Artist, params.Track)
	if err != nil {
		return TrackGetTagsResponse{}, fmt.Errorf("validate track.getTags params: %w", err)
	}
	if err := requireNonEmpty("user", params.User); err != nil {
		return TrackGetTagsResponse{}, fmt.Errorf("validate track.getTags params: %w", err)
	}
	values.Set("user", params.User)
	setOptionalBool(values, "autocorrect", params.Autocorrect)

	var response TrackGetTagsResponse
	if err := s.client.do(ctx, "track.getTags", values, &response); err != nil {
		return TrackGetTagsResponse{}, fmt.Errorf("track.getTags request: %w", err)
	}
	return response, nil
}

func (s *TrackService) GetTopTags(ctx context.Context, params TrackGetTopTagsParams) (TrackGetTopTagsResponse, error) {
	values, err := buildTrackArtistQuery(params.Artist, params.Track)
	if err != nil {
		return TrackGetTopTagsResponse{}, fmt.Errorf("validate track.getTopTags params: %w", err)
	}
	setOptionalBool(values, "autocorrect", params.Autocorrect)

	var response TrackGetTopTagsResponse
	if err := s.client.do(ctx, "track.getTopTags", values, &response); err != nil {
		return TrackGetTopTagsResponse{}, fmt.Errorf("track.getTopTags request: %w", err)
	}
	return response, nil
}

func (s *TrackService) Search(ctx context.Context, params TrackSearchParams) (TrackSearchResponse, error) {
	values := url.Values{}
	if err := requireNonEmpty("track", params.Track); err != nil {
		return TrackSearchResponse{}, fmt.Errorf("validate track.search params: %w", err)
	}
	values.Set("track", params.Track)
	setOptional(values, "artist", params.Artist)
	if err := setOptionalInt(values, "limit", params.Limit); err != nil {
		return TrackSearchResponse{}, fmt.Errorf("validate track.search params: %w", err)
	}
	if err := setOptionalInt(values, "page", params.Page); err != nil {
		return TrackSearchResponse{}, fmt.Errorf("validate track.search params: %w", err)
	}

	var response TrackSearchResponse
	if err := s.client.do(ctx, "track.search", values, &response); err != nil {
		return TrackSearchResponse{}, fmt.Errorf("track.search request: %w", err)
	}
	return response, nil
}

func buildTrackIdentityQuery(artist, track, mbid string) (url.Values, error) {
	values := url.Values{}
	if strings.TrimSpace(mbid) == "" {
		if err := requireNonEmpty("artist", artist); err != nil {
			return nil, err
		}
		if err := requireNonEmpty("track", track); err != nil {
			return nil, err
		}
	}
	setOptional(values, "artist", artist)
	setOptional(values, "track", track)
	setOptional(values, "mbid", mbid)
	return values, nil
}

func buildTrackArtistQuery(artist, track string) (url.Values, error) {
	values := url.Values{}
	if err := requireNonEmpty("artist", artist); err != nil {
		return nil, err
	}
	if err := requireNonEmpty("track", track); err != nil {
		return nil, err
	}
	values.Set("artist", artist)
	values.Set("track", track)
	return values, nil
}
