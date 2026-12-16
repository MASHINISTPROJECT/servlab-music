package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Settings struct {
	ServerURL string `json:"server_url"`
	Token     string `json:"token"`
}

type ConnectionResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type Track struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Artist    string    `json:"artist"`
	Album     string    `json:"album"`
	Filename  string    `json:"filename"`
	Format    string    `json:"format"`
	Size      int64     `json:"size"`
	ModTime   time.Time `json:"mod_time"`
	HasCover  bool      `json:"has_cover"`
	StreamURL string    `json:"stream_url"`
	CoverURL  string    `json:"cover_url"`
	IsCached  bool      `json:"is_cached"`
	LocalPath string    `json:"local_path,omitempty"`
}

type TrackList struct {
	Tracks []Track `json:"tracks"`
	Total  int64   `json:"total"`
	Page   int     `json:"page"`
	Limit  int     `json:"limit"`
	Offset int     `json:"offset"`
	Pages  int64   `json:"pages"`
}

type DownloadResult struct {
	Path      string `json:"path"`
	StreamURL string `json:"stream_url"`
	IsCached  bool   `json:"is_cached"`
	Message   string `json:"message"`
}

type App struct {
	ctx          context.Context
	settingsPath string
	downloadDir  string
	client       *http.Client

	settingsMu sync.RWMutex
	settings   Settings

	proxyMu     sync.RWMutex
	proxyServer *http.Server
	proxyBase   string
	desktop     bool
}

func NewApp() *App {
	settings := Settings{ServerURL: "http://localhost:8080"}
	settingsPath, err := defaultSettingsPath()
	if err == nil {
		if data, readErr := os.ReadFile(settingsPath); readErr == nil {
			_ = json.Unmarshal(data, &settings)
		}
	}
	return &App{
		settings:     settings,
		settingsPath: settingsPath,
		client:       &http.Client{},
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.desktop = true
	if err := a.startMediaProxy(); err != nil {
		fmt.Printf("media proxy: %v\n", err)
	}
}

func (a *App) shutdown(ctx context.Context) {
	a.proxyMu.RLock()
	server := a.proxyServer
	a.proxyMu.RUnlock()
	if server != nil {
		_ = server.Shutdown(ctx)
	}
	if a.client != nil {
		a.client.CloseIdleConnections()
	}
}

func (a *App) GetSettings() Settings {
	return a.settingsSnapshot()
}

func (a *App) CheckConnection(serverURL, token string) ConnectionResult {
	baseURL, err := normalizeServerURL(serverURL)
	if err != nil {
		return ConnectionResult{Message: err.Error()}
	}
	if strings.TrimSpace(token) == "" {
		return ConnectionResult{Message: "Введите API-токен"}
	}
	ctx, cancel := context.WithTimeout(a.appContext(), 10*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/health", nil)
	if err != nil {
		return ConnectionResult{Message: "Не удалось создать запрос"}
	}
	request.Header.Set("Authorization", "Bearer "+strings.TrimSpace(token))
	request.Header.Set("Accept", "application/json")
	response, err := a.httpClient().Do(request)
	if err != nil {
		return ConnectionResult{Message: "Сервер недоступен: " + err.Error()}
	}
	defer response.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, 32*1024))
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return ConnectionResult{Message: fmt.Sprintf("Сервер ответил %s", response.Status)}
	}
	return ConnectionResult{Success: true, Message: "Соединение установлено"}
}

func (a *App) SaveSettings(serverURL, token string) error {
	baseURL, err := normalizeServerURL(serverURL)
	if err != nil {
		return err
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return fmt.Errorf("API-токен не может быть пустым")
	}
	if a.settingsPath == "" {
		return fmt.Errorf("не удалось определить каталог настроек")
	}
	settings := Settings{ServerURL: baseURL, Token: token}
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(a.settingsPath), 0o700); err != nil {
		return fmt.Errorf("создать каталог настроек: %w", err)
	}
	if err := os.WriteFile(a.settingsPath, data, 0o600); err != nil {
		return fmt.Errorf("сохранить настройки: %w", err)
	}
	a.settingsMu.Lock()
	a.settings = settings
	a.settingsMu.Unlock()
	return nil
}

func (a *App) GetTracks(page, limit int, search string) (TrackList, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}
	settings := a.settingsSnapshot()
	baseURL, err := normalizeServerURL(settings.ServerURL)
	if err != nil {
		return TrackList{}, err
	}
	if settings.Token == "" {
		return TrackList{}, fmt.Errorf("сначала сохраните API-токен в настройках")
	}
	query := url.Values{}
	query.Set("page", strconv.Itoa(page))
	query.Set("limit", strconv.Itoa(limit))
	if search = strings.TrimSpace(search); search != "" {
		query.Set("q", search)
	}
	ctx, cancel := context.WithTimeout(a.appContext(), 20*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/tracks?"+query.Encode(), nil)
	if err != nil {
		return TrackList{}, err
	}
	request.Header.Set("Authorization", "Bearer "+settings.Token)
	request.Header.Set("Accept", "application/json")
	response, err := a.httpClient().Do(request)
	if err != nil {
		return TrackList{}, fmt.Errorf("получить треки: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return TrackList{}, fmt.Errorf("сервер ответил %s", response.Status)
	}
	var list TrackList
	if err := json.NewDecoder(io.LimitReader(response.Body, 32*1024*1024)).Decode(&list); err != nil {
		return TrackList{}, fmt.Errorf("разобрать ответ сервера: %w", err)
	}
	if list.Tracks == nil {
		list.Tracks = make([]Track, 0)
	}
	a.decorateTracks(list.Tracks)
	return list, nil
}

func (a *App) decorateTracks(tracks []Track) {
	for index := range tracks {
		track := &tracks[index]
		track.StreamURL = a.mediaURL("stream", track.ID)
		if track.HasCover {
			track.CoverURL = a.mediaURL("cover", track.ID)
		}
		if cachedPath, ok := a.findCachedTrack(track.ID); ok {
			track.IsCached = true
			track.LocalPath = cachedPath
			track.StreamURL = a.mediaURL("cache", track.ID)
		}
	}
}

func (a *App) GetDownloadDirectory() string {
	directory, err := a.downloadDirectory()
	if err != nil {
		return ""
	}
	return directory
}

func (a *App) settingsSnapshot() Settings {
	a.settingsMu.RLock()
	defer a.settingsMu.RUnlock()
	return a.settings
}

func (a *App) appContext() context.Context {
	if a.ctx != nil {
		return a.ctx
	}
	return context.Background()
}

func (a *App) httpClient() *http.Client {
	if a.client == nil {
		return http.DefaultClient
	}
	return a.client
}

func defaultSettingsPath() (string, error) {
	directory, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(directory, "ServLab", "settings.json"), nil
}

func normalizeServerURL(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("введите URL сервера")
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return "", fmt.Errorf("URL должен начинаться с http:// или https://")
	}
	if parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", fmt.Errorf("URL не должен содержать учётные данные, query или fragment")
	}
	return strings.TrimRight(parsed.String(), "/"), nil
}
