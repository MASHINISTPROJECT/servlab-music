package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (a *App) newAPIRequest(ctx context.Context, method, path string, body io.Reader, contentType string) (*http.Request, error) {
	settings := a.settingsSnapshot()
	baseURL, err := normalizeServerURL(settings.ServerURL)
	if err != nil {
		return nil, err
	}
	if settings.Token == "" {
		return nil, fmt.Errorf("сначала сохраните API-токен в настройках")
	}
	request, err := http.NewRequestWithContext(ctx, method, baseURL+path, body)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+settings.Token)
	request.Header.Set("Accept", "application/json")
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	return request, nil
}

func decodeAPIResponse(response *http.Response, destination interface{}) error {
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		var apiError struct {
			Message string `json:"error"`
		}
		_ = json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&apiError)
		if apiError.Message != "" {
			return fmt.Errorf("%s", apiError.Message)
		}
		return fmt.Errorf("сервер ответил %s", response.Status)
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 32*1024*1024)).Decode(destination); err != nil {
		return fmt.Errorf("разобрать ответ сервера: %w", err)
	}
	return nil
}
