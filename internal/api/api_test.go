package api

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/MASHINISTPROJECT/servlab-music-server/internal/config"
	"github.com/MASHINISTPROJECT/servlab-music-server/internal/scanner"
	"github.com/MASHINISTPROJECT/servlab-music-server/internal/store"
)

func TestHealthAuthAndRangeStream(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "song.mp3"), []byte("0123456789"), 0o600); err != nil {
		t.Fatal(err)
	}
	musicStore, err := store.Open(filepath.Join(root, "music.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer musicStore.Close()
	musicScanner := scanner.New(musicStore, root)
	if _, err := musicScanner.Scan(context.Background()); err != nil {
		t.Fatal(err)
	}
	cfg := config.Default()
	cfg.MusicPath = root
	cfg.Token = "test-token"
	handler := NewHandler(musicStore, musicScanner, cfg)

	request := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("health status: %d", response.Code)
	}

	request = httptest.NewRequest(http.MethodGet, "/api/tracks", nil)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status: %d", response.Code)
	}

	request = httptest.NewRequest(http.MethodGet, "/api/tracks", nil)
	request.Header.Set("Authorization", "Bearer test-token")
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("tracks status: %d body=%s", response.Code, response.Body.String())
	}

	request = httptest.NewRequest(http.MethodGet, "/api/tracks/1/stream", nil)
	request.Header.Set("Authorization", "Bearer test-token")
	request.Header.Set("Range", "bytes=2-5")
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	body, err := io.ReadAll(response.Result().Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.Code != http.StatusPartialContent || string(body) != "2345" {
		t.Fatalf("range response: status=%d body=%q headers=%v", response.Code, body, response.Header())
	}
	if got := response.Header().Get("Content-Range"); got != "bytes 2-5/10" {
		t.Fatalf("content range: %q", got)
	}
}
