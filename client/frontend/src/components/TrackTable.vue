<script setup>
import { reactive } from 'vue'
import Icon from './Icon.vue'
import LogoImage from './LogoImage.vue'

const props = defineProps({
  tracks: { type: Array, default: () => [] },
  currentTrack: { type: Object, default: null },
  isPlaying: { type: Boolean, default: false },
  loading: { type: Boolean, default: false },
  downloadingId: { type: [Number, String], default: null },
  emptyTitle: { type: String, default: 'Здесь пока тихо' },
  emptyText: { type: String, default: 'Подключите сервер или измените параметры поиска.' },
  compact: { type: Boolean, default: false },
})

const emit = defineEmits(['play', 'download'])
const coverErrors = reactive({})

function formatSize(bytes) {
  if (!bytes) return '—'
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} КБ`
  return `${(bytes / (1024 * 1024)).toFixed(1)} МБ`
}

function coverStyle(track) {
  return { '--cover-hue': (track.id * 47) % 360 }
}
</script>

<template>
  <div class="track-table-wrap" :class="{ compact: props.compact }">
    <div class="track-table-head">
      <span class="track-number">#</span>
      <span>Название</span>
      <span class="track-album-column">Альбом</span>
      <span class="track-format-column">Формат</span>
      <span class="track-size-column">Размер</span>
      <span class="track-action-column"></span>
    </div>

    <div v-if="props.loading" class="loading-list">
      <div v-for="index in 5" :key="index" class="skeleton-row"><span></span><span></span><span></span></div>
    </div>
    <div v-else-if="!props.tracks.length" class="empty-state">
      <div class="empty-icon"><LogoImage :size="30" alt="" /></div>
      <h3>{{ props.emptyTitle }}</h3>
      <p>{{ props.emptyText }}</p>
    </div>
    <div v-else class="track-list">
      <div
        v-for="(track, index) in props.tracks"
        :key="track.id"
        class="track-row"
        :class="{ 'is-current': props.currentTrack?.id === track.id }"
      >
        <div class="track-number">
          <span class="row-index">{{ String(index + 1).padStart(2, '0') }}</span>
          <button class="row-play" type="button" title="Воспроизвести" @click="emit('play', track)">
            <Icon :name="props.currentTrack?.id === track.id && props.isPlaying ? 'pause' : 'play'" :size="14" />
          </button>
        </div>
        <button class="track-main" type="button" @click="emit('play', track)">
          <span class="cover-art small-cover" :style="coverStyle(track)">
            <Icon name="music" :size="20" />
            <img v-if="track.cover_url && !coverErrors[track.id]" :src="track.cover_url" :alt="`Обложка ${track.title}`" @error="coverErrors[track.id] = true" />
            <span v-if="props.currentTrack?.id === track.id && props.isPlaying" class="playing-bars"><i></i><i></i><i></i></span>
          </span>
          <span class="track-text">
            <span class="track-title">{{ track.title || 'Без названия' }}</span>
            <span class="track-artist">{{ track.artist || 'Неизвестный исполнитель' }}</span>
          </span>
        </button>
        <span class="track-album-column track-album">{{ track.album || '—' }}</span>
        <span class="track-format-column"><span class="format-badge">{{ (track.format || 'audio').toUpperCase() }}</span></span>
        <span class="track-size-column track-size">{{ formatSize(track.size) }}</span>
        <div class="track-action-column track-actions">
          <span v-if="track.is_cached" class="cached-label" :title="track.local_path || 'Доступно локально'"><Icon name="check" :size="14" /> <span>Локально</span></span>
          <button
            v-else
            class="download-button"
            :class="{ loading: props.downloadingId === track.id }"
            type="button"
            :disabled="props.downloadingId === track.id"
            title="Скачать в Music/ServLab"
            @click="emit('download', track)"
          >
            <Icon name="download" :size="16" />
            <span>{{ props.downloadingId === track.id ? 'Загрузка' : 'Скачать' }}</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
