package lastfm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type apiErrorEnvelope struct {
	Error   int    `json:"error"`
	Message string `json:"message"`
}

func (c *Client) do(ctx context.Context, method string, params url.Values, out any) error {
	if ctx == nil {
		return fmt.Errorf("build request context: %w", ErrNilContext)
	}
	if strings.TrimSpace(method) == "" {
		return fmt.Errorf("method is required: %w", ErrMissingParameter)
	}
	if out == nil {
		return fmt.Errorf("output target is nil: %w", ErrInvalidParameter)
	}

	query := url.Values{}
	for key, values := range params {
		for _, value := range values {
			query.Add(key, value)
		}
	}
	query.Set("method", method)
	query.Set("api_key", c.apiKey)
	query.Set("format", "json")

	requestURL, err := url.Parse(c.baseURL)
	if err != nil {
		return fmt.Errorf("parse base url: %w", err)
	}
	requestURL.RawQuery = query.Encode()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL.String(), nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return fmt.Errorf("perform request: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return fmt.Errorf("read response body: %w", err)
	}

	var envelope apiErrorEnvelope
	if err := json.Unmarshal(body, &envelope); err == nil && envelope.Error != 0 {
		return &APIError{
			Code:    envelope.Error,
			Message: envelope.Message,
		}
	}

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusBadRequest {
		return fmt.Errorf(
			"lastfm request failed status=%d body=%s: %w",
			response.StatusCode,
			string(body),
			ErrHTTPResponse,
		)
	}

	if err := json.Unmarshal(body, out); err != nil {
		normalized, nerr := normalizeNumbers(body)
		if nerr != nil {
			return fmt.Errorf("decode response json: %w", err)
		}
		if err := json.Unmarshal(normalized, out); err != nil {
			return fmt.Errorf("decode response json: %w", err)
		}
	}

	return nil
}

// normalizeNumbers converts all JSON number values to JSON string values.
// Last.fm API inconsistently returns some fields as numbers in certain
// endpoints and as strings in others. Since all response struct fields
// use string types, converting numbers to strings ensures consistent decoding.
func normalizeNumbers(data []byte) ([]byte, error) {
	var raw any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&raw); err != nil {
		return nil, err
	}
	convertNumbers(raw)
	return json.Marshal(raw)
}

func convertNumbers(v any) {
	switch v := v.(type) {
	case map[string]any:
		for key, val := range v {
			if n, ok := val.(json.Number); ok {
				v[key] = n.String()
			} else {
				convertNumbers(val)
			}
		}
	case []any:
		for i, val := range v {
			if n, ok := val.(json.Number); ok {
				v[i] = n.String()
			} else {
				convertNumbers(val)
			}
		}
	}
}

func requireNonEmpty(name, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s is required: %w", name, ErrMissingParameter)
	}

	return nil
}

func setOptional(values url.Values, key, value string) {
	if strings.TrimSpace(value) != "" {
		values.Set(key, value)
	}
}

func setOptionalInt(values url.Values, key string, value int) error {
	if value == 0 {
		return nil
	}
	if value < 0 {
		return fmt.Errorf("%s must be greater than zero: %w", key, ErrInvalidParameter)
	}
	values.Set(key, strconv.Itoa(value))

	return nil
}

func setOptionalInt64(values url.Values, key string, value int64) error {
	if value == 0 {
		return nil
	}
	if value < 0 {
		return fmt.Errorf("%s must be greater than zero: %w", key, ErrInvalidParameter)
	}
	values.Set(key, strconv.FormatInt(value, 10))

	return nil
}

func setOptionalBool(values url.Values, key string, value bool) {
	if value {
		values.Set(key, "1")
	}
}
