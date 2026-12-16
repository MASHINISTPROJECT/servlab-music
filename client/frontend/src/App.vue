<script setup>
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import Icon from './components/Icon.vue'
import LogoImage from './components/LogoImage.vue'
import Sidebar from './components/Sidebar.vue'
import AlbumsView from './components/AlbumsView.vue'
import TrackTable from './components/TrackTable.vue'
import PlayerBar from './components/PlayerBar.vue'
import SettingsView from './components/SettingsView.vue'
import AdminPanel from './components/AdminPanel.vue'
import {
  checkConnection,
  downloadTrack,
  getAdminSettings,
  getDownloadDirectory,
  getPlaylist,
  getPlaylists,
  getSettings,
  getTracks,
  isDesktop,
  saveSettings,
  updateClientName,
  uploadTrack,
} from './services/backend'

const ready = ref(false)
const activeView = ref('home')
const clientName = ref('ServLab Music')
const playlists = ref([])
const selectedPlaylist = ref(null)
const playlistsLoading = ref(false)
const albumTracks = ref([])
const selectedAlbumKey = ref('')
const uploading = ref(false)
const savingName = ref(false)
const lastUpload = ref(null)
const settings = ref({ server_url: 'http://localhost:8080', token: '' })
const connection = ref(null)
const connected = ref(false)
const testing = ref(false)
const saving = ref(false)
const loading = ref(false)
const tracks = ref([])
const total = ref(0)
const currentPage = ref(1)
const pageCount = ref(0)
const searchQuery = ref('')
const currentTrack = ref(null)
const isPlaying = ref(false)
const repeatTrack = ref(false)
const shuffle = ref(false)
const currentTime = ref(0)
const duration = ref(0)
const volume = ref(0.8)
const previousVolume = ref(0.8)
const audioElement = ref(null)
const downloadingId = ref(null)
const downloadDirectory = ref('')
const notice = ref(null)
let noticeTimer
let loadSequence = 0

const albums = computed(() => {
  const groups = new Map()
  for (const track of albumTracks.value) {
    const title = track.album?.trim() || 'Без альбома'
    const artist = track.artist?.trim() || 'Неизвестный исполнитель'
    const key = JSON.stringify([artist.toLocaleLowerCase(), title.toLocaleLowerCase()])
    if (!groups.has(key)) {
      groups.set(key, { key, title, artist, tracks: [], cover_url: '' })
    }
    const album = groups.get(key)
    album.tracks.push(track)
    if (!album.cover_url && track.cover_url) album.cover_url = track.cover_url
  }
  return [...groups.values()].sort((left, right) =>
    left.artist.localeCompare(right.artist, 'ru') || left.title.localeCompare(right.title, 'ru'),
  )
})
const selectedAlbum = computed(() => albums.value.find((album) => album.key === selectedAlbumKey.value) || null)
const viewTitle = computed(() => {
  if (activeView.value === 'playlist') return selectedPlaylist.value?.name || 'Плейлист'
  if (activeView.value === 'album') return selectedAlbum.value?.title || 'Альбом'
  return { home: 'Главная', search: 'Поиск', library: 'Библиотека', albums: 'Альбомы', settings: 'Настройки', admin: 'Админ-панель' }[activeView.value]
})
const popularSlots = computed(() => {
  const slots = tracks.value.slice(0, 5)
  while (slots.length < 5) slots.push(null)
  return slots
})
const listHeading = computed(() => activeView.value === 'playlist' ? 'Треки плейлиста' : activeView.value === 'album' ? 'Треки альбома' : ({ home: 'Все треки', search: 'Результаты поиска', library: 'Вся библиотека' }[activeView.value] || 'Треки'))
const listSubtitle = computed(() => {
  if (activeView.value === 'playlist') return total.value ? `${total.value} треков в этом плейлисте` : 'В этом плейлисте пока нет треков'
  if (activeView.value === 'album') return total.value ? `${total.value} треков в этом альбоме` : 'В этом альбоме пока нет треков'
  if (activeView.value === 'search') return total.value ? `${total.value} совпадений по запросу` : 'Найдите свой следующий любимый трек'
  return activeView.value === 'home' ? '' : total.value ? `${total.value} треков в вашей коллекции` : 'Ваша коллекция появится здесь'
})
const trackEmptyTitle = computed(() => {
  if (activeView.value === 'search') return 'Ничего не найдено'
  if (activeView.value === 'playlist') return 'Плейлист пуст'
  if (activeView.value === 'album') return 'Альбом пуст'
  return 'Здесь пока тихо'
})
const trackEmptyText = computed(() => {
  if (activeView.value === 'search') return 'Попробуйте другой запрос или проверьте раскладку.'
  if (activeView.value === 'playlist') return 'Добавьте треки в этот плейлист на сервере.'
  if (activeView.value === 'album') return 'В выбранном альбоме нет доступных треков.'
  return 'Добавьте MP3 или FLAC на сервер и обновите библиотеку.'
})

watch(clientName, (value) => { document.title = value })

function errorMessage(error) {
  return error?.message || String(error || 'Неизвестная ошибка')
}

function notify(message, type = 'info') {
  clearTimeout(noticeTimer)
  const id = Date.now()
  notice.value = { id, message, type }
  noticeTimer = setTimeout(() => {
    if (notice.value?.id === id) notice.value = null
  }, 4500)
}

async function testConnection() {
  testing.value = true
  connection.value = null
  try {
    connection.value = await checkConnection(settings.value.server_url, settings.value.token)
  } catch (error) {
    connection.value = { success: false, message: errorMessage(error) }
  } finally {
    testing.value = false
  }
}

async function saveAndConnect(showNotification = true) {
  saving.value = true
  connection.value = null
  try {
    const result = await checkConnection(settings.value.server_url, settings.value.token)
    connection.value = result
    if (!result.success) {
      connected.value = false
      activeView.value = 'settings'
      return
    }
    await saveSettings(settings.value.server_url, settings.value.token)
    connected.value = true
    searchQuery.value = ''
    albumTracks.value = []
    selectedAlbumKey.value = ''
    activeView.value = 'home'
    await loadTracks('', 1)
    await Promise.all([loadPlaylists(), loadClientName()])
    if (showNotification) notify('Сервер подключён. Добро пожаловать в ServLab.', 'success')
  } catch (error) {
    connected.value = false
    connection.value = { success: false, message: errorMessage(error) }
    activeView.value = 'settings'
  } finally {
    saving.value = false
  }
}

async function loadTracks(search = searchQuery.value, page = 1) {
  const sequence = ++loadSequence
  loading.value = true
  try {
    const result = await getTracks(page, 100, search)
    if (sequence !== loadSequence) return
    tracks.value = result.tracks || []
    total.value = Number(result.total || tracks.value.length)
    currentPage.value = Number(result.page || page)
    pageCount.value = Number(result.pages || (total.value > 0 ? Math.ceil(total.value / 100) : 0))
    connected.value = true
  } catch (error) {
    if (sequence === loadSequence) notify(errorMessage(error), 'error')
  } finally {
    if (sequence === loadSequence) loading.value = false
  }
}

async function loadPlaylists() {
  playlistsLoading.value = true
  try {
    const result = await getPlaylists()
    playlists.value = result.playlists || []
  } catch (error) {
    notify(errorMessage(error), 'error')
  } finally {
    playlistsLoading.value = false
  }
}

async function loadClientName() {
  try {
    const result = await getAdminSettings()
    clientName.value = result.client_name || 'ServLab Music'
  } catch (error) {
    notify(errorMessage(error), 'error')
  }
}

async function loadPlaylist(playlistID) {
  const sequence = ++loadSequence
  activeView.value = 'playlist'
  selectedAlbumKey.value = ''
  selectedPlaylist.value = playlists.value.find((playlist) => playlist.id === playlistID) || null
  tracks.value = []
  loading.value = true
  try {
    const result = await getPlaylist(playlistID)
    if (sequence !== loadSequence) return
    selectedPlaylist.value = result.playlist
    tracks.value = result.tracks || []
    total.value = tracks.value.length
    currentPage.value = 1
    pageCount.value = 1
    connected.value = true
  } catch (error) {
    if (sequence === loadSequence) notify(errorMessage(error), 'error')
  } finally {
    if (sequence === loadSequence) loading.value = false
  }
}

async function loadAlbums() {
  const sequence = ++loadSequence
  loading.value = true
  try {
    const firstPage = await getTracks(1, 100, '')
    if (sequence !== loadSequence) return
    const allTracks = [...(firstPage.tracks || [])]
    const pages = Number(firstPage.pages || 0)
    for (let page = 2; page <= pages; page += 1) {
      const result = await getTracks(page, 100, '')
      if (sequence !== loadSequence) return
      allTracks.push(...(result.tracks || []))
    }
    albumTracks.value = allTracks
    connected.value = true
    if (activeView.value === 'album') {
      const album = selectedAlbum.value
      if (album) {
        tracks.value = album.tracks
        total.value = album.tracks.length
      } else {
        activeView.value = 'albums'
        selectedAlbumKey.value = ''
        tracks.value = []
        total.value = 0
      }
      currentPage.value = 1
      pageCount.value = 1
    }
  } catch (error) {
    if (sequence === loadSequence) notify(errorMessage(error), 'error')
  } finally {
    if (sequence === loadSequence) loading.value = false
  }
}

function openAlbum(album) {
  if (!album) return
  ++loadSequence
  loading.value = false
  selectedPlaylist.value = null
  selectedAlbumKey.value = album.key
  activeView.value = 'album'
  tracks.value = album.tracks
  total.value = album.tracks.length
  currentPage.value = 1
  pageCount.value = 1
}

function navigate(view) {
  if (!connected.value && view !== 'settings') {
    activeView.value = 'settings'
    return
  }
  activeView.value = view
  selectedPlaylist.value = null
  selectedAlbumKey.value = ''
  if (view === 'settings' || view === 'admin') return
  if (view === 'albums') {
    searchQuery.value = ''
    tracks.value = []
    total.value = 0
    currentPage.value = 1
    pageCount.value = 0
    loadAlbums()
    return
  }
  if (view === 'search') {
    loadTracks(searchQuery.value, 1)
  } else {
    searchQuery.value = ''
    loadTracks('', 1)
  }
}

function submitSearch() {
  activeView.value = 'search'
  selectedPlaylist.value = null
  selectedAlbumKey.value = ''
  if (connected.value) loadTracks(searchQuery.value, 1)
}

function refreshTracks() {
  if (!connected.value) {
    activeView.value = 'settings'
    return
  }
  if (activeView.value === 'playlist' && selectedPlaylist.value) {
    loadPlaylist(selectedPlaylist.value.id)
    return
  }
  if (activeView.value === 'albums' || activeView.value === 'album') {
    loadAlbums()
    return
  }
  loadTracks(activeView.value === 'search' ? searchQuery.value : '', currentPage.value)
}

function changePage(page) {
  if (loading.value || page < 1 || page > pageCount.value) return
  loadTracks(activeView.value === 'search' ? searchQuery.value : '', page)
}

async function startTrack(track) {
  if (!track) return
  if (!track.stream_url) {
    notify('В браузерном демо нет аудиопотока. Запустите приложение через Wails и подключите сервер.', 'info')
    return
  }
  currentTrack.value = track
  currentTime.value = 0
  duration.value = 0
  isPlaying.value = false
  await nextTick()
  const audio = audioElement.value
  if (!audio) return
  audio.pause()
  audio.src = track.stream_url
  audio.volume = volume.value
  audio.load()
  try {
    await audio.play()
  } catch (error) {
    isPlaying.value = false
    notify(`Не удалось начать воспроизведение: ${errorMessage(error)}`, 'error')
  }
}

async function playTrack(track) {
  if (!track) return
  const audio = audioElement.value
  if (currentTrack.value?.id === track.id && audio?.src) {
    if (audio.paused) {
      try {
        await audio.play()
      } catch (error) {
        notify(errorMessage(error), 'error')
      }
    } else {
      audio.pause()
    }
    return
  }
  await startTrack(track)
}

async function togglePlay() {
  if (!currentTrack.value) {
    await startTrack(tracks.value[0])
    return
  }
  const audio = audioElement.value
  if (!audio?.src) {
    await startTrack(currentTrack.value)
    return
  }
  if (audio.paused) {
    try {
      await audio.play()
    } catch (error) {
      notify(errorMessage(error), 'error')
    }
  } else {
    audio.pause()
  }
}

function nextTrack() {
  if (!tracks.value.length) return
  const index = tracks.value.findIndex((track) => track.id === currentTrack.value?.id)
  let nextIndex
  if (shuffle.value && tracks.value.length > 1) {
    nextIndex = index
    while (nextIndex === index) nextIndex = Math.floor(Math.random() * tracks.value.length)
  } else {
    nextIndex = (index + 1 + tracks.value.length) % tracks.value.length
  }
  startTrack(tracks.value[nextIndex])
}

function previousTrack() {
  const audio = audioElement.value
  if (audio && currentTime.value > 3) {
    audio.currentTime = 0
    currentTime.value = 0
    return
  }
  if (!tracks.value.length) return
  const index = tracks.value.findIndex((track) => track.id === currentTrack.value?.id)
  if (shuffle.value && tracks.value.length > 1) {
    let previousIndex = index
    while (previousIndex === index) previousIndex = Math.floor(Math.random() * tracks.value.length)
    startTrack(tracks.value[previousIndex])
    return
  }
  const previousIndex = index < 0 ? tracks.value.length - 1 : (index - 1 + tracks.value.length) % tracks.value.length
  startTrack(tracks.value[previousIndex])
}

function onTrackEnded() {
  if (repeatTrack.value && audioElement.value) {
    audioElement.value.currentTime = 0
    audioElement.value.play().catch((error) => notify(errorMessage(error), 'error'))
    return
  }
  nextTrack()
}

function seek(fraction) {
  const audio = audioElement.value
  if (!audio || !duration.value) return
  audio.currentTime = Math.max(0, Math.min(1, fraction)) * duration.value
  currentTime.value = audio.currentTime
}

function changeVolume(value) {
  volume.value = Math.max(0, Math.min(1, value))
  if (volume.value > 0) previousVolume.value = volume.value
  if (audioElement.value) audioElement.value.volume = volume.value
}

function toggleMute() {
  changeVolume(volume.value > 0 ? 0 : previousVolume.value || 0.8)
}

function onTimeUpdate() {
  currentTime.value = audioElement.value?.currentTime || 0
}

function onLoadedMetadata() {
  const value = audioElement.value?.duration
  duration.value = Number.isFinite(value) ? value : 0
  if (audioElement.value) audioElement.value.volume = volume.value
}

function onAudioError() {
  isPlaying.value = false
  if (currentTrack.value) notify('Аудиопоток недоступен. Проверьте соединение или скачайте трек.', 'error')
}

async function saveDownload(track) {
  if (downloadingId.value !== null) return
  downloadingId.value = track.id
  try {
    const result = await downloadTrack(track.id)
    track.is_cached = true
    track.local_path = result.path
    if (result.stream_url) track.stream_url = result.stream_url
    if (currentTrack.value?.id === track.id) {
      currentTrack.value.is_cached = true
      currentTrack.value.local_path = result.path
      if (result.stream_url) currentTrack.value.stream_url = result.stream_url
    }
    notify(result.message || 'Трек скачан', 'success')
  } catch (error) {
    notify(errorMessage(error), 'error')
  } finally {
    downloadingId.value = null
  }
}

async function renameClient(name) {
  savingName.value = true
  try {
    const result = await updateClientName(name)
    clientName.value = result.client_name
    notify('Название клиента обновлено', 'success')
  } catch (error) {
    notify(errorMessage(error), 'error')
  } finally {
    savingName.value = false
  }
}

async function uploadAudio() {
  if (uploading.value) return
  uploading.value = true
  try {
    const result = await uploadTrack()
    if (result.cancelled) return
    lastUpload.value = result
    notify(result.warning || result.message || 'Трек загружен', result.warning ? 'info' : 'success')
    await loadTracks('', 1)
  } catch (error) {
    notify(errorMessage(error), 'error')
  } finally {
    uploading.value = false
  }
}

onMounted(async () => {
  try {
    settings.value = { ...settings.value, ...(await getSettings()) }
    downloadDirectory.value = await getDownloadDirectory()
    if (settings.value.token && settings.value.server_url) {
      await saveAndConnect(false)
    } else {
      activeView.value = 'settings'
    }
  } catch (error) {
    activeView.value = 'settings'
    notify(errorMessage(error), 'error')
  } finally {
    ready.value = true
  }
})
</script>

<template>
  <div v-if="!ready" class="app-loading">
    <div class="loading-brand"><LogoImage :size="58" /><div class="loading-logo">{{ clientName }}</div></div>
    <div class="loading-spinner"></div>
  </div>
  <div v-else class="app-shell">
    <Sidebar :active="activeView" :connected="connected" :client-name="clientName" :playlists="playlists" :active-playlist-id="selectedPlaylist?.id" :playlists-loading="playlistsLoading" @navigate="navigate" @select-playlist="loadPlaylist" />
    <main class="main-content">
      <header v-if="activeView !== 'home'" class="topbar">
        <div class="breadcrumbs"><span class="breadcrumb-root">servlab</span><span class="breadcrumb-slash">/</span><span>{{ viewTitle }}</span></div>
        <div class="topbar-actions">
          <span v-if="!isDesktop()" class="demo-badge">BROWSER DEMO</span>
          <button v-if="activeView !== 'settings' && activeView !== 'admin'" class="icon-button" type="button" title="Обновить библиотеку" :disabled="loading" @click="refreshTracks"><Icon name="refresh" :size="18" /></button>
          <div class="topbar-avatar"><LogoImage :size="22" /></div>
        </div>
      </header>

      <div class="page-content" :class="{ 'home-content': activeView === 'home' }">
        <SettingsView
          v-if="activeView === 'settings'"
          :settings="settings"
          :testing="testing"
          :saving="saving"
          :connection="connection"
          :download-directory="downloadDirectory"
          @update:settings="settings = $event"
          @test="testConnection"
          @save="saveAndConnect()"
        />
        <AdminPanel
          v-else-if="activeView === 'admin'"
          :client-name="clientName"
          :uploading="uploading"
          :saving-name="savingName"
          :last-upload="lastUpload"
          @save-name="renameClient"
          @upload="uploadAudio"
        />
        <template v-else>
          <section v-if="activeView === 'home'" class="page-heading home-page-heading">
            <div><h1>Главная страница</h1><p>все треки загруженные на площадку</p></div>
            <button class="icon-button" type="button" title="Обновить библиотеку" :disabled="loading" @click="refreshTracks"><Icon name="refresh" :size="16" /></button>
          </section>

          <section v-if="activeView === 'home'" class="popular-panel">
            <h2>Популярные сегодня</h2>
            <div class="popular-grid">
              <button v-for="(track, index) in popularSlots" :key="track?.id || `placeholder-${index}`" class="popular-card" type="button" :disabled="!track" @click="playTrack(track)">
                <span class="cover-art popular-cover" :style="track ? { '--cover-hue': (track.id * 47) % 360 } : {}"><Icon name="music" :size="25" /><img v-if="track?.cover_url" :src="track.cover_url" :alt="track.title" /></span>
                <span v-if="track" class="popular-title">{{ track.title }}</span>
              </button>
            </div>
          </section>

          <section v-if="activeView === 'search'" class="search-section">
            <div class="page-heading"><div><span class="eyebrow">FIND YOUR FREQUENCY</span><h1>Поиск</h1><p>Ищите по названию, исполнителю или альбому.</p></div></div>
            <div class="search-box"><Icon name="search" :size="21" /><input v-model="searchQuery" type="search" placeholder="Название трека, исполнитель, альбом…" autofocus @keyup.enter="submitSearch" /><button class="button button-primary" type="button" @click="submitSearch">Найти</button></div>
          </section>

          <section v-if="activeView === 'library'" class="page-heading library-heading"><div><span class="eyebrow">YOUR COLLECTION</span><h1>Библиотека</h1><p>Все треки с вашего ServLab Music Server.</p></div><button class="button button-ghost" type="button" @click="navigate('settings')"><Icon name="settings" :size="16" /> Сервер</button></section>

          <section v-if="activeView === 'albums'" class="page-heading albums-heading"><div><span class="eyebrow">ALBUM COLLECTION</span><h1>Альбомы</h1><p>{{ albums.length }} альбомов в вашей музыкальной коллекции.</p></div></section>

          <AlbumsView v-if="activeView === 'albums'" :albums="albums" :loading="loading" @select="openAlbum" />

          <section v-if="activeView === 'album'" class="page-heading album-heading"><div><span class="eyebrow">ALBUM</span><h1>{{ selectedAlbum?.title || 'Альбом' }}</h1><p>{{ selectedAlbum?.artist || 'Неизвестный исполнитель' }}</p></div><button class="button button-ghost" type="button" @click="navigate('albums')"><Icon name="album" :size="16" /> Все альбомы</button></section>

          <section v-if="activeView === 'playlist'" class="page-heading playlist-heading"><div><span class="eyebrow">PLAYLIST</span><h1>{{ selectedPlaylist?.name || 'Плейлист' }}</h1><p>Треки из выбранного плейлиста.</p></div><button class="button button-ghost" type="button" @click="navigate('library')"><Icon name="library" :size="16" /> Вся библиотека</button></section>

          <section v-if="activeView !== 'albums'" class="tracks-section" :class="{ 'home-tracks': activeView === 'home' }">
            <div class="section-heading"><div><h2>{{ listHeading }}</h2><p>{{ listSubtitle }}</p></div><span class="collection-label"><span class="status-dot online"></span> LIVE COLLECTION</span></div>
            <TrackTable :tracks="tracks" :current-track="currentTrack" :is-playing="isPlaying" :loading="loading" :downloading-id="downloadingId" :compact="activeView === 'home'" :empty-title="trackEmptyTitle" :empty-text="trackEmptyText" @play="playTrack" @download="saveDownload" />
            <div v-if="pageCount > 1" class="pagination"><button class="icon-button" type="button" title="Предыдущая страница" :disabled="currentPage <= 1 || loading" @click="changePage(currentPage - 1)"><Icon name="prev" :size="14" /></button><span>Страница <strong>{{ currentPage }}</strong> из {{ pageCount }}</span><button class="icon-button" type="button" title="Следующая страница" :disabled="currentPage >= pageCount || loading" @click="changePage(currentPage + 1)"><Icon name="next" :size="14" /></button></div>
          </section>
        </template>
      </div>
    </main>

    <PlayerBar :track="currentTrack" :is-playing="isPlaying" :current-time="currentTime" :duration="duration" :volume="volume" :repeat="repeatTrack" :shuffle="shuffle" @toggle="togglePlay" @next="nextTrack" @prev="previousTrack" @seek="seek" @volume="changeVolume" @toggle-mute="toggleMute" @toggle-repeat="repeatTrack = !repeatTrack" @toggle-shuffle="shuffle = !shuffle" />
    <audio ref="audioElement" class="audio-element" preload="metadata" @play="isPlaying = true" @pause="isPlaying = false" @timeupdate="onTimeUpdate" @loadedmetadata="onLoadedMetadata" @durationchange="onLoadedMetadata" @ended="onTrackEnded" @error="onAudioError"></audio>
    <transition name="toast"><div v-if="notice" class="toast" :class="notice.type"><span class="toast-icon"><Icon :name="notice.type === 'error' ? 'close' : notice.type === 'success' ? 'check' : 'music'" :size="16" /></span><span>{{ notice.message }}</span><button type="button" @click="notice = null"><Icon name="close" :size="14" /></button></div></transition>
  </div>
</template>
