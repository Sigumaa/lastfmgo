package lastfm

type AlbumGetInfoResponse struct {
	Album AlbumInfo `json:"album"`
}

type AlbumGetTagsResponse struct {
	Tags AlbumTags `json:"tags"`
}

type AlbumGetTopTagsResponse struct {
	TopTags AlbumTopTags `json:"toptags"`
}

type AlbumSearchResponse struct {
	Results AlbumSearchResults `json:"results"`
}

type AlbumInfo struct {
	Name      string         `json:"name"`
	Artist    string         `json:"artist"`
	Mbid      string         `json:"mbid"`
	URL       string         `json:"url"`
	Listeners string         `json:"listeners"`
	PlayCount string         `json:"playcount"`
	Tracks    AlbumTrackList `json:"tracks"`
	Tags      AlbumTopTags   `json:"tags"`
	Wiki      Wiki           `json:"wiki"`
	Image     []Image        `json:"image"`
}

type AlbumTrackList struct {
	Track OneOrMany[AlbumTrack] `json:"track"`
}

type AlbumTrack struct {
	Name       string          `json:"name"`
	URL        string          `json:"url"`
	Duration   string          `json:"duration"`
	Streamable Streamable      `json:"streamable"`
	Rank       Rank            `json:"@attr"`
	Artist     ArtistReference `json:"artist"`
}

type AlbumTags struct {
	Tag  OneOrMany[Tag] `json:"tag"`
	Attr struct {
		Artist string `json:"artist"`
		Album  string `json:"album"`
	} `json:"@attr"`
}

type AlbumTopTags struct {
	Tag  OneOrMany[AlbumTopTag] `json:"tag"`
	Attr struct {
		Artist string `json:"artist"`
		Album  string `json:"album"`
	} `json:"@attr"`
}

type AlbumTopTag struct {
	Name  string `json:"name"`
	URL   string `json:"url"`
	Count string `json:"count"`
}

type AlbumSearchResults struct {
	AlbumMatches struct {
		Album OneOrMany[AlbumSearchMatch] `json:"album"`
	} `json:"albummatches"`
	OpenSearchQuery OpenSearchQuery `json:"opensearch:Query"`
	TotalResults    string          `json:"opensearch:totalResults"`
	StartIndex      string          `json:"opensearch:startIndex"`
	ItemsPerPage    string          `json:"opensearch:itemsPerPage"`
}

type AlbumSearchMatch struct {
	Name   string  `json:"name"`
	Artist string  `json:"artist"`
	URL    string  `json:"url"`
	Mbid   string  `json:"mbid"`
	Image  []Image `json:"image"`
}
