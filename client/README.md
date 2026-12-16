# ServLab Music Client

Desktop-клиент для [ServLab Music Server](../README.md) на **Wails v2 + Go + Vue 3**. Визуальная тема: `#0a0a0a`, акцент `#1e8aff`, Inter/Unbounded.

## Возможности

- Экран подключения с URL сервера, API-токеном и проверкой `GET /api/health`.
- Главная, поиск, библиотека, альбомы и настройки в боковой навигации. Альбомы группируются по тегам, показывают обложки и раскрываются в список треков. Плейлисты отображаются отдельной секцией sidebar.
- Таблица треков с обложками, форматом, размером и признаком локальной копии.
- HTML5 `<audio>` с Play/Pause, Next/Prev, повтором трека, случайным порядком, прогрессом, перемоткой и громкостью.
- Админ-панель с загрузкой MP3/FLAC на сервер через нативный файловый диалог и изменением названия клиента, включая заголовок окна.
- Bearer-токен добавляется Go-прокси, поэтому его не нужно передавать в query-параметрах аудио или обложек. Прокси пробрасывает Range-заголовки и поддерживает перемотку.
- Скачивание через `POST /api/tracks/{id}/download` в `%USERPROFILE%\\Music\\ServLab` на Windows (на других ОС — `~/Music/ServLab`).
- После скачивания трек автоматически переводится на локальный `cache`-поток; повторное скачивание не требуется.
- Настройки сохраняются в пользовательском конфигурационном каталоге (`ServLab/settings.json`) с правами только для текущего пользователя.

## Требования

- Go 1.22+.
- Node.js 20.19+ или 22.12+ и npm.
- Wails CLI v2.12.0; цели `make build`, `make backend` и `make dev` автоматически установят нужную версию или обновят старую.
- Нативные зависимости Wails для вашей ОС. Для Windows нужен WebView2 Runtime, для Linux — GTK3/WebKitGTK, для macOS — Xcode Command Line Tools.

На Debian/Ubuntu нативные пакеты устанавливаются командой:

```bash
sudo apt-get install build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.0-dev libglib2.0-dev
```

Ручная установка Wails CLI (обычно не требуется при сборке через Make):

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.12.0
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
# Из корня репозитория: frontend, Windows x64 client и сервер
make build

# Только frontend или только desktop client
make frontend
make backend

# При необходимости можно указать другую целевую платформу
make build CLIENT_PLATFORM=linux/amd64

# Удалить сгенерированные бинарники и frontend/dist
make clean
```

По умолчанию создаётся `client/build/bin/servlab-music-client.exe` для Windows x64. Цель `build` также собирает сервер в `bin/servlab-music-server`; для сборки только клиента используйте `backend`. Цель `backend` использует `wails build -s`, поэтому frontend не собирается повторно. Make проверяет версию CLI и автоматически обновляет её до v2.12.0: в этой версии `x/tools` поддерживает формат export data Go 1.22+, поэтому panic `unsupported version: 2` устранён. Нативные зависимости GTK/WebKitGTK нужны для Linux-сборки и устанавливаются отдельно командой из раздела «Требования». Для музыкального сервера есть отдельная цель `make server`, а `make all` является псевдонимом `make build`.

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
