package lastfm

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultBaseURL = "https://ws.audioscrobbler.com/2.0/"

type Option func(*Client)

type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client

	User    *UserService
	Artist  *ArtistService
	Album   *AlbumService
	Track   *TrackService
	Chart   *ChartService
	Tag     *TagService
	Geo     *GeoService
	Library *LibraryService
}

func New(apiKey string, opts ...Option) (*Client, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, fmt.Errorf("api_key is required: %w", ErrMissingParameter)
	}

	client := &Client{
		apiKey:     apiKey,
		baseURL:    defaultBaseURL,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}

	for _, opt := range opts {
		opt(client)
	}

	if strings.TrimSpace(client.baseURL) == "" {
		return nil, fmt.Errorf("base url is empty: %w", ErrInvalidParameter)
	}

	parsedURL, err := url.Parse(client.baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse base url: %v: %w", err, ErrInvalidParameter)
	}
	if parsedURL.Scheme == "" || parsedURL.Host == "" {
		return nil, fmt.Errorf("base url must be absolute: %w", ErrInvalidParameter)
	}

	if client.httpClient == nil {
		return nil, fmt.Errorf("http client is required: %w", ErrInvalidParameter)
	}

	client.User = &UserService{client: client}
	client.Artist = &ArtistService{client: client}
	client.Album = &AlbumService{client: client}
	client.Track = &TrackService{client: client}
	client.Chart = &ChartService{client: client}
	client.Tag = &TagService{client: client}
	client.Geo = &GeoService{client: client}
	client.Library = &LibraryService{client: client}

	return client, nil
}

func WithBaseURL(baseURL string) Option {
	return func(c *Client) {
		c.baseURL = baseURL
	}
}

func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		c.httpClient = httpClient
	}
}
