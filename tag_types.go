package lastfm

type TagGetInfoResponse struct {
	Tag TagInfo `json:"tag"`
}

type TagGetSimilarResponse struct {
	SimilarTags TagSimilarTags `json:"similartags"`
}

type TagGetTopAlbumsResponse struct {
	Albums TagTopAlbums `json:"albums"`
}

type TagGetTopArtistsResponse struct {
	TopArtists TagTopArtists `json:"topartists"`
}

type TagGetTopTagsResponse struct {
	TopTags TagTopTags `json:"toptags"`
}

type TagGetTopTracksResponse struct {
	Tracks TagTopTracks `json:"tracks"`
}

type TagGetWeeklyChartListResponse struct {
	WeeklyChartList TagWeeklyChartList `json:"weeklychartlist"`
}

type TagInfo struct {
	Name       string `json:"name"`
	Total      string `json:"total"`
	Reach      string `json:"reach"`
	Taggings   string `json:"taggings"`
	Streamable string `json:"streamable"`
	Wiki       Wiki   `json:"wiki"`
}

type TagSimilarTags struct {
	Tag OneOrMany[Tag] `json:"tag"`
}

type TagTopAlbums struct {
	Album OneOrMany[TagAlbum] `json:"album"`
	Attr  struct {
		Tag        string `json:"tag"`
		Page       string `json:"page"`
		PerPage    string `json:"perPage"`
		TotalPages string `json:"totalPages"`
		Total      string `json:"total"`
	} `json:"@attr"`
}

type TagAlbum struct {
	Name       string          `json:"name"`
	Mbid       string          `json:"mbid"`
	URL        string          `json:"url"`
	Streamable string          `json:"streamable"`
	Artist     ArtistReference `json:"artist"`
	Image      []Image         `json:"image"`
}

type TagTopArtists struct {
	Artist OneOrMany[TagArtist] `json:"artist"`
	Attr   struct {
		Tag        string `json:"tag"`
		Page       string `json:"page"`
		PerPage    string `json:"perPage"`
		TotalPages string `json:"totalPages"`
		Total      string `json:"total"`
	} `json:"@attr"`
}

type TagArtist struct {
	Name       string  `json:"name"`
	Mbid       string  `json:"mbid"`
	URL        string  `json:"url"`
	Streamable string  `json:"streamable"`
	Image      []Image `json:"image"`
}

type TagTopTags struct {
	Tag  OneOrMany[TagTopTag] `json:"tag"`
	Attr struct {
		Tag        string `json:"tag"`
		Page       string `json:"page"`
		PerPage    string `json:"perPage"`
		TotalPages string `json:"totalPages"`
		Total      string `json:"total"`
	} `json:"@attr"`
}

type TagTopTag struct {
	Name  string `json:"name"`
	URL   string `json:"url"`
	Count string `json:"count"`
}

type TagTopTracks struct {
	Track OneOrMany[TagTrack] `json:"track"`
	Attr  struct {
		Tag        string `json:"tag"`
		Page       string `json:"page"`
		PerPage    string `json:"perPage"`
		TotalPages string `json:"totalPages"`
		Total      string `json:"total"`
	} `json:"@attr"`
}

type TagTrack struct {
	Name       string          `json:"name"`
	Duration   string          `json:"duration"`
	MBID       string          `json:"mbid"`
	URL        string          `json:"url"`
	Streamable Streamable      `json:"streamable"`
	Artist     ArtistReference `json:"artist"`
	Image      []Image         `json:"image"`
}

type TagWeeklyChartList struct {
	Chart OneOrMany[TagWeeklyPeriod] `json:"chart"`
	Attr  struct {
		Tag string `json:"tag"`
	} `json:"@attr"`
}

type TagWeeklyPeriod struct {
	From string `json:"from"`
	To   string `json:"to"`
}
