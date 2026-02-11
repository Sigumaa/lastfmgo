package lastfm

type UserGetFriendsResponse struct {
	Friends UserFriends `json:"friends"`
}

type UserGetInfoResponse struct {
	User UserProfile `json:"user"`
}

type UserGetLovedTracksResponse struct {
	LovedTracks UserLovedTracks `json:"lovedtracks"`
}

type UserGetPersonalTagsResponse struct {
	Taggings UserTaggings `json:"taggings"`
}

type UserGetRecentTracksResponse struct {
	RecentTracks UserRecentTracks `json:"recenttracks"`
}

type UserGetTopAlbumsResponse struct {
	TopAlbums UserTopAlbums `json:"topalbums"`
}

type UserGetTopArtistsResponse struct {
	TopArtists UserTopArtists `json:"topartists"`
}

type UserGetTopTagsResponse struct {
	TopTags UserTopTags `json:"toptags"`
}

type UserGetTopTracksResponse struct {
	TopTracks UserTopTracks `json:"toptracks"`
}

type UserGetWeeklyAlbumChartResponse struct {
	WeeklyAlbumChart UserWeeklyAlbums `json:"weeklyalbumchart"`
}

type UserGetWeeklyArtistChartResponse struct {
	WeeklyArtistChart UserWeeklyArtists `json:"weeklyartistchart"`
}

type UserGetWeeklyChartListResponse struct {
	WeeklyChartList UserWeeklyChartList `json:"weeklychartlist"`
}

type UserGetWeeklyTrackChartResponse struct {
	WeeklyTrackChart UserWeeklyTracks `json:"weeklytrackchart"`
}

type UserRegistered struct {
	UnixTime string `json:"unixtime"`
	Text     string `json:"#text"`
}

type UserProfile struct {
	Name        string         `json:"name"`
	RealName    string         `json:"realname"`
	URL         string         `json:"url"`
	Country     string         `json:"country"`
	Age         string         `json:"age"`
	Gender      string         `json:"gender"`
	Subscriber  string         `json:"subscriber"`
	PlayCount   string         `json:"playcount"`
	Playlists   string         `json:"playlists"`
	Bootstrap   string         `json:"bootstrap"`
	Image       []Image        `json:"image"`
	Registered  UserRegistered `json:"registered"`
	Type        string         `json:"type"`
	ArtistCount string         `json:"artist_count"`
	TrackCount  string         `json:"track_count"`
	AlbumCount  string         `json:"album_count"`
}

type UserFriends struct {
	User OneOrMany[UserProfile] `json:"user"`
	Attr PaginationAttr         `json:"@attr"`
}

type UserLovedTracks struct {
	Track OneOrMany[UserLovedTrack] `json:"track"`
	Attr  PaginationAttr            `json:"@attr"`
}

type UserLovedTrack struct {
	Name       string          `json:"name"`
	Mbid       string          `json:"mbid"`
	URL        string          `json:"url"`
	Date       Date            `json:"date"`
	Artist     ArtistReference `json:"artist"`
	Image      []Image         `json:"image"`
	Streamable Streamable      `json:"streamable"`
}

type UserTaggings struct {
	Artists UserTaggedArtists `json:"artists"`
	Albums  UserTaggedAlbums  `json:"albums"`
	Tracks  UserTaggedTracks  `json:"tracks"`
	Attr    PaginationAttr    `json:"@attr"`
}

type UserTaggedArtists struct {
	Artist OneOrMany[ArtistReference] `json:"artist"`
}

type UserTaggedAlbums struct {
	Album OneOrMany[UserTaggedAlbum] `json:"album"`
}

type UserTaggedAlbum struct {
	Name   string          `json:"name"`
	URL    string          `json:"url"`
	Mbid   string          `json:"mbid"`
	Artist ArtistReference `json:"artist"`
	Image  []Image         `json:"image"`
}

type UserTaggedTracks struct {
	Track OneOrMany[UserTaggedTrack] `json:"track"`
}

type UserTaggedTrack struct {
	Name       string          `json:"name"`
	URL        string          `json:"url"`
	Mbid       string          `json:"mbid"`
	Artist     ArtistReference `json:"artist"`
	Image      []Image         `json:"image"`
	Streamable Streamable      `json:"streamable"`
}

type UserRecentTracks struct {
	Track OneOrMany[UserRecentTrack] `json:"track"`
	Attr  PaginationAttr             `json:"@attr"`
}

type UserRecentTrack struct {
	Name       string              `json:"name"`
	URL        string              `json:"url"`
	Mbid       string              `json:"mbid"`
	Date       Date                `json:"date"`
	Artist     TextReference       `json:"artist"`
	Album      TextReference       `json:"album"`
	Image      []Image             `json:"image"`
	Streamable Streamable          `json:"streamable"`
	Attr       UserRecentTrackAttr `json:"@attr"`
}

type UserRecentTrackAttr struct {
	NowPlaying string `json:"nowplaying"`
}

type UserTopAlbums struct {
	Album OneOrMany[UserTopAlbum] `json:"album"`
	Attr  PaginationAttr          `json:"@attr"`
}

type UserTopAlbum struct {
	Name      string          `json:"name"`
	URL       string          `json:"url"`
	Mbid      string          `json:"mbid"`
	PlayCount string          `json:"playcount"`
	Artist    ArtistReference `json:"artist"`
	Image     []Image         `json:"image"`
	Attr      Rank            `json:"@attr"`
}

type UserTopArtists struct {
	Artist OneOrMany[UserTopArtist] `json:"artist"`
	Attr   PaginationAttr           `json:"@attr"`
}

type UserTopArtist struct {
	Name       string  `json:"name"`
	URL        string  `json:"url"`
	Mbid       string  `json:"mbid"`
	PlayCount  string  `json:"playcount"`
	Streamable string  `json:"streamable"`
	Image      []Image `json:"image"`
	Attr       Rank    `json:"@attr"`
}

type UserTopTags struct {
	Tag  OneOrMany[UserTopTag] `json:"tag"`
	Attr PaginationAttr        `json:"@attr"`
}

type UserTopTag struct {
	Name  string `json:"name"`
	URL   string `json:"url"`
	Count string `json:"count"`
}

type UserTopTracks struct {
	Track OneOrMany[UserTopTrack] `json:"track"`
	Attr  PaginationAttr          `json:"@attr"`
}

type UserTopTrack struct {
	Name       string          `json:"name"`
	URL        string          `json:"url"`
	Mbid       string          `json:"mbid"`
	PlayCount  string          `json:"playcount"`
	Duration   string          `json:"duration"`
	Artist     ArtistReference `json:"artist"`
	Image      []Image         `json:"image"`
	Streamable Streamable      `json:"streamable"`
	Attr       Rank            `json:"@attr"`
}

type UserWeeklyAlbums struct {
	Album OneOrMany[UserWeeklyAlbum] `json:"album"`
	Attr  WeeklyAttr                 `json:"@attr"`
}

type UserWeeklyAlbum struct {
	Name      string          `json:"name"`
	URL       string          `json:"url"`
	Mbid      string          `json:"mbid"`
	PlayCount string          `json:"playcount"`
	Artist    ArtistReference `json:"artist"`
	Image     []Image         `json:"image"`
}

type UserWeeklyArtists struct {
	Artist OneOrMany[UserWeeklyArtist] `json:"artist"`
	Attr   WeeklyAttr                  `json:"@attr"`
}

type UserWeeklyArtist struct {
	Name      string `json:"name"`
	URL       string `json:"url"`
	Mbid      string `json:"mbid"`
	PlayCount string `json:"playcount"`
}

type UserWeeklyChartList struct {
	Chart OneOrMany[UserWeeklyPeriod] `json:"chart"`
	Attr  struct {
		User string `json:"user"`
	} `json:"@attr"`
}

type UserWeeklyPeriod struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type UserWeeklyTracks struct {
	Track OneOrMany[UserWeeklyTrack] `json:"track"`
	Attr  WeeklyAttr                 `json:"@attr"`
}

type UserWeeklyTrack struct {
	Name      string          `json:"name"`
	URL       string          `json:"url"`
	Mbid      string          `json:"mbid"`
	PlayCount string          `json:"playcount"`
	Artist    ArtistReference `json:"artist"`
}
