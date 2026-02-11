# lastfmgo

Go client for Last.fm read APIs with `api_key` authentication.

## Module

`github.com/Sigumaa/lastfmgo`

## Authentication

- Supported authentication: `api_key` only
- API endpoint: `https://ws.audioscrobbler.com/2.0/`

## Install

```bash
go get github.com/Sigumaa/lastfmgo
```

## Usage

```go
package main

import (
	"context"
	"log"

	"github.com/Sigumaa/lastfmgo"
)

func main() {
	client, err := lastfm.New("your-api-key")
	if err != nil {
		log.Fatal(err)
	}

	resp, err := client.User.GetInfo(context.Background(), lastfm.UserGetInfoParams{
		User: "RJ",
	})
	if err != nil {
		log.Fatal(err)
	}

	log.Println(resp.User.Name)
}
```

## CLI

Required `.env` variables:

```env
APP_NAME=lastfmgo
API_KEY=your-api-key
SHARED_SECRET=your-shared-secret
REGISTERED_TO=your-lastfm-username
```

Now Playing (polling):

```bash
go run ./cmd/lastfm-nowplaying --user <lastfm_username> --interval 15
```

Check all supported methods once:

```bash
go run ./cmd/lastfm-check-all --user <lastfm_username>
```

The `--user` option is optional. If omitted, `REGISTERED_TO` is used.

## Supported APIs

- `user`: `getFriends`, `getInfo`, `getLovedTracks`, `getPersonalTags`, `getRecentTracks`, `getTopAlbums`, `getTopArtists`, `getTopTags`, `getTopTracks`, `getWeeklyAlbumChart`, `getWeeklyArtistChart`, `getWeeklyChartList`, `getWeeklyTrackChart`
- `artist`: `getCorrection`, `getInfo`, `getSimilar`, `getTags`, `getTopAlbums`, `getTopTags`, `getTopTracks`, `search`
- `album`: `getInfo`, `getTags`, `getTopTags`, `search`
- `track`: `getCorrection`, `getInfo`, `getSimilar`, `getTags`, `getTopTags`, `search`
- `chart`: `getTopArtists`, `getTopTags`, `getTopTracks`
- `tag`: `getInfo`, `getSimilar`, `getTopAlbums`, `getTopArtists`, `getTopTags`, `getTopTracks`, `getWeeklyChartList`
- `geo`: `getTopArtists`, `getTopTracks`
- `library`: `getArtists`

## Error Handling

- API response errors are returned as `*lastfm.APIError`
- Input validation errors use `ErrMissingParameter` / `ErrInvalidParameter`
- Wrapped errors use `%w` and support `errors.Is` / `errors.As`
