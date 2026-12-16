<script setup>
import Icon from './Icon.vue'

defineProps({
  albums: { type: Array, default: () => [] },
  loading: { type: Boolean, default: false },
})

const emit = defineEmits(['select'])

function trackCount(count) {
  const remainder100 = count % 100
  const remainder10 = count % 10
  if (remainder100 >= 11 && remainder100 <= 14) return `${count} треков`
  if (remainder10 === 1) return `${count} трек`
  if (remainder10 >= 2 && remainder10 <= 4) return `${count} трека`
  return `${count} треков`
}
</script>

<template>
  <section class="albums-section" aria-label="Альбомы">
    <div v-if="loading" class="album-grid" aria-label="Загрузка альбомов">
      <div v-for="index in 8" :key="index" class="album-card album-skeleton" aria-hidden="true">
        <span class="album-skeleton-cover"></span>
        <span class="album-skeleton-line"></span>
        <span class="album-skeleton-line short"></span>
      </div>
    </div>

    <div v-else-if="!albums.length" class="empty-state albums-empty">
      <div class="empty-icon"><Icon name="album" :size="24" /></div>
      <h3>Альбомов пока нет</h3>
      <p>Добавьте MP3 или FLAC на сервер. Альбомы появятся здесь автоматически после сканирования тегов.</p>
    </div>

    <div v-else class="album-grid">
      <button v-for="album in albums" :key="album.key" class="album-card" type="button" @click="emit('select', album)">
        <span class="cover-art album-cover">
          <Icon name="album" :size="38" />
          <img v-if="album.cover_url" :src="album.cover_url" :alt="`Обложка альбома ${album.title}`" loading="lazy" />
        </span>
        <span class="album-card-copy">
          <strong>{{ album.title }}</strong>
          <span>{{ album.artist }}</span>
          <small>{{ trackCount(album.tracks.length) }}</small>
        </span>
      </button>
    </div>
  </section>
</template>
