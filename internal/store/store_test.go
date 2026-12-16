package store

import (
	"context"
	"testing"
	"time"
)

func TestTracksAndPlaylists(t *testing.T) {
	musicStore, err := Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer musicStore.Close()
	ctx := context.Background()

	tx, err := musicStore.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	track := Track{
		Path:      "/music/song.mp3",
		Title:     "Song",
		Artist:    "Artist",
		Album:     "Album",
		Filename:  "song.mp3",
		Format:    "mp3",
		Size:      10,
		ModTime:   time.Now(),
		CoverMIME: "image/jpeg",
		CoverData: []byte{0xff, 0xd8, 0xff, 0xd9},
	}
	if err := musicStore.UpsertTrack(ctx, tx, track, 1); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	tracks, total, err := musicStore.ListTracks(ctx, "artist", 50, 0)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(tracks) != 1 || !tracks[0].HasCover {
		t.Fatalf("unexpected tracks: total=%d tracks=%+v", total, tracks)
	}
	byPath, err := musicStore.GetTrackByPath(ctx, track.Path)
	if err != nil || byPath.ID != tracks[0].ID {
		t.Fatalf("unexpected track by path: %+v %v", byPath, err)
	}
	mimeType, cover, err := musicStore.GetCover(ctx, tracks[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	if mimeType != "image/jpeg" || len(cover) != 4 {
		t.Fatalf("unexpected cover: %s %v", mimeType, cover)
	}

	playlist, err := musicStore.CreatePlaylist(ctx, "Favorites")
	if err != nil {
		t.Fatal(err)
	}
	if err := musicStore.AddPlaylistTrack(ctx, playlist.ID, tracks[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := musicStore.AddPlaylistTrack(ctx, playlist.ID, tracks[0].ID); err != nil {
		t.Fatal(err)
	}
	gotPlaylist, gotTracks, err := musicStore.GetPlaylist(ctx, playlist.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gotPlaylist.TrackCount != 1 || len(gotTracks) != 1 || gotTracks[0].Title != "Song" {
		t.Fatalf("unexpected playlist: %+v tracks=%+v", gotPlaylist, gotTracks)
	}
	if err := musicStore.RemovePlaylistTrack(ctx, playlist.ID, tracks[0].ID); err != nil {
		t.Fatal(err)
	}
	if err := musicStore.DeletePlaylist(ctx, playlist.ID); err != nil {
		t.Fatal(err)
	}

	name, err := musicStore.GetSetting(ctx, "client_name")
	if err != nil || name != "" {
		t.Fatalf("unexpected initial client name: %q %v", name, err)
	}
	if err := musicStore.SetSetting(ctx, "client_name", "My Music"); err != nil {
		t.Fatal(err)
	}
	name, err = musicStore.GetSetting(ctx, "client_name")
	if err != nil || name != "My Music" {
		t.Fatalf("unexpected saved client name: %q %v", name, err)
	}
}
