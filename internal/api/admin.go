package api

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/MASHINISTPROJECT/servlab-music-server/internal/store"
)

const (
	defaultClientName = "ServLab Music"
	maxUploadSize     = 512 << 20
)

type adminSettingsResponse struct {
	ClientName string `json:"client_name"`
}

func (s *Server) getAdminSettings(w http.ResponseWriter, r *http.Request) {
	name, err := s.store.GetSetting(r.Context(), "client_name")
	if err != nil {
		log.Printf("get client name: %v", err)
		writeError(w, http.StatusInternalServerError, "could not read client settings")
		return
	}
	if strings.TrimSpace(name) == "" {
		name = defaultClientName
	}
	writeJSON(w, http.StatusOK, adminSettingsResponse{ClientName: name})
}

func (s *Server) updateAdminSettings(w http.ResponseWriter, r *http.Request) {
	var request adminSettingsResponse
	if err := decodeJSON(w, r, &request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	request.ClientName = strings.TrimSpace(request.ClientName)
	if request.ClientName == "" || utf8.RuneCountInString(request.ClientName) > 80 {
		writeError(w, http.StatusBadRequest, "client_name must contain between 1 and 80 characters")
		return
	}
	if err := s.store.SetSetting(r.Context(), "client_name", request.ClientName); err != nil {
		log.Printf("set client name: %v", err)
		writeError(w, http.StatusInternalServerError, "could not save client settings")
		return
	}
	writeJSON(w, http.StatusOK, request)
}

type uploadTrackResponse struct {
	Track   store.Track `json:"track"`
	Warning string      `json:"warning,omitempty"`
	Message string      `json:"message"`
}

func (s *Server) uploadTrack(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	if err := r.ParseMultipartForm(16 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "invalid multipart form or file exceeds 512 MiB")
		return
	}
	source, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "file field is required")
		return
	}
	defer source.Close()

	filename := safeUploadFilename(header.Filename)
	extension := strings.ToLower(filepath.Ext(filename))
	if extension != ".mp3" && extension != ".flac" {
		writeError(w, http.StatusBadRequest, "only MP3 and FLAC files are supported")
		return
	}
	root, err := filepath.Abs(s.musicRoot)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not resolve music directory")
		return
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		writeError(w, http.StatusInternalServerError, "could not create music directory")
		return
	}

	temporary, err := os.CreateTemp(root, ".servlab-upload-*.part")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create temporary upload")
		return
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	written, copyErr := io.Copy(temporary, source)
	if copyErr != nil {
		temporary.Close()
		writeError(w, http.StatusBadRequest, "could not read uploaded file")
		return
	}
	if written == 0 {
		temporary.Close()
		writeError(w, http.StatusBadRequest, "uploaded file is empty")
		return
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		writeError(w, http.StatusInternalServerError, "could not save uploaded file")
		return
	}
	if err := temporary.Close(); err != nil {
		writeError(w, http.StatusInternalServerError, "could not close uploaded file")
		return
	}

	destination := filepath.Join(root, filename)
	if _, err := os.Stat(destination); err == nil {
		base := strings.TrimSuffix(filename, filepath.Ext(filename))
		destination = filepath.Join(root, fmt.Sprintf("%s-%d%s", base, time.Now().UTC().UnixNano(), extension))
	}
	if err := os.Rename(temporaryPath, destination); err != nil {
		writeError(w, http.StatusInternalServerError, "could not move upload into music directory")
		return
	}

	track, warning, err := s.scanner.ScanFile(r.Context(), destination)
	if err != nil {
		log.Printf("index uploaded track: %v", err)
		writeError(w, http.StatusInternalServerError, "file was saved but could not be indexed")
		return
	}
	writeJSON(w, http.StatusCreated, uploadTrackResponse{
		Track:   track,
		Warning: warning,
		Message: "Трек загружен и добавлен в библиотеку",
	})
}

func safeUploadFilename(value string) string {
	value = filepath.Base(strings.ReplaceAll(value, "\\", "/"))
	value = strings.TrimSpace(value)
	var builder strings.Builder
	for _, character := range value {
		if unicode.IsControl(character) || strings.ContainsRune(`<>:"/\\|?*`, character) {
			builder.WriteRune('_')
			continue
		}
		builder.WriteRune(character)
	}
	value = strings.Trim(strings.TrimSpace(builder.String()), ".")
	if value == "" || value == "." || value == ".." {
		return "upload.audio"
	}
	return value
}
