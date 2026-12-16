# ServLab Music Server

Небольшой музыкальный сервер на Go: рекурсивно сканирует MP3/FLAC, читает теги и обложки, хранит каталог в SQLite и отдаёт аудио через REST API.

## Возможности

- Сканирование при запуске и через `POST /api/scan`; поддерживаются вложенные каталоги и расширения `.mp3`/`.flac` в любом регистре.
- Название, исполнитель, альбом и обложка читаются из ID3/FLAC-тегов. Если тегов нет, название берётся из имени файла.
- SQLite-хранилище треков, обложек, плейлистов и порядка треков в плейлистах. Драйвер `modernc.org/sqlite` написан на Go, поэтому CGO и установленный SQLite не нужны.
- Загрузка MP3/FLAC через admin API сразу сохраняет файл в музыкальном каталоге и индексирует его. Название desktop-клиента хранится в SQLite.
- Потоковая отдача через `http.ServeContent`: поддерживаются `Range`, `HEAD`, перемотка и корректные ответы `206 Partial Content`.
- Bearer-аутентификация для всех рабочих API. `GET /api/health` доступен без токена для health-check.
- Один бинарник без внешних runtime-зависимостей.

## Запуск

Для сервера требуется Go 1.19 или новее, для сборки desktop-клиента — Go 1.22 или новее.

```bash
cp config.example.yaml config.yaml
# В config.yaml укажите путь к музыке и замените token на случайную строку.
mkdir -p music
go run ./cmd/servlab-music-server -config config.yaml
```

Пути в конфигурации относительны текущему рабочему каталогу процесса. Каталог базы данных создаётся автоматически. При стартовом сканировании ошибки отдельных файлов попадают в лог/результат сканирования, а остальные файлы продолжают обрабатываться.

### Сборка бинарника

```bash
mkdir -p bin
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" \
  -o bin/servlab-music-server ./cmd/servlab-music-server
./bin/servlab-music-server -config config.yaml
```

## Конфигурация

Поддерживаются YAML и JSON (JSON является подмножеством YAML). Пример YAML находится в `config.example.yaml`:

```yaml
host: "0.0.0.0"
port: 8080
music_path: "./music"
database_path: "./data/servlab.db"
token: "replace-with-a-long-random-token"
scan_on_startup: true
```

`token` обязателен и не должен оставаться значением из примера. Порт по умолчанию — `8080`, каталог музыки — `./music`, база — `./data/servlab.db`.

## REST API

Во всех примерах замените `TOKEN` на значение из конфигурации.

| Метод | Маршрут | Описание |
| --- | --- | --- |
| `GET` | `/api/health` | Состояние сервера, без авторизации |
| `POST` | `/api/scan` | Повторное сканирование каталога |
| `GET` | `/api/tracks?page=1&limit=50&q=artist` | Список с поиском по названию, исполнителю, альбому и имени файла |
| `GET` | `/api/tracks/{id}` | Метаданные одного трека |
| `GET` | `/api/tracks/{id}/stream` | Аудио с поддержкой Range и HEAD |
| `GET` | `/api/tracks/{id}/cover` | Обложка с MIME-типом из тегов |
| `GET` или `POST` | `/api/tracks/{id}/download` | Файл с `Content-Disposition: attachment` |
| `GET` | `/api/playlists` | Список плейлистов |
| `POST` | `/api/playlists` | Создать плейлист: `{"name":"Favorites"}` |
| `GET` | `/api/playlists/{id}` | Плейлист и его треки |
| `DELETE` | `/api/playlists/{id}` | Удалить плейлист |
| `POST` | `/api/playlists/{id}/tracks` | Добавить трек: `{"track_id":1}` |
| `DELETE` | `/api/playlists/{id}/tracks/{track_id}` | Убрать трек из плейлиста |
| `POST` | `/api/admin/tracks/upload` | Загрузить MP3/FLAC как multipart-поле `file`, до 512 МиБ |
| `GET` | `/api/admin/settings` | Получить название клиента |
| `PUT` | `/api/admin/settings` | Изменить название: `{"client_name":"My Music"}` |

### Примеры

```bash
curl http://localhost:8080/api/health

curl -H "Authorization: Bearer TOKEN" \
  'http://localhost:8080/api/tracks?page=1&limit=20&q=radiohead'

curl -H "Authorization: Bearer TOKEN" -X POST \
  http://localhost:8080/api/scan

curl -H "Authorization: Bearer TOKEN" \
  -H 'Range: bytes=0-1023' \
  http://localhost:8080/api/tracks/1/stream --output fragment.mp3

curl -H "Authorization: Bearer TOKEN" \
  http://localhost:8080/api/tracks/1/cover --output cover.jpg

curl -H "Authorization: Bearer TOKEN" \
  -F 'file=@./song.mp3' \
  http://localhost:8080/api/admin/tracks/upload
```

Ответ списка треков имеет вид:

```json
{
  "tracks": [
    {
      "id": 1,
      "title": "Song",
      "artist": "Artist",
      "album": "Album",
      "filename": "song.mp3",
      "format": "mp3",
      "size": 123456,
      "mod_time": "2026-01-01T00:00:00Z",
      "has_cover": true
    }
  ],
  "total": 1,
  "page": 1,
  "limit": 20,
  "offset": 0,
  "pages": 1
}
```

`limit` ограничен значением 100. Вместо `page` можно передать `offset`; поиск выполняется параметром `q`. Абсолютные пути к файлам не возвращаются API.

## Проверка

```bash
go test ./...
go vet ./...
```

## Desktop-клиент

Wails v2 + Vue-клиент находится в каталоге `client/`. Инструкции по запуску, сборке и подключению — в `client/README.md`.

## Makefile

Из корня репозитория доступны общие команды сборки:

```bash
make frontend  # Vue frontend клиента
make backend   # только Windows x64 client
make wails     # установить Wails CLI, если он отсутствует
make build     # Windows x64 client и сервер
make server    # ServLab Music Server в bin/
make all       # то же, что make build
make test      # тесты обоих Go-модулей
make clean     # удалить бинарники и frontend/dist
```

По умолчанию клиент собирается для Windows x64 в `client/build/bin/servlab-music-client.exe`. Для другой платформы используйте, например, `make build CLIENT_PLATFORM=linux/amd64`. Сборка клиента и `make dev` автоматически устанавливают Wails CLI v2.12.0 или обновляют старую версию. `make clean` не удаляет `node_modules` и ZIP-архивы. Системные зависимости для Linux-сборки (GTK3 и WebKitGTK) устанавливаются отдельно; команда приведена в `client/README.md`.
