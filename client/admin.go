package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type AdminSettings struct {
	ClientName string `json:"client_name"`
}

type UploadResult struct {
	Track     Track  `json:"track"`
	Warning   string `json:"warning,omitempty"`
	Message   string `json:"message"`
	Cancelled bool   `json:"cancelled"`
}

func (a *App) GetAdminSettings() (AdminSettings, error) {
	ctx, cancel := context.WithTimeout(a.appContext(), 20*time.Second)
	defer cancel()
	request, err := a.newAPIRequest(ctx, http.MethodGet, "/api/admin/settings", nil, "")
	if err != nil {
		return AdminSettings{}, err
	}
	response, err := a.httpClient().Do(request)
	if err != nil {
		return AdminSettings{}, fmt.Errorf("получить настройки клиента: %w", err)
	}
	var settings AdminSettings
	if err := decodeAPIResponse(response, &settings); err != nil {
		return AdminSettings{}, err
	}
	if strings.TrimSpace(settings.ClientName) == "" {
		settings.ClientName = "ServLab Music"
	}
	a.setWindowTitle(settings.ClientName)
	return settings, nil
}

func (a *App) UpdateClientName(name string) (AdminSettings, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 80 {
		return AdminSettings{}, fmt.Errorf("название должно содержать от 1 до 80 символов")
	}
	payload, err := json.Marshal(AdminSettings{ClientName: name})
	if err != nil {
		return AdminSettings{}, err
	}
	ctx, cancel := context.WithTimeout(a.appContext(), 20*time.Second)
	defer cancel()
	request, err := a.newAPIRequest(ctx, http.MethodPut, "/api/admin/settings", bytes.NewReader(payload), "application/json")
	if err != nil {
		return AdminSettings{}, err
	}
	response, err := a.httpClient().Do(request)
	if err != nil {
		return AdminSettings{}, fmt.Errorf("сохранить название: %w", err)
	}
	var settings AdminSettings
	if err := decodeAPIResponse(response, &settings); err != nil {
		return AdminSettings{}, err
	}
	a.setWindowTitle(settings.ClientName)
	return settings, nil
}

func (a *App) setWindowTitle(title string) {
	if a.desktop && a.ctx != nil {
		runtime.WindowSetTitle(a.ctx, title)
	}
}

func (a *App) UploadTrack() (UploadResult, error) {
	if a.ctx == nil {
		return UploadResult{}, fmt.Errorf("приложение ещё не готово")
	}
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Выберите MP3 или FLAC",
		Filters: []runtime.FileFilter{
			{DisplayName: "Аудио (*.mp3, *.flac)", Pattern: "*.mp3;*.flac"},
		},
	})
	if err != nil {
		return UploadResult{}, fmt.Errorf("открыть файловый диалог: %w", err)
	}
	if path == "" {
		return UploadResult{Cancelled: true}, nil
	}
	return a.uploadTrack(path)
}

func (a *App) uploadTrack(path string) (UploadResult, error) {
	extension := strings.ToLower(filepath.Ext(path))
	if extension != ".mp3" && extension != ".flac" {
		return UploadResult{}, fmt.Errorf("поддерживаются только MP3 и FLAC")
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return UploadResult{}, fmt.Errorf("не удалось прочитать выбранный файл")
	}
	if info.Size() == 0 || info.Size() > 512<<20 {
		return UploadResult{}, fmt.Errorf("размер файла должен быть от 1 байта до 512 МиБ")
	}
	file, err := os.Open(path)
	if err != nil {
		return UploadResult{}, fmt.Errorf("открыть аудиофайл: %w", err)
	}
	defer file.Close()

	reader, writer := io.Pipe()
	defer reader.Close()
	multipartWriter := multipart.NewWriter(writer)
	go func() {
		part, createErr := multipartWriter.CreateFormFile("file", filepath.Base(path))
		if createErr == nil {
			_, createErr = io.Copy(part, file)
		}
		if closeErr := multipartWriter.Close(); createErr == nil {
			createErr = closeErr
		}
		_ = writer.CloseWithError(createErr)
	}()

	ctx, cancel := context.WithTimeout(a.appContext(), 2*time.Hour)
	defer cancel()
	request, err := a.newAPIRequest(ctx, http.MethodPost, "/api/admin/tracks/upload", reader, multipartWriter.FormDataContentType())
	if err != nil {
		return UploadResult{}, err
	}
	response, err := a.httpClient().Do(request)
	if err != nil {
		return UploadResult{}, fmt.Errorf("загрузить трек: %w", err)
	}
	var result UploadResult
	if err := decodeAPIResponse(response, &result); err != nil {
		return UploadResult{}, err
	}
	return result, nil
}
