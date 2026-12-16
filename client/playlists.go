package main

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

type Playlist struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	TrackCount int       `json:"track_count"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type PlaylistList struct {
	Playlists []Playlist `json:"playlists"`
}

type PlaylistDetail struct {
	Playlist Playlist `json:"playlist"`
	Tracks   []Track  `json:"tracks"`
}

func (a *App) GetPlaylists() (PlaylistList, error) {
	ctx, cancel := context.WithTimeout(a.appContext(), 20*time.Second)
	defer cancel()
	request, err := a.newAPIRequest(ctx, http.MethodGet, "/api/playlists", nil, "")
	if err != nil {
		return PlaylistList{}, err
	}
	response, err := a.httpClient().Do(request)
	if err != nil {
		return PlaylistList{}, fmt.Errorf("получить плейлисты: %w", err)
	}
	var list PlaylistList
	if err := decodeAPIResponse(response, &list); err != nil {
		return PlaylistList{}, err
	}
	if list.Playlists == nil {
		list.Playlists = make([]Playlist, 0)
	}
	return list, nil
}

func (a *App) GetPlaylist(playlistID int64) (PlaylistDetail, error) {
	if playlistID < 1 {
		return PlaylistDetail{}, fmt.Errorf("некорректный ID плейлиста")
	}
	ctx, cancel := context.WithTimeout(a.appContext(), 20*time.Second)
	defer cancel()
	request, err := a.newAPIRequest(ctx, http.MethodGet, "/api/playlists/"+strconv.FormatInt(playlistID, 10), nil, "")
	if err != nil {
		return PlaylistDetail{}, err
	}
	response, err := a.httpClient().Do(request)
	if err != nil {
		return PlaylistDetail{}, fmt.Errorf("получить плейлист: %w", err)
	}
	var detail PlaylistDetail
	if err := decodeAPIResponse(response, &detail); err != nil {
		return PlaylistDetail{}, err
	}
	if detail.Tracks == nil {
		detail.Tracks = make([]Track, 0)
	}
	a.decorateTracks(detail.Tracks)
	return detail, nil
}
