package lastfm

type GeoGetTopArtistsResponse struct {
	TopArtists GeoTopArtists `json:"topartists"`
}

type GeoGetTopTracksResponse struct {
	Tracks GeoTopTracks `json:"tracks"`
}

type GeoTopArtists struct {
	Artist OneOrMany[GeoArtist] `json:"artist"`
	Attr   struct {
		Country    string `json:"country"`
		Page       string `json:"page"`
		PerPage    string `json:"perPage"`
		TotalPages string `json:"totalPages"`
		Total      string `json:"total"`
	} `json:"@attr"`
}

type GeoArtist struct {
	Name       string  `json:"name"`
	Mbid       string  `json:"mbid"`
	URL        string  `json:"url"`
	Streamable string  `json:"streamable"`
	Listeners  string  `json:"listeners"`
	Image      []Image `json:"image"`
}

type GeoTopTracks struct {
	Track OneOrMany[GeoTrack] `json:"track"`
	Attr  struct {
		Country    string `json:"country"`
		Location   string `json:"location"`
		Page       string `json:"page"`
		PerPage    string `json:"perPage"`
		TotalPages string `json:"totalPages"`
		Total      string `json:"total"`
	} `json:"@attr"`
}

type GeoTrack struct {
	Name       string          `json:"name"`
	Duration   string          `json:"duration"`
	Listeners  string          `json:"listeners"`
	Mbid       string          `json:"mbid"`
	URL        string          `json:"url"`
	Streamable Streamable      `json:"streamable"`
	Rank       Rank            `json:"@attr"`
	Artist     ArtistReference `json:"artist"`
	Image      []Image         `json:"image"`
}
