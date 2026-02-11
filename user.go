package lastfm

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

type UserService struct {
	client *Client
}

type UserGetFriendsParams struct {
	User         string
	RecentTracks bool
	Limit        int
	Page         int
}

type UserGetInfoParams struct {
	User string
}

type UserGetLovedTracksParams struct {
	User  string
	Limit int
	Page  int
}

type UserGetPersonalTagsParams struct {
	User        string
	Tag         string
	TaggingType string
	Limit       int
	Page        int
}

type UserGetRecentTracksParams struct {
	User     string
	From     int64
	To       int64
	Limit    int
	Page     int
	Extended bool
}

type UserGetTopParams struct {
	User   string
	Period string
	Limit  int
	Page   int
}

type UserGetTopTagsParams struct {
	User string
}

type UserGetWeeklyChartParams struct {
	User string
	From int64
	To   int64
}

type UserGetWeeklyChartListParams struct {
	User string
}

func (s *UserService) GetFriends(ctx context.Context, params UserGetFriendsParams) (UserGetFriendsResponse, error) {
	values, err := buildUserPageQuery(params.User, params.Page, params.Limit)
	if err != nil {
		return UserGetFriendsResponse{}, fmt.Errorf("validate user.getFriends params: %w", err)
	}
	setOptionalBool(values, "recenttracks", params.RecentTracks)

	var response UserGetFriendsResponse
	if err := s.client.do(ctx, "user.getFriends", values, &response); err != nil {
		return UserGetFriendsResponse{}, fmt.Errorf("user.getFriends request: %w", err)
	}
	return response, nil
}

func (s *UserService) GetInfo(ctx context.Context, params UserGetInfoParams) (UserGetInfoResponse, error) {
	values := url.Values{}
	if err := requireNonEmpty("user", params.User); err != nil {
		return UserGetInfoResponse{}, fmt.Errorf("validate user.getInfo params: %w", err)
	}
	values.Set("user", params.User)

	var response UserGetInfoResponse
	if err := s.client.do(ctx, "user.getInfo", values, &response); err != nil {
		return UserGetInfoResponse{}, fmt.Errorf("user.getInfo request: %w", err)
	}
	return response, nil
}

func (s *UserService) GetLovedTracks(ctx context.Context, params UserGetLovedTracksParams) (UserGetLovedTracksResponse, error) {
	values, err := buildUserPageQuery(params.User, params.Page, params.Limit)
	if err != nil {
		return UserGetLovedTracksResponse{}, fmt.Errorf("validate user.getLovedTracks params: %w", err)
	}

	var response UserGetLovedTracksResponse
	if err := s.client.do(ctx, "user.getLovedTracks", values, &response); err != nil {
		return UserGetLovedTracksResponse{}, fmt.Errorf("user.getLovedTracks request: %w", err)
	}
	return response, nil
}

func (s *UserService) GetPersonalTags(ctx context.Context, params UserGetPersonalTagsParams) (UserGetPersonalTagsResponse, error) {
	values, err := buildUserPageQuery(params.User, params.Page, params.Limit)
	if err != nil {
		return UserGetPersonalTagsResponse{}, fmt.Errorf("validate user.getPersonalTags params: %w", err)
	}
	if err := requireNonEmpty("tag", params.Tag); err != nil {
		return UserGetPersonalTagsResponse{}, fmt.Errorf("validate user.getPersonalTags params: %w", err)
	}
	taggingType, err := validateTaggingType(params.TaggingType)
	if err != nil {
		return UserGetPersonalTagsResponse{}, fmt.Errorf("validate user.getPersonalTags params: %w", err)
	}
	values.Set("tag", params.Tag)
	values.Set("taggingtype", taggingType)

	var response UserGetPersonalTagsResponse
	if err := s.client.do(ctx, "user.getPersonalTags", values, &response); err != nil {
		return UserGetPersonalTagsResponse{}, fmt.Errorf("user.getPersonalTags request: %w", err)
	}
	return response, nil
}

func (s *UserService) GetRecentTracks(ctx context.Context, params UserGetRecentTracksParams) (UserGetRecentTracksResponse, error) {
	values, err := buildUserPageQuery(params.User, params.Page, params.Limit)
	if err != nil {
		return UserGetRecentTracksResponse{}, fmt.Errorf("validate user.getRecentTracks params: %w", err)
	}
	if err := setOptionalInt64(values, "from", params.From); err != nil {
		return UserGetRecentTracksResponse{}, fmt.Errorf("validate user.getRecentTracks params: %w", err)
	}
	if err := setOptionalInt64(values, "to", params.To); err != nil {
		return UserGetRecentTracksResponse{}, fmt.Errorf("validate user.getRecentTracks params: %w", err)
	}
	setOptionalBool(values, "extended", params.Extended)

	var response UserGetRecentTracksResponse
	if err := s.client.do(ctx, "user.getRecentTracks", values, &response); err != nil {
		return UserGetRecentTracksResponse{}, fmt.Errorf("user.getRecentTracks request: %w", err)
	}
	return response, nil
}

func (s *UserService) GetTopAlbums(ctx context.Context, params UserGetTopParams) (UserGetTopAlbumsResponse, error) {
	var response UserGetTopAlbumsResponse
	if err := s.getTop(ctx, "user.getTopAlbums", params, &response); err != nil {
		return UserGetTopAlbumsResponse{}, fmt.Errorf("user.getTopAlbums request: %w", err)
	}
	return response, nil
}

func (s *UserService) GetTopArtists(ctx context.Context, params UserGetTopParams) (UserGetTopArtistsResponse, error) {
	var response UserGetTopArtistsResponse
	if err := s.getTop(ctx, "user.getTopArtists", params, &response); err != nil {
		return UserGetTopArtistsResponse{}, fmt.Errorf("user.getTopArtists request: %w", err)
	}
	return response, nil
}

func (s *UserService) GetTopTags(ctx context.Context, params UserGetTopTagsParams) (UserGetTopTagsResponse, error) {
	values := url.Values{}
	if err := requireNonEmpty("user", params.User); err != nil {
		return UserGetTopTagsResponse{}, fmt.Errorf("validate user.getTopTags params: %w", err)
	}
	values.Set("user", params.User)

	var response UserGetTopTagsResponse
	if err := s.client.do(ctx, "user.getTopTags", values, &response); err != nil {
		return UserGetTopTagsResponse{}, fmt.Errorf("user.getTopTags request: %w", err)
	}
	return response, nil
}

func (s *UserService) GetTopTracks(ctx context.Context, params UserGetTopParams) (UserGetTopTracksResponse, error) {
	var response UserGetTopTracksResponse
	if err := s.getTop(ctx, "user.getTopTracks", params, &response); err != nil {
		return UserGetTopTracksResponse{}, fmt.Errorf("user.getTopTracks request: %w", err)
	}
	return response, nil
}

func (s *UserService) GetWeeklyAlbumChart(ctx context.Context, params UserGetWeeklyChartParams) (UserGetWeeklyAlbumChartResponse, error) {
	var response UserGetWeeklyAlbumChartResponse
	if err := s.getWeeklyChart(ctx, "user.getWeeklyAlbumChart", params, &response); err != nil {
		return UserGetWeeklyAlbumChartResponse{}, fmt.Errorf("user.getWeeklyAlbumChart request: %w", err)
	}
	return response, nil
}

func (s *UserService) GetWeeklyArtistChart(ctx context.Context, params UserGetWeeklyChartParams) (UserGetWeeklyArtistChartResponse, error) {
	var response UserGetWeeklyArtistChartResponse
	if err := s.getWeeklyChart(ctx, "user.getWeeklyArtistChart", params, &response); err != nil {
		return UserGetWeeklyArtistChartResponse{}, fmt.Errorf("user.getWeeklyArtistChart request: %w", err)
	}
	return response, nil
}

func (s *UserService) GetWeeklyChartList(ctx context.Context, params UserGetWeeklyChartListParams) (UserGetWeeklyChartListResponse, error) {
	values := url.Values{}
	if err := requireNonEmpty("user", params.User); err != nil {
		return UserGetWeeklyChartListResponse{}, fmt.Errorf("validate user.getWeeklyChartList params: %w", err)
	}
	values.Set("user", params.User)

	var response UserGetWeeklyChartListResponse
	if err := s.client.do(ctx, "user.getWeeklyChartList", values, &response); err != nil {
		return UserGetWeeklyChartListResponse{}, fmt.Errorf("user.getWeeklyChartList request: %w", err)
	}
	return response, nil
}

func (s *UserService) GetWeeklyTrackChart(ctx context.Context, params UserGetWeeklyChartParams) (UserGetWeeklyTrackChartResponse, error) {
	var response UserGetWeeklyTrackChartResponse
	if err := s.getWeeklyChart(ctx, "user.getWeeklyTrackChart", params, &response); err != nil {
		return UserGetWeeklyTrackChartResponse{}, fmt.Errorf("user.getWeeklyTrackChart request: %w", err)
	}
	return response, nil
}

func (s *UserService) getTop(ctx context.Context, method string, params UserGetTopParams, out any) error {
	values, err := buildUserPageQuery(params.User, params.Page, params.Limit)
	if err != nil {
		return fmt.Errorf("validate top params: %w", err)
	}
	setOptional(values, "period", params.Period)

	switch method {
	case "user.getTopAlbums":
	case "user.getTopArtists":
	case "user.getTopTracks":
	default:
		return fmt.Errorf("unsupported user top method %q: %w", method, ErrInvalidParameter)
	}
	if err := s.client.do(ctx, method, values, out); err != nil {
		return err
	}
	return nil
}

func (s *UserService) getWeeklyChart(ctx context.Context, method string, params UserGetWeeklyChartParams, out any) error {
	values := url.Values{}
	if err := requireNonEmpty("user", params.User); err != nil {
		return fmt.Errorf("validate weekly chart params: %w", err)
	}
	values.Set("user", params.User)
	if err := setOptionalInt64(values, "from", params.From); err != nil {
		return fmt.Errorf("validate weekly chart params: %w", err)
	}
	if err := setOptionalInt64(values, "to", params.To); err != nil {
		return fmt.Errorf("validate weekly chart params: %w", err)
	}

	if err := s.client.do(ctx, method, values, out); err != nil {
		return err
	}
	return nil
}

func validateTaggingType(value string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	if normalized == "" {
		return "", fmt.Errorf("taggingtype is required: %w", ErrMissingParameter)
	}

	switch normalized {
	case "artist", "album", "track":
		return normalized, nil
	default:
		return "", fmt.Errorf("taggingtype must be one of artist|album|track: %w", ErrInvalidParameter)
	}
}

func buildUserPageQuery(user string, page, limit int) (url.Values, error) {
	values := url.Values{}
	if err := requireNonEmpty("user", user); err != nil {
		return nil, err
	}
	values.Set("user", user)
	if err := setOptionalInt(values, "page", page); err != nil {
		return nil, err
	}
	if err := setOptionalInt(values, "limit", limit); err != nil {
		return nil, err
	}
	return values, nil
}
