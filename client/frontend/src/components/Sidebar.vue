<script setup>
import Icon from './Icon.vue'
import LogoImage from './LogoImage.vue'

defineProps({
  active: { type: String, required: true },
  connected: { type: Boolean, default: false },
  clientName: { type: String, default: 'ServLab Music' },
  playlists: { type: Array, default: () => [] },
  activePlaylistId: { type: [Number, String], default: null },
  playlistsLoading: { type: Boolean, default: false },
})

const emit = defineEmits(['navigate', 'select-playlist'])
const items = [
  { id: 'home', label: 'Главная', icon: 'home' },
  { id: 'search', label: 'Поиск', icon: 'search' },
  { id: 'library', label: 'Библиотека', icon: 'library' },
  { id: 'albums', label: 'Альбомы', icon: 'album' },
]
</script>

<template>
  <aside class="sidebar">
    <div class="brand" :aria-label="clientName">
      <LogoImage :size="30" />
      <div class="brand-copy">
        <div class="brand-word">{{ clientName }}</div>
        <span class="brand-subtitle">MUSIC CLIENT</span>
      </div>
    </div>

    <nav class="main-nav" aria-label="Основная навигация">
      <button
        v-for="item in items"
        :key="item.id"
        class="nav-item"
        :class="{ active: active === item.id || (item.id === 'albums' && active === 'album') }"
        type="button"
        @click="emit('navigate', item.id)"
      >
        <Icon :name="item.icon" :size="20" />
        <span>{{ item.label }}</span>
        <span v-if="active === item.id || (item.id === 'albums' && active === 'album')" class="nav-active-dot"></span>
      </button>
    </nav>

    <section class="sidebar-playlists" aria-label="Плейлисты">
      <div class="sidebar-section-heading"><span>Плейлисты</span><span>{{ playlists.length }}</span></div>
      <div v-if="playlistsLoading" class="sidebar-playlists-empty">Загрузка…</div>
      <div v-else-if="!playlists.length" class="sidebar-playlists-empty">Пока нет плейлистов</div>
      <div v-else class="sidebar-playlist-list">
        <button
          v-for="playlist in playlists"
          :key="playlist.id"
          class="playlist-nav-item"
          :class="{ active: active === 'playlist' && activePlaylistId === playlist.id }"
          type="button"
          @click="emit('select-playlist', playlist.id)"
        >
          <Icon name="playlist" :size="15" />
          <span class="playlist-nav-name">{{ playlist.name }}</span>
          <span class="playlist-nav-count">{{ playlist.track_count }}</span>
        </button>
      </div>
    </section>

    <button class="nav-item" :class="{ active: active === 'admin' }" type="button" @click="emit('navigate', 'admin')">
      <Icon name="admin" :size="20" />
      <span>Админ-панель</span>
    </button>

    <button class="nav-item" :class="{ active: active === 'settings' }" type="button" @click="emit('navigate', 'settings')">
      <Icon name="settings" :size="20" />
      <span>Настройки</span>
    </button>

    <div class="sidebar-spacer"></div>
    <div class="connection-card">
      <div class="connection-card-top">
        <span class="status-dot" :class="{ online: connected }"></span>
        <span>{{ connected ? 'Сервер подключён' : 'Сервер не подключён' }}</span>
      </div>
      <p>{{ connected ? 'Музыка всегда с вами' : 'Подключитесь к вашему серверу' }}</p>
      <button v-if="!connected" type="button" @click="emit('navigate', 'settings')">Подключить <span>↗</span></button>
    </div>
    <div class="sidebar-footer">SERVLAB <span>·</span> MUSIC SERVER CLIENT</div>
  </aside>
</template>
