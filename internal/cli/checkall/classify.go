package checkall

import (
	"errors"
	"strings"

	"github.com/Sigumaa/lastfmgo"
)

type FailureKind string

const (
	FailureHTTP      FailureKind = "HTTP"
	FailureDecode    FailureKind = "DECODE"
	FailureParameter FailureKind = "PARAMETER"
	FailureAPI       FailureKind = "API"
	FailureUnknown   FailureKind = "UNKNOWN"
)

func Classify(err error) FailureKind {
	if err == nil {
		return FailureUnknown
	}

	var apiErr *lastfm.APIError
	if errors.As(err, &apiErr) {
		return FailureAPI
	}

	if errors.Is(err, lastfm.ErrHTTPResponse) {
		return FailureHTTP
	}

	if errors.Is(err, lastfm.ErrMissingParameter) ||
		errors.Is(err, lastfm.ErrInvalidParameter) ||
		errors.Is(err, lastfm.ErrNilContext) {
		return FailureParameter
	}

	message := strings.ToLower(err.Error())
	if strings.Contains(message, "decode response json") || strings.Contains(message, "unmarshal") {
		return FailureDecode
	}
	if strings.Contains(message, "perform request") ||
		strings.Contains(message, "build request") ||
		strings.Contains(message, "read response body") ||
		strings.Contains(message, "status=") {
		return FailureHTTP
	}

	return FailureUnknown
}
