package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestConnectionMediaDownloadAndCache(t *testing.T) {
	audio := []byte("0123456789")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/health" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"status":"ok"}`))
			return
		}
		if r.Header.Get("Authorization") != "Bearer secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/api/tracks":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(TrackList{Tracks: []Track{{ID: 1, Title: "Song", Artist: "Artist", Filename: "song.mp3", Format: "mp3", HasCover: true, Size: int64(len(audio))}}, Total: 1, Page: 1, Limit: 50, Pages: 1})
		case "/api/tracks/1/stream":
			w.Header().Set("Content-Type", "audio/mpeg")
			http.ServeContent(w, r, "song.mp3", time.Now(), bytes.NewReader(audio))
		case "/api/tracks/1/cover":
			w.Header().Set("Content-Type", "image/jpeg")
			_, _ = w.Write([]byte{0xff, 0xd8, 0xff, 0xd9})
		case "/api/tracks/1/download":
			if r.Method != http.MethodPost {
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			w.Header().Set("Content-Type", "audio/mpeg")
			w.Header().Set("Content-Disposition", `attachment; filename="song.mp3"`)
			_, _ = w.Write(audio)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	app := &App{
		ctx:          context.Background(),
		settings:     Settings{ServerURL: server.URL, Token: "secret"},
		settingsPath: filepath.Join(t.TempDir(), "settings.json"),
		downloadDir:  filepath.Join(t.TempDir(), "Music", "ServLab"),
		client:       server.Client(),
	}
	if err := app.startMediaProxy(); err != nil {
		t.Fatal(err)
	}
	defer app.shutdown(context.Background())

	connection := app.CheckConnection(server.URL, "secret")
	if !connection.Success {
		t.Fatalf("connection failed: %+v", connection)
	}
	if err := app.SaveSettings(server.URL+"/", "secret"); err != nil {
		t.Fatal(err)
	}
	list, err := app.GetTracks(1, 50, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Tracks) != 1 || list.Tracks[0].StreamURL == "" || list.Tracks[0].CoverURL == "" || list.Tracks[0].IsCached {
		t.Fatalf("unexpected track list: %+v", list)
	}
	assertRangeResponse(t, list.Tracks[0].StreamURL, "2345")

	result, err := app.DownloadTrack(1)
	if err != nil {
		t.Fatal(err)
	}
	if !result.IsCached || result.Path == "" {
		t.Fatalf("unexpected download result: %+v", result)
	}
	data, err := os.ReadFile(result.Path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, audio) || !strings.HasSuffix(result.Path, "track-1-song.mp3") {
		t.Fatalf("unexpected downloaded file: %q %q", result.Path, data)
	}
	cachedList, err := app.GetTracks(1, 50, "")
	if err != nil {
		t.Fatal(err)
	}
	if !cachedList.Tracks[0].IsCached || !strings.Contains(cachedList.Tracks[0].StreamURL, "/cache/1") {
		t.Fatalf("track was not switched to cache: %+v", cachedList.Tracks[0])
	}
	assertRangeResponse(t, cachedList.Tracks[0].StreamURL, "2345")
}

func TestFilenameAndURLValidation(t *testing.T) {
	if _, err := normalizeServerURL("file:///tmp/music"); err == nil {
		t.Fatal("expected unsupported URL error")
	}
	if got, err := normalizeServerURL(" http://localhost:8080/ "); err != nil || got != "http://localhost:8080" {
		t.Fatalf("unexpected normalized URL: %q %v", got, err)
	}
	if got := downloadFilename(`attachment; filename="../song.mp3"`, 7, "audio/mpeg"); got != "song.mp3" {
		t.Fatalf("unexpected filename: %q", got)
	}
	if got := downloadFilename("", 7, "audio/flac"); got != "track-7.flac" {
		t.Fatalf("unexpected fallback filename: %q", got)
	}
}

func TestPlaylistsAndAdmin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/playlists":
			_ = json.NewEncoder(w).Encode(PlaylistList{Playlists: []Playlist{{ID: 1, Name: "Favorites", TrackCount: 1}}})
		case "/api/playlists/1":
			_ = json.NewEncoder(w).Encode(PlaylistDetail{Playlist: Playlist{ID: 1, Name: "Favorites", TrackCount: 1}, Tracks: []Track{{ID: 2, Title: "Playlist Song", Format: "mp3"}}})
		case "/api/admin/settings":
			if r.Method == http.MethodPut {
				var settings AdminSettings
				if err := json.NewDecoder(r.Body).Decode(&settings); err != nil {
					t.Error(err)
				}
				_ = json.NewEncoder(w).Encode(settings)
				return
			}
			_ = json.NewEncoder(w).Encode(AdminSettings{ClientName: "ServLab Test"})
		case "/api/admin/tracks/upload":
			file, header, err := r.FormFile("file")
			if err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			defer file.Close()
			data, err := io.ReadAll(file)
			if err != nil || string(data) != "audio" || header.Filename != "song.mp3" {
				t.Errorf("unexpected upload: %q %q %v", header.Filename, data, err)
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(UploadResult{Track: Track{ID: 3, Title: "Uploaded", Filename: header.Filename}, Message: "ok"})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	app := &App{ctx: context.Background(), settings: Settings{ServerURL: server.URL, Token: "secret"}, client: server.Client()}
	playlists, err := app.GetPlaylists()
	if err != nil || len(playlists.Playlists) != 1 {
		t.Fatalf("unexpected playlists: %+v %v", playlists, err)
	}
	detail, err := app.GetPlaylist(1)
	if err != nil || len(detail.Tracks) != 1 || detail.Tracks[0].StreamURL != "" {
		t.Fatalf("unexpected playlist detail: %+v %v", detail, err)
	}
	settings, err := app.GetAdminSettings()
	if err != nil || settings.ClientName != "ServLab Test" {
		t.Fatalf("unexpected admin settings: %+v %v", settings, err)
	}
	settings, err = app.UpdateClientName("Renamed")
	if err != nil || settings.ClientName != "Renamed" {
		t.Fatalf("unexpected renamed settings: %+v %v", settings, err)
	}
	path := filepath.Join(t.TempDir(), "song.mp3")
	if err := os.WriteFile(path, []byte("audio"), 0o600); err != nil {
		t.Fatal(err)
	}
	uploaded, err := app.uploadTrack(path)
	if err != nil || uploaded.Track.ID != 3 {
		t.Fatalf("unexpected upload result: %+v %v", uploaded, err)
	}
}

func assertRangeResponse(t *testing.T, endpoint, expected string) {
	t.Helper()
	request, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Range", "bytes=2-5")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusPartialContent || string(body) != expected {
		t.Fatalf("unexpected range response: status=%d body=%q headers=%v", response.StatusCode, body, response.Header)
	}
	if response.Header.Get("Content-Range") != "bytes 2-5/10" {
		t.Fatalf("unexpected content range: %q", response.Header.Get("Content-Range"))
	}
}
