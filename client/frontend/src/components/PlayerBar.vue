<script setup>
import { computed } from 'vue'
import Icon from './Icon.vue'
import LogoImage from './LogoImage.vue'

const props = defineProps({
  track: { type: Object, default: null },
  isPlaying: { type: Boolean, default: false },
  currentTime: { type: Number, default: 0 },
  duration: { type: Number, default: 0 },
  volume: { type: Number, default: 0.8 },
  repeat: { type: Boolean, default: false },
  shuffle: { type: Boolean, default: false },
})

const emit = defineEmits(['toggle', 'next', 'prev', 'seek', 'volume', 'toggle-mute', 'toggle-repeat', 'toggle-shuffle'])
const progress = computed(() => props.duration > 0 ? Math.min(100, (props.currentTime / props.duration) * 100) : 0)

function formatTime(seconds) {
  if (!Number.isFinite(seconds) || seconds < 0) return '0:00'
  const minutes = Math.floor(seconds / 60)
  const remainder = Math.floor(seconds % 60).toString().padStart(2, '0')
  return `${minutes}:${remainder}`
}
</script>

<template>
  <footer class="player-bar">
    <div class="player-track">
      <div class="cover-art player-cover" :style="props.track ? { '--cover-hue': (props.track.id * 47) % 360 } : {}">
        <LogoImage v-if="!props.track?.cover_url" :size="27" alt="" />
        <img v-if="props.track?.cover_url" :src="props.track.cover_url" alt="" />
      </div>
      <div class="player-track-text">
        <div class="player-title">{{ props.track?.title || 'Выберите трек' }}</div>
        <div class="player-artist">{{ props.track?.artist || 'Ваша музыка начинается здесь' }}</div>
      </div>
      <span v-if="props.track?.is_cached" class="player-local-badge">LOCAL</span>
    </div>

    <div class="player-center">
      <div class="player-controls">
        <button class="player-control secondary mode-control" :class="{ active: props.shuffle }" type="button" title="Случайный порядок" :aria-pressed="props.shuffle" @click="emit('toggle-shuffle')"><Icon name="shuffle" :size="16" /></button>
        <button class="player-control secondary" type="button" title="Предыдущий трек" :disabled="!props.track" @click="emit('prev')"><Icon name="prev" :size="17" /></button>
        <button class="player-control play-control" type="button" :title="props.isPlaying ? 'Пауза' : 'Play'" @click="emit('toggle')"><Icon :name="props.isPlaying ? 'pause' : 'play'" :size="19" /></button>
        <button class="player-control secondary" type="button" title="Следующий трек" :disabled="!props.track" @click="emit('next')"><Icon name="next" :size="17" /></button>
        <button class="player-control secondary mode-control" :class="{ active: props.repeat }" type="button" title="Повторять трек" :aria-pressed="props.repeat" @click="emit('toggle-repeat')"><Icon name="repeat" :size="16" /></button>
      </div>
      <div class="progress-line">
        <span class="time-label">{{ formatTime(props.currentTime) }}</span>
        <input class="range-input progress-input" type="range" min="0" max="100" step="0.1" :value="progress" :style="{ '--range-progress': `${progress}%` }" :disabled="!props.track || !props.duration" aria-label="Позиция воспроизведения" @input="emit('seek', Number($event.target.value) / 100)" />
        <span class="time-label">{{ formatTime(props.duration) }}</span>
      </div>
    </div>

    <div class="player-volume">
      <button class="volume-button" type="button" title="Выключить звук" @click="emit('toggle-mute')"><Icon :name="props.volume === 0 ? 'mute' : 'volume'" :size="19" /></button>
      <input class="range-input volume-input" type="range" min="0" max="1" step="0.01" :value="props.volume" :style="{ '--range-progress': `${props.volume * 100}%` }" aria-label="Громкость" @input="emit('volume', Number($event.target.value))" />
    </div>
  </footer>
</template>
