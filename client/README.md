# ServLab Music Client

Desktop-клиент для [ServLab Music Server](../README.md) на **Wails v2 + Go + Vue 3**. Визуальная тема: `#0a0a0a`, акцент `#1e8aff`, Inter/Unbounded.

## Возможности

- Экран подключения с URL сервера, API-токеном и проверкой `GET /api/health`.
- Главная, поиск, библиотека и настройки в боковой навигации.
- Таблица треков с обложками, форматом, размером и признаком локальной копии.
- HTML5 `<audio>` с Play/Pause, Next/Prev, прогрессом, перемоткой и громкостью.
- Bearer-токен добавляется Go-прокси, поэтому его не нужно передавать в query-параметрах аудио или обложек. Прокси пробрасывает Range-заголовки и поддерживает перемотку.
- Скачивание через `POST /api/tracks/{id}/download` в `%USERPROFILE%\\Music\\ServLab` на Windows (на других ОС — `~/Music/ServLab`).
- После скачивания трек автоматически переводится на локальный `cache`-поток; повторное скачивание не требуется.
- Настройки сохраняются в пользовательском конфигурационном каталоге (`ServLab/settings.json`) с правами только для текущего пользователя.

## Требования

- Go 1.19+.
- Node.js 20.19+ или 22.12+ и npm.
- Wails CLI v2.6+.
- Нативные зависимости Wails для вашей ОС. Для Windows нужен WebView2 Runtime, для Linux — GTK3/WebKitGTK, для macOS — Xcode Command Line Tools.

На Debian/Ubuntu нативные пакеты устанавливаются командой:

```bash
sudo apt-get install build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.0-dev libglib2.0-dev
```

Установка Wails CLI:

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.6.0
```

## Запуск в режиме разработки

```bash
cd client
wails dev
```

Wails сам устанавливает frontend-зависимости и запускает Vite. В интерфейсе укажите адрес запущенного сервера и токен из его `config.yaml`, затем нажмите «Проверить соединение» и «Сохранить и подключить».

Для проверки только Vue-интерфейса без desktop-runtime:

```bash
cd client/frontend
npm install
npm run dev
```

Без Wails включается демо-набор треков; реальные сетевые запросы и воспроизведение доступны в desktop-приложении.

## Production-сборка

```bash
# Из корня репозитория: frontend и Wails backend
make build

# Только frontend или только desktop backend
make frontend
make backend
```

Готовый бинарник появится в `client/build/bin/`. На Windows это `servlab-music-client.exe`. Цель `backend` использует `wails build -s`, поэтому frontend не собирается повторно. Для музыкального сервера есть отдельная цель `make server`, а `make all` собирает клиент и сервер вместе.

## Проверка

```bash
cd client/frontend
npm audit --omit=dev
npm run build

cd ..
go test ./...
go vet ./...
```

Интеграционный Go-тест использует mock ServLab Server и проверяет health, Bearer-авторизацию, получение треков, Range-стриминг, скачивание и переключение на локальный кэш.
