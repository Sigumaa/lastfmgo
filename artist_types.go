package lastfm

type ArtistGetCorrectionResponse struct {
	Corrections ArtistCorrections `json:"corrections"`
}

type ArtistGetInfoResponse struct {
	Artist ArtistInfo `json:"artist"`
}

type ArtistGetSimilarResponse struct {
	SimilarArtists ArtistSimilarArtists `json:"similarartists"`
}

type ArtistGetTagsResponse struct {
	Tags ArtistTags `json:"tags"`
}

type ArtistGetTopAlbumsResponse struct {
	TopAlbums ArtistTopAlbums `json:"topalbums"`
}

type ArtistGetTopTagsResponse struct {
	TopTags ArtistTopTags `json:"toptags"`
}

type ArtistGetTopTracksResponse struct {
	TopTracks ArtistTopTracks `json:"toptracks"`
}

type ArtistSearchResponse struct {
	Results ArtistSearchResults `json:"results"`
}

type ArtistCorrections struct {
	Correction OneOrMany[ArtistCorrection] `json:"correction"`
}

type ArtistCorrection struct {
	Artist ArtistReference `json:"artist"`
}

type ArtistInfo struct {
	Name       string               `json:"name"`
	Mbid       string               `json:"mbid"`
	URL        string               `json:"url"`
	Streamable string               `json:"streamable"`
	Ontour     string               `json:"ontour"`
	Stats      ArtistStats          `json:"stats"`
	Similar    ArtistSimilarArtists `json:"similar"`
	Tags       ArtistTopTags        `json:"tags"`
	Bio        Wiki                 `json:"bio"`
	Image      []Image              `json:"image"`
}

type ArtistStats struct {
	Listeners     string `json:"listeners"`
	PlayCount     string `json:"playcount"`
	UserPlayCount string `json:"userplaycount"`
}

type ArtistSimilarArtists struct {
	Artist OneOrMany[ArtistReference] `json:"artist"`
	Attr   struct {
		Artist string `json:"artist"`
	} `json:"@attr"`
}

type ArtistTags struct {
	Tag  OneOrMany[Tag] `json:"tag"`
	Attr struct {
		Artist string `json:"artist"`
	} `json:"@attr"`
}

type ArtistTopAlbums struct {
	Album OneOrMany[ArtistTopAlbum] `json:"album"`
	Attr  struct {
		Artist     string `json:"artist"`
		Page       string `json:"page"`
		PerPage    string `json:"perPage"`
		TotalPages string `json:"totalPages"`
		Total      string `json:"total"`
	} `json:"@attr"`
}

type ArtistTopAlbum struct {
	Name      string          `json:"name"`
	PlayCount string          `json:"playcount"`
	URL       string          `json:"url"`
	Mbid      string          `json:"mbid"`
	Artist    ArtistReference `json:"artist"`
	Image     []Image         `json:"image"`
}

type ArtistTopTags struct {
	Tag  OneOrMany[ArtistTopTag] `json:"tag"`
	Attr struct {
		Artist string `json:"artist"`
	} `json:"@attr"`
}

type ArtistTopTag struct {
	Name  string `json:"name"`
	Count string `json:"count"`
	URL   string `json:"url"`
}

type ArtistTopTracks struct {
	Track OneOrMany[ArtistTopTrack] `json:"track"`
	Attr  struct {
		Artist     string `json:"artist"`
		Page       string `json:"page"`
		PerPage    string `json:"perPage"`
		TotalPages string `json:"totalPages"`
		Total      string `json:"total"`
	} `json:"@attr"`
}

type ArtistTopTrack struct {
	Name       string          `json:"name"`
	Duration   string          `json:"duration"`
	PlayCount  string          `json:"playcount"`
	Listeners  string          `json:"listeners"`
	URL        string          `json:"url"`
	Mbid       string          `json:"mbid"`
	Streamable Streamable      `json:"streamable"`
	Rank       Rank            `json:"@attr"`
	Artist     ArtistReference `json:"artist"`
	Image      []Image         `json:"image"`
}

type ArtistSearchResults struct {
	ArtistMatches struct {
		Artist OneOrMany[ArtistSearchMatch] `json:"artist"`
	} `json:"artistmatches"`
	OpenSearchQuery OpenSearchQuery `json:"opensearch:Query"`
	TotalResults    string          `json:"opensearch:totalResults"`
	StartIndex      string          `json:"opensearch:startIndex"`
	ItemsPerPage    string          `json:"opensearch:itemsPerPage"`
	Attr            struct {
		For string `json:"for"`
	} `json:"@attr"`
}

type ArtistSearchMatch struct {
	Name       string  `json:"name"`
	Listeners  string  `json:"listeners"`
	Mbid       string  `json:"mbid"`
	URL        string  `json:"url"`
	Streamable string  `json:"streamable"`
	Image      []Image `json:"image"`
}

type OpenSearchQuery struct {
	Text        string `json:"#text"`
	Role        string `json:"role"`
	SearchTerms string `json:"searchTerms"`
	StartPage   string `json:"startPage"`
}
