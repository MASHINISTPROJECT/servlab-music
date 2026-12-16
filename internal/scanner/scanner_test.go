package scanner

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/MASHINISTPROJECT/servlab-music-server/internal/store"
)

func TestScanFallbackAndRemoveStale(t *testing.T) {
	root := t.TempDir()
	musicPath := filepath.Join(root, "song.MP3")
	if err := os.WriteFile(musicPath, []byte("not a real mp3"), 0o600); err != nil {
		t.Fatal(err)
	}
	musicStore, err := store.Open(filepath.Join(root, "music.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer musicStore.Close()

	musicScanner := New(musicStore, root)
	result, err := musicScanner.Scan(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if result.Scanned != 1 || len(result.Errors) != 1 {
		t.Fatalf("unexpected scan result: %+v", result)
	}
	tracks, total, err := musicStore.ListTracks(context.Background(), "", 50, 0)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(tracks) != 1 || tracks[0].Title != "song" || tracks[0].Format != "mp3" {
		t.Fatalf("unexpected tracks: total=%d tracks=%+v", total, tracks)
	}

	if err := os.Remove(musicPath); err != nil {
		t.Fatal(err)
	}
	result, err = musicScanner.Scan(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if result.Removed != 1 {
		t.Fatalf("expected one stale track, got %+v", result)
	}
	_, total, err = musicStore.ListTracks(context.Background(), "", 50, 0)
	if err != nil {
		t.Fatal(err)
	}
	if total != 0 {
		t.Fatalf("expected empty catalog, got %d", total)
	}
}

func TestScanFile(t *testing.T) {
	root := t.TempDir()
	musicPath := filepath.Join(root, "single.mp3")
	if err := os.WriteFile(musicPath, []byte("not a real mp3"), 0o600); err != nil {
		t.Fatal(err)
	}
	musicStore, err := store.Open(filepath.Join(root, "music.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer musicStore.Close()

	track, warning, err := New(musicStore, root).ScanFile(context.Background(), musicPath)
	if err != nil {
		t.Fatal(err)
	}
	if track.ID < 1 || track.Title != "single" || warning == "" {
		t.Fatalf("unexpected single-file scan: track=%+v warning=%q", track, warning)
	}
}
