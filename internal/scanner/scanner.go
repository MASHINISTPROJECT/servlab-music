package scanner

import (
	"context"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/MASHINISTPROJECT/servlab-music-server/internal/store"
	"github.com/dhowden/tag"
)

type Result struct {
	Scanned int      `json:"scanned"`
	Removed int64    `json:"removed"`
	Errors  []string `json:"errors,omitempty"`
}

type Scanner struct {
	store *store.Store
	root  string
	mu    sync.Mutex
}

func New(musicStore *store.Store, root string) *Scanner {
	return &Scanner{store: musicStore, root: root}
}

func (s *Scanner) Scan(ctx context.Context) (Result, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var result Result
	root, err := filepath.Abs(s.root)
	if err != nil {
		return result, fmt.Errorf("resolve music path: %w", err)
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return result, fmt.Errorf("resolve music path symlinks: %w", err)
	}
	info, err := os.Stat(root)
	if err != nil {
		return result, fmt.Errorf("stat music path: %w", err)
	}
	if !info.IsDir() {
		return result, fmt.Errorf("music path is not a directory: %s", root)
	}

	seen := time.Now().UTC().UnixNano()
	tx, err := s.store.Begin(ctx)
	if err != nil {
		return result, fmt.Errorf("begin scan transaction: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()

	walkErr := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", path, err))
			return nil
		}
		if entry.IsDir() {
			return nil
		}
		extension := strings.ToLower(filepath.Ext(entry.Name()))
		if extension != ".mp3" && extension != ".flac" {
			return nil
		}

		track, readErr := readTrack(path)
		if readErr != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", path, readErr))
		}
		if track.Path == "" {
			return nil
		}
		if err := s.store.UpsertTrack(ctx, tx, track, seen); err != nil {
			return err
		}
		result.Scanned++
		return nil
	})
	if walkErr != nil {
		return result, fmt.Errorf("walk music directory: %w", walkErr)
	}

	removed, err := s.store.DeleteStaleTracks(ctx, tx, seen)
	if err != nil {
		return result, err
	}
	if err := tx.Commit(); err != nil {
		return result, fmt.Errorf("commit scan: %w", err)
	}
	committed = true
	result.Removed = removed
	return result, nil
}

func (s *Scanner) ScanFile(ctx context.Context, path string) (store.Track, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	extension := strings.ToLower(filepath.Ext(path))
	if extension != ".mp3" && extension != ".flac" {
		return store.Track{}, "", fmt.Errorf("unsupported audio format: %s", extension)
	}
	track, readErr := readTrack(path)
	if track.Path == "" {
		if readErr == nil {
			readErr = fmt.Errorf("could not read audio file")
		}
		return store.Track{}, "", readErr
	}

	tx, err := s.store.Begin(ctx)
	if err != nil {
		return store.Track{}, "", fmt.Errorf("begin track transaction: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback()
		}
	}()
	if err := s.store.UpsertTrack(ctx, tx, track, time.Now().UTC().UnixNano()); err != nil {
		return store.Track{}, "", err
	}
	if err := tx.Commit(); err != nil {
		return store.Track{}, "", fmt.Errorf("commit track: %w", err)
	}
	committed = true

	stored, err := s.store.GetTrackByPath(ctx, track.Path)
	if err != nil {
		return store.Track{}, "", fmt.Errorf("load indexed track: %w", err)
	}
	if readErr != nil {
		return stored, readErr.Error(), nil
	}
	return stored, "", nil
}

func readTrack(path string) (store.Track, error) {
	info, err := os.Stat(path)
	if err != nil {
		return store.Track{}, err
	}
	if !info.Mode().IsRegular() {
		return store.Track{}, fmt.Errorf("not a regular file")
	}

	extension := strings.ToLower(filepath.Ext(info.Name()))
	track := store.Track{
		Path:     path,
		Title:    strings.TrimSuffix(info.Name(), filepath.Ext(info.Name())),
		Filename: info.Name(),
		Format:   strings.TrimPrefix(extension, "."),
		Size:     info.Size(),
		ModTime:  info.ModTime().UTC(),
	}

	file, err := os.Open(path)
	if err != nil {
		return track, err
	}
	defer file.Close()

	metadata, err := tag.ReadFrom(file)
	if err != nil {
		return track, fmt.Errorf("read tags: %w", err)
	}
	if value := strings.TrimSpace(metadata.Title()); value != "" {
		track.Title = value
	}
	track.Artist = strings.TrimSpace(metadata.Artist())
	track.Album = strings.TrimSpace(metadata.Album())

	if picture := metadata.Picture(); picture != nil && len(picture.Data) > 0 {
		track.CoverData = picture.Data
		track.CoverMIME = strings.TrimSpace(picture.MIMEType)
		if track.CoverMIME == "" {
			track.CoverMIME = http.DetectContentType(picture.Data)
		}
	}
	return track, nil
}
