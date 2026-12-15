<script setup>
import Icon from './Icon.vue'
import LogoImage from './LogoImage.vue'

defineProps({
  active: { type: String, required: true },
  connected: { type: Boolean, default: false },
})

const emit = defineEmits(['navigate'])
const items = [
  { id: 'home', label: 'Главная', icon: 'home' },
  { id: 'search', label: 'Поиск', icon: 'search' },
  { id: 'library', label: 'Библиотека', icon: 'library' },
]
</script>

<template>
  <aside class="sidebar">
    <div class="brand" aria-label="ServLab Music">
      <LogoImage :size="30" />
      <div class="brand-copy">
        <div class="brand-word">ServLab <span>Music</span></div>
        <span class="brand-subtitle">MUSIC CLIENT</span>
      </div>
    </div>

    <nav class="main-nav" aria-label="Основная навигация">
      <button
        v-for="item in items"
        :key="item.id"
        class="nav-item"
        :class="{ active: active === item.id }"
        type="button"
        @click="emit('navigate', item.id)"
      >
        <Icon :name="item.icon" :size="20" />
        <span>{{ item.label }}</span>
        <span v-if="active === item.id" class="nav-active-dot"></span>
      </button>
    </nav>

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
