package lastfm

import (
	"errors"
	"fmt"
)

var (
	ErrMissingParameter = errors.New("missing required parameter")
	ErrInvalidParameter = errors.New("invalid parameter")
	ErrNilContext       = errors.New("context is nil")
	ErrHTTPResponse     = errors.New("http response status is not successful")
)

// APIError represents an error payload returned by Last.fm APIs.
type APIError struct {
	Code    int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("lastfm api error %d: %s", e.Code, e.Message)
}
