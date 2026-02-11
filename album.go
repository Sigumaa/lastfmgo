package lastfm

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

type AlbumService struct {
	client *Client
}

type AlbumGetInfoParams struct {
	Artist      string
	Album       string
	MBID        string
	Lang        string
	Username    string
	Autocorrect bool
}

type AlbumGetTagsParams struct {
	Artist      string
	Album       string
	User        string
	Autocorrect bool
}

type AlbumGetTopTagsParams struct {
	Artist      string
	Album       string
	Autocorrect bool
}

type AlbumSearchParams struct {
	Album string
	Limit int
	Page  int
}

func (s *AlbumService) GetInfo(ctx context.Context, params AlbumGetInfoParams) (AlbumGetInfoResponse, error) {
	values, err := buildAlbumIdentityQuery(params.Artist, params.Album, params.MBID)
	if err != nil {
		return AlbumGetInfoResponse{}, fmt.Errorf("validate album.getInfo params: %w", err)
	}
	setOptional(values, "lang", params.Lang)
	setOptional(values, "username", params.Username)
	setOptionalBool(values, "autocorrect", params.Autocorrect)

	var response AlbumGetInfoResponse
	if err := s.client.do(ctx, "album.getInfo", values, &response); err != nil {
		return AlbumGetInfoResponse{}, fmt.Errorf("album.getInfo request: %w", err)
	}
	return response, nil
}

func (s *AlbumService) GetTags(ctx context.Context, params AlbumGetTagsParams) (AlbumGetTagsResponse, error) {
	values, err := buildAlbumArtistQuery(params.Artist, params.Album)
	if err != nil {
		return AlbumGetTagsResponse{}, fmt.Errorf("validate album.getTags params: %w", err)
	}
	if err := requireNonEmpty("user", params.User); err != nil {
		return AlbumGetTagsResponse{}, fmt.Errorf("validate album.getTags params: %w", err)
	}
	values.Set("user", params.User)
	setOptionalBool(values, "autocorrect", params.Autocorrect)

	var response AlbumGetTagsResponse
	if err := s.client.do(ctx, "album.getTags", values, &response); err != nil {
		return AlbumGetTagsResponse{}, fmt.Errorf("album.getTags request: %w", err)
	}
	return response, nil
}

func (s *AlbumService) GetTopTags(ctx context.Context, params AlbumGetTopTagsParams) (AlbumGetTopTagsResponse, error) {
	values, err := buildAlbumArtistQuery(params.Artist, params.Album)
	if err != nil {
		return AlbumGetTopTagsResponse{}, fmt.Errorf("validate album.getTopTags params: %w", err)
	}
	setOptionalBool(values, "autocorrect", params.Autocorrect)

	var response AlbumGetTopTagsResponse
	if err := s.client.do(ctx, "album.getTopTags", values, &response); err != nil {
		return AlbumGetTopTagsResponse{}, fmt.Errorf("album.getTopTags request: %w", err)
	}
	return response, nil
}

func (s *AlbumService) Search(ctx context.Context, params AlbumSearchParams) (AlbumSearchResponse, error) {
	values := url.Values{}
	if err := requireNonEmpty("album", params.Album); err != nil {
		return AlbumSearchResponse{}, fmt.Errorf("validate album.search params: %w", err)
	}
	values.Set("album", params.Album)
	if err := setOptionalInt(values, "limit", params.Limit); err != nil {
		return AlbumSearchResponse{}, fmt.Errorf("validate album.search params: %w", err)
	}
	if err := setOptionalInt(values, "page", params.Page); err != nil {
		return AlbumSearchResponse{}, fmt.Errorf("validate album.search params: %w", err)
	}

	var response AlbumSearchResponse
	if err := s.client.do(ctx, "album.search", values, &response); err != nil {
		return AlbumSearchResponse{}, fmt.Errorf("album.search request: %w", err)
	}
	return response, nil
}

func buildAlbumIdentityQuery(artist, album, mbid string) (url.Values, error) {
	values := url.Values{}
	if strings.TrimSpace(mbid) == "" {
		if err := requireNonEmpty("artist", artist); err != nil {
			return nil, err
		}
		if err := requireNonEmpty("album", album); err != nil {
			return nil, err
		}
	}
	setOptional(values, "artist", artist)
	setOptional(values, "album", album)
	setOptional(values, "mbid", mbid)
	return values, nil
}

func buildAlbumArtistQuery(artist, album string) (url.Values, error) {
	values := url.Values{}
	if err := requireNonEmpty("artist", artist); err != nil {
		return nil, err
	}
	if err := requireNonEmpty("album", album); err != nil {
		return nil, err
	}
	values.Set("artist", artist)
	values.Set("album", album)
	return values, nil
}
