package lastfm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

type OneOrMany[T any] []T

func (o *OneOrMany[T]) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		*o = nil
		return nil
	}

	var list []T
	if err := json.Unmarshal(trimmed, &list); err == nil {
		*o = list
		return nil
	}

	var single T
	if err := json.Unmarshal(trimmed, &single); err != nil {
		return fmt.Errorf("unmarshal one or many: %w", err)
	}
	*o = []T{single}

	return nil
}

type Image struct {
	URL  string `json:"#text"`
	Size string `json:"size"`
}

type TextReference struct {
	Text string `json:"#text"`
	Mbid string `json:"mbid"`
}

type ArtistReference struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Mbid string `json:"mbid"`
}

type Streamable struct {
	Text      string `json:"#text"`
	FullTrack string `json:"fulltrack"`
}

func (s *Streamable) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil
	}

	var str string
	if err := json.Unmarshal(trimmed, &str); err == nil {
		s.Text = strings.TrimSpace(str)
		return nil
	}

	type streamableAlias Streamable
	var alias streamableAlias
	if err := json.Unmarshal(trimmed, &alias); err != nil {
		return fmt.Errorf("unmarshal streamable: %w", err)
	}
	*s = Streamable(alias)
	return nil
}

type Rank struct {
	Rank string `json:"rank"`
}

type Date struct {
	Text string `json:"#text"`
	UTS  string `json:"uts"`
}

type Wiki struct {
	Published string `json:"published"`
	Summary   string `json:"summary"`
	Content   string `json:"content"`
}

type PaginationAttr struct {
	Page       string `json:"page"`
	PerPage    string `json:"perPage"`
	TotalPages string `json:"totalPages"`
	Total      string `json:"total"`
	User       string `json:"user"`
}

type WeeklyAttr struct {
	From string `json:"from"`
	To   string `json:"to"`
	User string `json:"user"`
}

type Tag struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
