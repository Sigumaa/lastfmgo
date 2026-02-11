package lastfm

type ChartGetTopArtistsResponse struct {
	Artists ChartTopArtists `json:"artists"`
}

type ChartGetTopTagsResponse struct {
	Tags ChartTopTags `json:"tags"`
}

type ChartGetTopTracksResponse struct {
	Tracks ChartTopTracks `json:"tracks"`
}

type ChartTopArtists struct {
	Artist OneOrMany[ChartArtist] `json:"artist"`
	Attr   PaginationAttr         `json:"@attr"`
}

type ChartArtist struct {
	Name       string  `json:"name"`
	URL        string  `json:"url"`
	Mbid       string  `json:"mbid"`
	Listeners  string  `json:"listeners"`
	PlayCount  string  `json:"playcount"`
	Streamable string  `json:"streamable"`
	Image      []Image `json:"image"`
}

type ChartTopTags struct {
	Tag  OneOrMany[ChartTag] `json:"tag"`
	Attr PaginationAttr      `json:"@attr"`
}

type ChartTag struct {
	Name       string `json:"name"`
	URL        string `json:"url"`
	Reach      string `json:"reach"`
	Taggings   string `json:"taggings"`
	Streamable string `json:"streamable"`
	Wiki       Wiki   `json:"wiki"`
}

type ChartTopTracks struct {
	Track OneOrMany[ChartTrack] `json:"track"`
	Attr  PaginationAttr        `json:"@attr"`
}

type ChartTrack struct {
	Name       string          `json:"name"`
	URL        string          `json:"url"`
	Mbid       string          `json:"mbid"`
	Duration   string          `json:"duration"`
	Listeners  string          `json:"listeners"`
	PlayCount  string          `json:"playcount"`
	Streamable Streamable      `json:"streamable"`
	Artist     ArtistReference `json:"artist"`
	Image      []Image         `json:"image"`
}
