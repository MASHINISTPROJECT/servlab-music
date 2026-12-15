package main

import (
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
)

func (a *App) DownloadTrack(trackID int64) (DownloadResult, error) {
	if trackID < 1 {
		return DownloadResult{}, fmt.Errorf("некорректный ID трека")
	}
	if path, ok := a.findCachedTrack(trackID); ok {
		return DownloadResult{
			Path:      path,
			StreamURL: a.mediaURL("cache", trackID),
			IsCached:  true,
			Message:   "Трек уже скачан",
		}, nil
	}
	settings := a.settingsSnapshot()
	baseURL, err := normalizeServerURL(settings.ServerURL)
	if err != nil {
		return DownloadResult{}, err
	}
	if settings.Token == "" {
		return DownloadResult{}, fmt.Errorf("сначала сохраните API-токен")
	}
	ctx, cancel := context.WithTimeout(a.appContext(), 2*time.Hour)
	defer cancel()
	endpoint := fmt.Sprintf("%s/api/tracks/%d/download", baseURL, trackID)
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, nil)
	if err != nil {
		return DownloadResult{}, err
	}
	request.Header.Set("Authorization", "Bearer "+settings.Token)
	request.Header.Set("Accept", "audio/*")
	response, err := a.httpClient().Do(request)
	if err != nil {
		return DownloadResult{}, fmt.Errorf("скачать трек: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 32*1024))
		return DownloadResult{}, fmt.Errorf("сервер ответил %s", response.Status)
	}

	filename := downloadFilename(response.Header.Get("Content-Disposition"), trackID, response.Header.Get("Content-Type"))
	directory, err := a.downloadDirectory()
	if err != nil {
		return DownloadResult{}, fmt.Errorf("определить каталог музыки: %w", err)
	}
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return DownloadResult{}, fmt.Errorf("создать каталог музыки: %w", err)
	}
	destination := filepath.Join(directory, "track-"+strconv.FormatInt(trackID, 10)+"-"+filename)
	temporary, err := os.CreateTemp(directory, ".servlab-download-*")
	if err != nil {
		return DownloadResult{}, fmt.Errorf("создать временный файл: %w", err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if _, err := io.Copy(temporary, response.Body); err != nil {
		temporary.Close()
		return DownloadResult{}, fmt.Errorf("записать файл: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return DownloadResult{}, fmt.Errorf("сохранить файл: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return DownloadResult{}, fmt.Errorf("закрыть файл: %w", err)
	}
	if info, err := os.Stat(destination); err == nil && info.Size() > 0 {
		return DownloadResult{
			Path:      destination,
			StreamURL: a.mediaURL("cache", trackID),
			IsCached:  true,
			Message:   "Трек уже скачан",
		}, nil
	}
	if err := os.Rename(temporaryPath, destination); err != nil {
		return DownloadResult{}, fmt.Errorf("поместить файл в музыкальную библиотеку: %w", err)
	}
	return DownloadResult{
		Path:      destination,
		StreamURL: a.mediaURL("cache", trackID),
		IsCached:  true,
		Message:   "Трек скачан и будет играть локально",
	}, nil
}

func downloadFilename(disposition string, trackID int64, contentType string) string {
	filename := ""
	if disposition != "" {
		_, parameters, err := mime.ParseMediaType(disposition)
		if err == nil {
			filename = parameters["filename"]
		}
	}
	filename = sanitizeFilename(filename)
	if filename == "" {
		filename = "track-" + strconv.FormatInt(trackID, 10)
	}
	if filepath.Ext(filename) == "" {
		filename += contentExtension(contentType)
	}
	if filepath.Ext(filename) == "" {
		filename += ".audio"
	}
	return filename
}

func sanitizeFilename(value string) string {
	value = strings.ReplaceAll(value, "\\", "/")
	value = filepath.Base(value)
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
	if value == "." || value == ".." {
		return ""
	}
	return value
}
