package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func (a *App) startMediaProxy() error {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	server := &http.Server{Handler: http.HandlerFunc(a.handleMedia)}
	a.proxyMu.Lock()
	a.proxyServer = server
	a.proxyBase = "http://" + listener.Addr().String()
	a.proxyMu.Unlock()
	go func() {
		if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
			fmt.Printf("media proxy: %v\n", err)
		}
	}()
	return nil
}

func (a *App) mediaURL(kind string, trackID int64) string {
	a.proxyMu.RLock()
	base := a.proxyBase
	a.proxyMu.RUnlock()
	if base == "" {
		return ""
	}
	return fmt.Sprintf("%s/%s/%d", base, kind, trackID)
}

func (a *App) handleMedia(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Cross-Origin-Resource-Policy", "cross-origin")
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Headers", "Range, Accept")
		w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 2 {
		http.NotFound(w, r)
		return
	}
	trackID, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || trackID < 1 {
		http.NotFound(w, r)
		return
	}
	switch parts[0] {
	case "cache":
		a.serveCachedTrack(w, r, trackID)
	case "stream", "cover":
		a.proxyRemoteMedia(w, r, trackID, parts[0])
	default:
		http.NotFound(w, r)
	}
}

func (a *App) proxyRemoteMedia(w http.ResponseWriter, r *http.Request, trackID int64, kind string) {
	settings := a.settingsSnapshot()
	baseURL, err := normalizeServerURL(settings.ServerURL)
	if err != nil || settings.Token == "" {
		http.Error(w, "server is not configured", http.StatusServiceUnavailable)
		return
	}
	endpoint := fmt.Sprintf("%s/api/tracks/%d/%s", baseURL, trackID, kind)
	request, err := http.NewRequestWithContext(r.Context(), r.Method, endpoint, nil)
	if err != nil {
		http.Error(w, "invalid media request", http.StatusBadRequest)
		return
	}
	request.Header.Set("Authorization", "Bearer "+settings.Token)
	for _, header := range []string{"Accept", "Range", "If-Range", "If-Modified-Since", "If-None-Match"} {
		request.Header.Set(header, r.Header.Get(header))
	}
	response, err := a.httpClient().Do(request)
	if err != nil {
		http.Error(w, "remote media unavailable", http.StatusBadGateway)
		return
	}
	defer response.Body.Close()
	for _, header := range []string{
		"Accept-Ranges", "Cache-Control", "Content-Disposition", "Content-Length",
		"Content-Range", "Content-Type", "ETag", "Last-Modified",
	} {
		if value := response.Header.Get(header); value != "" {
			w.Header().Set(header, value)
		}
	}
	w.WriteHeader(response.StatusCode)
	if r.Method != http.MethodHead {
		_, _ = io.Copy(w, response.Body)
	}
}

func (a *App) serveCachedTrack(w http.ResponseWriter, r *http.Request, trackID int64) {
	path, ok := a.findCachedTrack(trackID)
	if !ok {
		http.NotFound(w, r)
		return
	}
	file, err := os.Open(path)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	contentType := "application/octet-stream"
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mp3":
		contentType = "audio/mpeg"
	case ".flac":
		contentType = "audio/flac"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", "inline")
	http.ServeContent(w, r, info.Name(), info.ModTime(), file)
}

func (a *App) downloadDirectory() (string, error) {
	if a.downloadDir != "" {
		return a.downloadDir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Music", "ServLab"), nil
}

func (a *App) findCachedTrack(trackID int64) (string, bool) {
	directory, err := a.downloadDirectory()
	if err != nil {
		return "", false
	}
	entries, err := os.ReadDir(directory)
	if err != nil {
		return "", false
	}
	prefix := "track-" + strconv.FormatInt(trackID, 10) + "-"
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasPrefix(entry.Name(), prefix) {
			continue
		}
		extension := strings.ToLower(filepath.Ext(entry.Name()))
		if extension != ".mp3" && extension != ".flac" {
			continue
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			continue
		}
		return filepath.Join(directory, entry.Name()), true
	}
	return "", false
}

func contentExtension(contentType string) string {
	switch strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0])) {
	case "audio/mpeg", "audio/mp3":
		return ".mp3"
	case "audio/flac", "audio/x-flac":
		return ".flac"
	default:
		return ""
	}
}
