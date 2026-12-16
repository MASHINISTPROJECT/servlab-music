import {
  CheckConnection,
  DownloadTrack,
  GetAdminSettings,
  GetDownloadDirectory,
  GetPlaylist,
  GetPlaylists,
  GetSettings,
  GetTracks,
  SaveSettings,
  UpdateClientName,
  UploadTrack,
} from '../../wailsjs/go/main/App'

const demoTracks = [
  { id: 1, title: 'Midnight City', artist: 'M83', album: 'Hurry Up, We\'re Dreaming', format: 'mp3', size: 7340032, has_cover: false, stream_url: '', cover_url: '', is_cached: false },
  { id: 2, title: 'Nightcall', artist: 'Kavinsky', album: 'OutRun', format: 'flac', size: 24117248, has_cover: false, stream_url: '', cover_url: '', is_cached: true },
  { id: 3, title: 'Instant Crush', artist: 'Daft Punk', album: 'Random Access Memories', format: 'mp3', size: 9187328, has_cover: false, stream_url: '', cover_url: '', is_cached: false },
  { id: 4, title: 'Sunset Lover', artist: 'Petit Biscuit', album: 'Presence', format: 'flac', size: 18219008, has_cover: false, stream_url: '', cover_url: '', is_cached: false },
]

const demoSettings = { server_url: 'http://localhost:8080', token: 'demo-token' }
const demoPlaylists = [
  { id: 1, name: 'Избранное', track_count: 2, track_ids: [1, 3] },
  { id: 2, name: 'Ночной вайб', track_count: 2, track_ids: [1, 2] },
]
let demoClientName = 'ServLab Music'
const hasWails = () => typeof window !== 'undefined' && Boolean(window.go?.main?.App)

export function getSettings() {
  return hasWails() ? GetSettings() : Promise.resolve({ ...demoSettings })
}

export function checkConnection(serverURL, token) {
  return hasWails()
    ? CheckConnection(serverURL, token)
    : Promise.resolve({ success: true, message: 'Демо-режим: интерфейс доступен без Wails' })
}

export function saveSettings(serverURL, token) {
  if (hasWails()) return SaveSettings(serverURL, token)
  demoSettings.server_url = serverURL
  demoSettings.token = token
  return Promise.resolve()
}

export function getTracks(page = 1, limit = 50, search = '') {
  if (hasWails()) return GetTracks(page, limit, search)
  const normalized = search.trim().toLowerCase()
  const tracks = demoTracks.filter((track) => `${track.title} ${track.artist} ${track.album}`.toLowerCase().includes(normalized))
  return Promise.resolve({ tracks, total: tracks.length, page, limit, offset: 0, pages: 1 })
}

export function downloadTrack(trackID) {
  if (hasWails()) return DownloadTrack(trackID)
  const track = demoTracks.find((item) => item.id === trackID)
  if (track) track.is_cached = true
  return Promise.resolve({ path: 'Demo/Music/ServLab', stream_url: '', is_cached: true, message: 'Трек отмечен как скачанный в демо-режиме' })
}

export function getDownloadDirectory() {
  return hasWails() ? GetDownloadDirectory() : Promise.resolve('C:\\Users\\you\\Music\\ServLab')
}

export function getPlaylists() {
  if (hasWails()) return GetPlaylists()
  return Promise.resolve({ playlists: demoPlaylists.map(({ track_ids, ...playlist }) => ({ ...playlist })) })
}

export function getPlaylist(playlistID) {
  if (hasWails()) return GetPlaylist(playlistID)
  const playlist = demoPlaylists.find((item) => item.id === playlistID)
  if (!playlist) return Promise.reject(new Error('Плейлист не найден'))
  const { track_ids, ...metadata } = playlist
  return Promise.resolve({
    playlist: { ...metadata },
    tracks: demoTracks.filter((track) => track_ids.includes(track.id)),
  })
}

export function getAdminSettings() {
  return hasWails() ? GetAdminSettings() : Promise.resolve({ client_name: demoClientName })
}

export function updateClientName(name) {
  if (hasWails()) return UpdateClientName(name)
  demoClientName = name.trim() || 'ServLab Music'
  return Promise.resolve({ client_name: demoClientName })
}

export function uploadTrack() {
  if (hasWails()) return UploadTrack()
  return Promise.reject(new Error('Загрузка файлов доступна в desktop-клиенте'))
}

export const isDesktop = hasWails
