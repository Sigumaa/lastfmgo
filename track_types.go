package lastfm

type TrackGetCorrectionResponse struct {
	Corrections TrackCorrections `json:"corrections"`
}

type TrackGetInfoResponse struct {
	Track TrackInfo `json:"track"`
}

type TrackGetSimilarResponse struct {
	SimilarTracks TrackSimilarTracks `json:"similartracks"`
}

type TrackGetTagsResponse struct {
	Tags TrackTags `json:"tags"`
}

type TrackGetTopTagsResponse struct {
	TopTags TrackTopTags `json:"toptags"`
}

type TrackSearchResponse struct {
	Results TrackSearchResults `json:"results"`
}

type TrackCorrections struct {
	Correction OneOrMany[TrackCorrection] `json:"correction"`
}

type TrackCorrection struct {
	Track TrackSummary `json:"track"`
}

type TrackInfo struct {
	Name       string          `json:"name"`
	Mbid       string          `json:"mbid"`
	URL        string          `json:"url"`
	Duration   string          `json:"duration"`
	Streamable Streamable      `json:"streamable"`
	Listeners  string          `json:"listeners"`
	PlayCount  string          `json:"playcount"`
	Artist     ArtistReference `json:"artist"`
	Album      TrackAlbum      `json:"album"`
	TopTags    TrackTopTags    `json:"toptags"`
	Wiki       Wiki            `json:"wiki"`
}

type TrackAlbum struct {
	Artist string  `json:"artist"`
	Title  string  `json:"title"`
	URL    string  `json:"url"`
	Mbid   string  `json:"mbid"`
	Image  []Image `json:"image"`
}

type TrackSimilarTracks struct {
	Track OneOrMany[TrackSummary] `json:"track"`
	Attr  struct {
		Artist string `json:"artist"`
		Track  string `json:"track"`
	} `json:"@attr"`
}

type TrackSummary struct {
	Name       string          `json:"name"`
	Mbid       string          `json:"mbid"`
	URL        string          `json:"url"`
	Duration   string          `json:"duration"`
	PlayCount  string          `json:"playcount"`
	Listeners  string          `json:"listeners"`
	Match      string          `json:"match"`
	Streamable Streamable      `json:"streamable"`
	Artist     ArtistReference `json:"artist"`
	Image      []Image         `json:"image"`
}

type TrackTags struct {
	Tag  OneOrMany[Tag] `json:"tag"`
	Attr struct {
		Artist string `json:"artist"`
		Track  string `json:"track"`
	} `json:"@attr"`
}

type TrackTopTags struct {
	Tag  OneOrMany[TrackTopTag] `json:"tag"`
	Attr struct {
		Artist string `json:"artist"`
		Track  string `json:"track"`
	} `json:"@attr"`
}

type TrackTopTag struct {
	Name  string `json:"name"`
	URL   string `json:"url"`
	Count string `json:"count"`
}

type TrackSearchResults struct {
	TrackMatches struct {
		Track OneOrMany[TrackSearchMatch] `json:"track"`
	} `json:"trackmatches"`
	OpenSearchQuery OpenSearchQuery `json:"opensearch:Query"`
	TotalResults    string          `json:"opensearch:totalResults"`
	StartIndex      string          `json:"opensearch:startIndex"`
	ItemsPerPage    string          `json:"opensearch:itemsPerPage"`
}

type TrackSearchMatch struct {
	Name       string  `json:"name"`
	Artist     string  `json:"artist"`
	URL        string  `json:"url"`
	Streamable string  `json:"streamable"`
	Listeners  string  `json:"listeners"`
	Image      []Image `json:"image"`
}
