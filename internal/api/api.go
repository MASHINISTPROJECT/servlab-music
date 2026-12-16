package api

import (
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/MASHINISTPROJECT/servlab-music-server/internal/config"
	"github.com/MASHINISTPROJECT/servlab-music-server/internal/scanner"
	"github.com/MASHINISTPROJECT/servlab-music-server/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Server struct {
	store     *store.Store
	scanner   *scanner.Scanner
	musicRoot string
	token     string
}

func NewHandler(musicStore *store.Store, musicScanner *scanner.Scanner, cfg config.Config) http.Handler {
	server := &Server{
		store:     musicStore,
		scanner:   musicScanner,
		musicRoot: cfg.MusicPath,
		token:     cfg.Token,
	}

	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)

	router.Route("/api", func(router chi.Router) {
		router.Get("/health", server.health)
		router.Group(func(router chi.Router) {
			router.Use(bearerAuth(server.token))
			router.Post("/scan", server.scan)
			router.Get("/tracks", server.listTracks)
			router.Get("/tracks/{id}", server.getTrack)
			router.Get("/tracks/{id}/stream", server.streamTrack)
			router.Head("/tracks/{id}/stream", server.streamTrack)
			router.Get("/tracks/{id}/cover", server.cover)
			router.Get("/tracks/{id}/download", server.downloadTrack)
			router.Post("/tracks/{id}/download", server.downloadTrack)
			router.Get("/playlists", server.listPlaylists)
			router.Post("/playlists", server.createPlaylist)
			router.Get("/playlists/{id}", server.getPlaylist)
			router.Delete("/playlists/{id}", server.deletePlaylist)
			router.Post("/playlists/{id}/tracks", server.addPlaylistTrack)
			router.Delete("/playlists/{id}/tracks/{trackID}", server.removePlaylistTrack)
			router.Get("/admin/settings", server.getAdminSettings)
			router.Put("/admin/settings", server.updateAdminSettings)
			router.Post("/admin/tracks/upload", server.uploadTrack)
		})
	})
	return router
}

func bearerAuth(token string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			parts := strings.SplitN(header, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") ||
				subtle.ConstantTimeCompare([]byte(strings.TrimSpace(parts[1])), []byte(token)) != 1 {
				w.Header().Set("WWW-Authenticate", `Bearer realm="servlab"`)
				writeError(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":  "ok",
		"service": "servlab-music-server",
		"time":    time.Now().UTC(),
	})
}

func (s *Server) scan(w http.ResponseWriter, r *http.Request) {
	result, err := s.scanner.Scan(r.Context())
	if err != nil {
		log.Printf("music scan: %v", err)
		writeError(w, http.StatusInternalServerError, "music scan failed")
		return
	}
	writeJSON(w, http.StatusOK, result)
}

type trackListResponse struct {
	Tracks []store.Track `json:"tracks"`
	Total  int64         `json:"total"`
	Page   int           `json:"page"`
	Limit  int           `json:"limit"`
	Offset int           `json:"offset"`
	Pages  int64         `json:"pages"`
}

func (s *Server) listTracks(w http.ResponseWriter, r *http.Request) {
	limit, offset, page, err := readPagination(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	tracks, total, err := s.store.ListTracks(r.Context(), r.URL.Query().Get("q"), limit, offset)
	if err != nil {
		log.Printf("list tracks: %v", err)
		writeError(w, http.StatusInternalServerError, "could not list tracks")
		return
	}
	pages := int64(0)
	if total > 0 {
		pages = (total + int64(limit) - 1) / int64(limit)
	}
	writeJSON(w, http.StatusOK, trackListResponse{
		Tracks: tracks,
		Total:  total,
		Page:   page,
		Limit:  limit,
		Offset: offset,
		Pages:  pages,
	})
}

func readPagination(r *http.Request) (limit, offset, page int, err error) {
	limit = 50
	page = 1
	query := r.URL.Query()
	if raw := query.Get("limit"); raw != "" {
		limit, err = strconv.Atoi(raw)
		if err != nil || limit < 1 {
			return 0, 0, 0, fmt.Errorf("limit must be a positive integer")
		}
		if limit > 100 {
			limit = 100
		}
	}
	if raw := query.Get("offset"); raw != "" {
		offset, err = strconv.Atoi(raw)
		if err != nil || offset < 0 {
			return 0, 0, 0, fmt.Errorf("offset must be a non-negative integer")
		}
		page = offset/limit + 1
		return limit, offset, page, nil
	}
	if raw := query.Get("page"); raw != "" {
		page, err = strconv.Atoi(raw)
		if err != nil || page < 1 {
			return 0, 0, 0, fmt.Errorf("page must be a positive integer")
		}
	}
	if page > 1000000000 {
		return 0, 0, 0, fmt.Errorf("page is too large")
	}
	offset = (page - 1) * limit
	return limit, offset, page, nil
}

func (s *Server) getTrack(w http.ResponseWriter, r *http.Request) {
	track, ok := s.trackFromRequest(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, track)
}

func (s *Server) trackFromRequest(w http.ResponseWriter, r *http.Request) (store.Track, bool) {
	id, err := requestID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return store.Track{}, false
	}
	track, err := s.store.GetTrack(r.Context(), id)
	if err != nil {
		s.writeStoreError(w, "track", err)
		return store.Track{}, false
	}
	return track, true
}

func (s *Server) streamTrack(w http.ResponseWriter, r *http.Request) {
	s.serveTrack(w, r, false)
}

func (s *Server) downloadTrack(w http.ResponseWriter, r *http.Request) {
	s.serveTrack(w, r, true)
}

func (s *Server) serveTrack(w http.ResponseWriter, r *http.Request, attachment bool) {
	track, ok := s.trackFromRequest(w, r)
	if !ok {
		return
	}
	path, err := s.resolveTrackPath(track.Path)
	if err != nil {
		writeError(w, http.StatusNotFound, "audio file not found")
		return
	}
	file, err := os.Open(path)
	if err != nil {
		writeError(w, http.StatusNotFound, "audio file not found")
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		writeError(w, http.StatusNotFound, "audio file not found")
		return
	}

	contentType := "application/octet-stream"
	switch strings.ToLower(track.Format) {
	case "mp3":
		contentType = "audio/mpeg"
	case "flac":
		contentType = "audio/flac"
	}
	disposition := "inline"
	if attachment {
		disposition = "attachment"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{
		"filename": track.Filename,
	}))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, track.Filename, info.ModTime(), file)
}

func (s *Server) resolveTrackPath(trackPath string) (string, error) {
	root, err := filepath.Abs(s.musicRoot)
	if err != nil {
		return "", err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	path, err := filepath.EvalSymlinks(trackPath)
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return "", err
	}
	if relative == ".." || strings.HasPrefix(relative, ".."+string(os.PathSeparator)) || filepath.IsAbs(relative) {
		return "", fmt.Errorf("track is outside music directory")
	}
	return path, nil
}

func (s *Server) cover(w http.ResponseWriter, r *http.Request) {
	id, err := requestID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	mimeType, data, err := s.store.GetCover(r.Context(), id)
	if err != nil {
		s.writeStoreError(w, "cover", err)
		return
	}
	if parsed, _, parseErr := mime.ParseMediaType(mimeType); parseErr == nil {
		mimeType = parsed
	} else {
		mimeType = http.DetectContentType(data)
	}
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (s *Server) listPlaylists(w http.ResponseWriter, r *http.Request) {
	playlists, err := s.store.ListPlaylists(r.Context())
	if err != nil {
		log.Printf("list playlists: %v", err)
		writeError(w, http.StatusInternalServerError, "could not list playlists")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"playlists": playlists})
}

type createPlaylistRequest struct {
	Name string `json:"name"`
}

func (s *Server) createPlaylist(w http.ResponseWriter, r *http.Request) {
	var request createPlaylistRequest
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	request.Name = strings.TrimSpace(request.Name)
	if request.Name == "" || len(request.Name) > 200 {
		writeError(w, http.StatusBadRequest, "name must contain between 1 and 200 bytes")
		return
	}
	playlist, err := s.store.CreatePlaylist(r.Context(), request.Name)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			writeError(w, http.StatusConflict, "playlist name already exists")
			return
		}
		log.Printf("create playlist: %v", err)
		writeError(w, http.StatusInternalServerError, "could not create playlist")
		return
	}
	writeJSON(w, http.StatusCreated, playlist)
}

type playlistResponse struct {
	Playlist store.Playlist `json:"playlist"`
	Tracks   []store.Track  `json:"tracks"`
}

func (s *Server) getPlaylist(w http.ResponseWriter, r *http.Request) {
	id, err := requestID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	playlist, tracks, err := s.store.GetPlaylist(r.Context(), id)
	if err != nil {
		s.writeStoreError(w, "playlist", err)
		return
	}
	writeJSON(w, http.StatusOK, playlistResponse{Playlist: playlist, Tracks: tracks})
}

func (s *Server) deletePlaylist(w http.ResponseWriter, r *http.Request) {
	id, err := requestID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.DeletePlaylist(r.Context(), id); err != nil {
		s.writeStoreError(w, "playlist", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type addPlaylistTrackRequest struct {
	TrackID int64 `json:"track_id"`
}

func (s *Server) addPlaylistTrack(w http.ResponseWriter, r *http.Request) {
	playlistID, err := requestID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	var request addPlaylistTrackRequest
	if err := decodeJSON(w, r, &request); err != nil || request.TrackID < 1 {
		writeError(w, http.StatusBadRequest, "track_id must be a positive integer")
		return
	}
	if err := s.store.AddPlaylistTrack(r.Context(), playlistID, request.TrackID); err != nil {
		s.writeStoreError(w, "playlist or track", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) removePlaylistTrack(w http.ResponseWriter, r *http.Request) {
	playlistID, err := requestID(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	trackID, err := requestID(r, "trackID")
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.RemovePlaylistTrack(r.Context(), playlistID, trackID); err != nil {
		s.writeStoreError(w, "playlist track", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func requestID(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, name), 10, 64)
	if err != nil || id < 1 {
		return 0, fmt.Errorf("%s must be a positive integer", name)
	}
	return id, nil
}

func (s *Server) writeStoreError(w http.ResponseWriter, resource string, err error) {
	if errors.Is(err, sql.ErrNoRows) {
		writeError(w, http.StatusNotFound, resource+" not found")
		return
	}
	log.Printf("%s: %v", resource, err)
	writeError(w, http.StatusInternalServerError, "internal server error")
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination interface{}) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(destination)
}

func writeJSON(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
