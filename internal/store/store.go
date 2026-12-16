package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type Track struct {
	ID        int64     `json:"id"`
	Path      string    `json:"-"`
	Title     string    `json:"title"`
	Artist    string    `json:"artist"`
	Album     string    `json:"album"`
	Filename  string    `json:"filename"`
	Format    string    `json:"format"`
	Size      int64     `json:"size"`
	ModTime   time.Time `json:"mod_time"`
	HasCover  bool      `json:"has_cover"`
	CoverMIME string    `json:"-"`
	CoverData []byte    `json:"-"`
}

type Playlist struct {
	ID         int64     `json:"id"`
	Name       string    `json:"name"`
	TrackCount int       `json:"track_count"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	if path != ":memory:" {
		parent := filepath.Dir(path)
		if err := os.MkdirAll(parent, 0o755); err != nil {
			return nil, fmt.Errorf("create database directory: %w", err)
		}
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	for _, statement := range []string{
		"PRAGMA foreign_keys = ON",
		"PRAGMA busy_timeout = 5000",
		"PRAGMA journal_mode = WAL",
	} {
		if _, err := db.Exec(statement); err != nil {
			db.Close()
			return nil, fmt.Errorf("configure sqlite: %w", err)
		}
	}

	store := &Store{db: db}
	if err := store.migrate(context.Background()); err != nil {
		db.Close()
		return nil, err
	}
	return store, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate(ctx context.Context) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS tracks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			path TEXT NOT NULL UNIQUE,
			title TEXT NOT NULL DEFAULT '',
			artist TEXT NOT NULL DEFAULT '',
			album TEXT NOT NULL DEFAULT '',
			filename TEXT NOT NULL,
			format TEXT NOT NULL,
			size INTEGER NOT NULL,
			mod_time INTEGER NOT NULL,
			cover_mime TEXT NOT NULL DEFAULT '',
			cover_data BLOB,
			last_seen INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_tracks_search
			ON tracks (artist, album, title)`,
		`CREATE TABLE IF NOT EXISTS playlists (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS playlist_tracks (
			playlist_id INTEGER NOT NULL REFERENCES playlists(id) ON DELETE CASCADE,
			track_id INTEGER NOT NULL REFERENCES tracks(id) ON DELETE CASCADE,
			position INTEGER NOT NULL,
			added_at INTEGER NOT NULL,
			PRIMARY KEY (playlist_id, track_id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_playlist_tracks_order
			ON playlist_tracks (playlist_id, position)`,
		`CREATE TABLE IF NOT EXISTS app_settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL,
			updated_at INTEGER NOT NULL
		)`,
	}
	for _, statement := range statements {
		if _, err := s.db.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("migrate database: %w", err)
		}
	}
	return nil
}

const trackColumns = `id, path, title, artist, album, filename, format, size, mod_time,
	cover_mime, CASE WHEN cover_data IS NOT NULL AND length(cover_data) > 0 THEN 1 ELSE 0 END`

type rowScanner interface {
	Scan(dest ...interface{}) error
}

func scanTrack(row rowScanner) (Track, error) {
	var track Track
	var modTime int64
	var hasCover int
	if err := row.Scan(
		&track.ID,
		&track.Path,
		&track.Title,
		&track.Artist,
		&track.Album,
		&track.Filename,
		&track.Format,
		&track.Size,
		&modTime,
		&track.CoverMIME,
		&hasCover,
	); err != nil {
		return Track{}, err
	}
	track.ModTime = time.Unix(0, modTime).UTC()
	track.HasCover = hasCover == 1
	return track, nil
}

func (s *Store) GetTrack(ctx context.Context, id int64) (Track, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+trackColumns+` FROM tracks WHERE id = ?`, id)
	return scanTrack(row)
}

func (s *Store) GetTrackByPath(ctx context.Context, path string) (Track, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+trackColumns+` FROM tracks WHERE path = ?`, path)
	return scanTrack(row)
}

func (s *Store) ListTracks(ctx context.Context, search string, limit, offset int) ([]Track, int64, error) {
	where := ""
	args := make([]interface{}, 0, 4)
	if search = strings.TrimSpace(search); search != "" {
		like := "%" + escapeLike(search) + "%"
		where = ` WHERE (title LIKE ? ESCAPE '\' OR artist LIKE ? ESCAPE '\'
			OR album LIKE ? ESCAPE '\' OR filename LIKE ? ESCAPE '\')`
		args = append(args, like, like, like, like)
	}

	var total int64
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM tracks`+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count tracks: %w", err)
	}

	query := `SELECT ` + trackColumns + ` FROM tracks` + where + `
		ORDER BY artist COLLATE NOCASE, album COLLATE NOCASE, title COLLATE NOCASE, id
		LIMIT ? OFFSET ?`
	queryArgs := append(append([]interface{}{}, args...), limit, offset)
	rows, err := s.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list tracks: %w", err)
	}
	defer rows.Close()

	tracks := make([]Track, 0)
	for rows.Next() {
		track, err := scanTrack(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan track: %w", err)
		}
		tracks = append(tracks, track)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate tracks: %w", err)
	}
	return tracks, total, nil
}

func escapeLike(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `%`, `\%`)
	value = strings.ReplaceAll(value, `_`, `\_`)
	return value
}

func (s *Store) GetCover(ctx context.Context, id int64) (string, []byte, error) {
	var mimeType string
	var data []byte
	err := s.db.QueryRowContext(ctx,
		`SELECT cover_mime, cover_data FROM tracks WHERE id = ?`, id,
	).Scan(&mimeType, &data)
	if err != nil {
		return "", nil, err
	}
	if len(data) == 0 {
		return "", nil, sql.ErrNoRows
	}
	return mimeType, data, nil
}

func (s *Store) Begin(ctx context.Context) (*sql.Tx, error) {
	return s.db.BeginTx(ctx, nil)
}

func (s *Store) UpsertTrack(ctx context.Context, tx *sql.Tx, track Track, seen int64) error {
	now := time.Now().UTC().UnixNano()
	_, err := tx.ExecContext(ctx, `
		INSERT INTO tracks (
			path, title, artist, album, filename, format, size, mod_time,
			cover_mime, cover_data, last_seen, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(path) DO UPDATE SET
			title = excluded.title,
			artist = excluded.artist,
			album = excluded.album,
			filename = excluded.filename,
			format = excluded.format,
			size = excluded.size,
			mod_time = excluded.mod_time,
			cover_mime = excluded.cover_mime,
			cover_data = excluded.cover_data,
			last_seen = excluded.last_seen,
			updated_at = excluded.updated_at`,
		track.Path,
		track.Title,
		track.Artist,
		track.Album,
		track.Filename,
		track.Format,
		track.Size,
		track.ModTime.UnixNano(),
		track.CoverMIME,
		track.CoverData,
		seen,
		now,
		now,
	)
	if err != nil {
		return fmt.Errorf("upsert track %q: %w", track.Path, err)
	}
	return nil
}

func (s *Store) DeleteStaleTracks(ctx context.Context, tx *sql.Tx, seen int64) (int64, error) {
	result, err := tx.ExecContext(ctx, `DELETE FROM tracks WHERE last_seen < ?`, seen)
	if err != nil {
		return 0, fmt.Errorf("delete stale tracks: %w", err)
	}
	removed, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("count stale tracks: %w", err)
	}
	return removed, nil
}

func (s *Store) ListPlaylists(ctx context.Context) ([]Playlist, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT p.id, p.name, p.created_at, p.updated_at, COUNT(pt.track_id)
		FROM playlists p
		LEFT JOIN playlist_tracks pt ON pt.playlist_id = p.id
		GROUP BY p.id
		ORDER BY p.name COLLATE NOCASE, p.id`)
	if err != nil {
		return nil, fmt.Errorf("list playlists: %w", err)
	}
	defer rows.Close()

	playlists := make([]Playlist, 0)
	for rows.Next() {
		playlist, err := scanPlaylist(rows)
		if err != nil {
			return nil, err
		}
		playlists = append(playlists, playlist)
	}
	return playlists, rows.Err()
}

func scanPlaylist(row rowScanner) (Playlist, error) {
	var playlist Playlist
	var createdAt, updatedAt int64
	if err := row.Scan(&playlist.ID, &playlist.Name, &createdAt, &updatedAt, &playlist.TrackCount); err != nil {
		return Playlist{}, fmt.Errorf("scan playlist: %w", err)
	}
	playlist.CreatedAt = time.Unix(0, createdAt).UTC()
	playlist.UpdatedAt = time.Unix(0, updatedAt).UTC()
	return playlist, nil
}

func (s *Store) CreatePlaylist(ctx context.Context, name string) (Playlist, error) {
	name = strings.TrimSpace(name)
	now := time.Now().UTC().UnixNano()
	result, err := s.db.ExecContext(ctx,
		`INSERT INTO playlists (name, created_at, updated_at) VALUES (?, ?, ?)`, name, now, now,
	)
	if err != nil {
		return Playlist{}, fmt.Errorf("create playlist: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return Playlist{}, fmt.Errorf("get playlist id: %w", err)
	}
	return Playlist{
		ID:        id,
		Name:      name,
		CreatedAt: time.Unix(0, now).UTC(),
		UpdatedAt: time.Unix(0, now).UTC(),
	}, nil
}

func (s *Store) GetPlaylist(ctx context.Context, id int64) (Playlist, []Track, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT p.id, p.name, p.created_at, p.updated_at, COUNT(pt.track_id)
		FROM playlists p
		LEFT JOIN playlist_tracks pt ON pt.playlist_id = p.id
		WHERE p.id = ?
		GROUP BY p.id`, id)
	playlist, err := scanPlaylist(row)
	if err != nil {
		return Playlist{}, nil, err
	}

	rows, err := s.db.QueryContext(ctx, `SELECT `+trackColumns+`
		FROM tracks t
		INNER JOIN playlist_tracks pt ON pt.track_id = t.id
		WHERE pt.playlist_id = ?
		ORDER BY pt.position, pt.added_at, t.id`, id)
	if err != nil {
		return Playlist{}, nil, fmt.Errorf("list playlist tracks: %w", err)
	}
	defer rows.Close()

	tracks := make([]Track, 0)
	for rows.Next() {
		track, err := scanTrack(rows)
		if err != nil {
			return Playlist{}, nil, err
		}
		tracks = append(tracks, track)
	}
	if err := rows.Err(); err != nil {
		return Playlist{}, nil, err
	}
	return playlist, tracks, nil
}

func (s *Store) AddPlaylistTrack(ctx context.Context, playlistID, trackID int64) error {
	var exists int
	if err := s.db.QueryRowContext(ctx, `SELECT 1 FROM playlists WHERE id = ?`, playlistID).Scan(&exists); err != nil {
		return err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT 1 FROM tracks WHERE id = ?`, trackID).Scan(&exists); err != nil {
		return err
	}

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO playlist_tracks (playlist_id, track_id, position, added_at)
		SELECT ?, ?, COALESCE(MAX(position) + 1, 0), ?
		FROM playlist_tracks WHERE playlist_id = ?
		ON CONFLICT(playlist_id, track_id) DO NOTHING`, playlistID, trackID, time.Now().UTC().UnixNano(), playlistID)
	if err != nil {
		return fmt.Errorf("add playlist track: %w", err)
	}
	return nil
}

func (s *Store) RemovePlaylistTrack(ctx context.Context, playlistID, trackID int64) error {
	result, err := s.db.ExecContext(ctx,
		`DELETE FROM playlist_tracks WHERE playlist_id = ? AND track_id = ?`, playlistID, trackID,
	)
	if err != nil {
		return fmt.Errorf("remove playlist track: %w", err)
	}
	removed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if removed == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *Store) DeletePlaylist(ctx context.Context, id int64) error {
	result, err := s.db.ExecContext(ctx, `DELETE FROM playlists WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete playlist: %w", err)
	}
	removed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if removed == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *Store) GetSetting(ctx context.Context, key string) (string, error) {
	var value string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM app_settings WHERE key = ?`, key).Scan(&value)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("get setting %q: %w", key, err)
	}
	return value, nil
}

func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO app_settings (key, value, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		key, value, time.Now().UTC().UnixNano(),
	)
	if err != nil {
		return fmt.Errorf("set setting %q: %w", key, err)
	}
	return nil
}
