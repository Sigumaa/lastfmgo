package lastfm

type LibraryGetArtistsResponse struct {
	Artists LibraryArtists `json:"artists"`
}

type LibraryArtists struct {
	Artist OneOrMany[LibraryArtist] `json:"artist"`
	Attr   struct {
		User       string `json:"user"`
		Page       string `json:"page"`
		PerPage    string `json:"perPage"`
		TotalPages string `json:"totalPages"`
		Total      string `json:"total"`
	} `json:"@attr"`
}

type LibraryArtist struct {
	Name       string  `json:"name"`
	PlayCount  string  `json:"playcount"`
	TagCount   string  `json:"tagcount"`
	Mbid       string  `json:"mbid"`
	URL        string  `json:"url"`
	Streamable string  `json:"streamable"`
	Image      []Image `json:"image"`
}
