<script setup>
import { ref } from 'vue'
import Icon from './Icon.vue'
import LogoImage from './LogoImage.vue'

const props = defineProps({
  settings: { type: Object, required: true },
  testing: { type: Boolean, default: false },
  saving: { type: Boolean, default: false },
  connection: { type: Object, default: null },
  downloadDirectory: { type: String, default: '' },
})

const emit = defineEmits(['update:settings', 'test', 'save'])
const showToken = ref(false)

function update(field, value) {
  emit('update:settings', { ...props.settings, [field]: value })
}
</script>

<template>
  <section class="settings-page">
    <div class="page-heading settings-heading">
      <div>
        <span class="eyebrow">CONTROL ROOM</span>
        <h1>Настройки</h1>
        <p>Подключите ServLab Music Server и настройте своё пространство.</p>
      </div>
      <div class="settings-orb"><LogoImage :size="42" alt="" /></div>
    </div>

    <div class="settings-grid">
      <form class="settings-card" @submit.prevent="emit('save')">
        <div class="card-heading">
          <div class="card-icon"><Icon name="external" :size="20" /></div>
          <div><h2>Подключение к серверу</h2><p>Данные хранятся только на этом устройстве.</p></div>
        </div>
        <label class="field-label" for="server-url">URL сервера</label>
        <div class="input-wrap"><span class="input-prefix">↗</span><input id="server-url" :value="props.settings.server_url" type="url" placeholder="http://localhost:8080" autocomplete="url" required @input="update('server_url', $event.target.value)" /></div>
        <label class="field-label" for="api-token">API-токен</label>
        <div class="input-wrap"><span class="input-prefix">⌘</span><input id="api-token" :value="props.settings.token" :type="showToken ? 'text' : 'password'" placeholder="Ваш секретный токен" autocomplete="off" required @input="update('token', $event.target.value)" /><button class="input-action" type="button" @click="showToken = !showToken">{{ showToken ? 'Скрыть' : 'Показать' }}</button></div>
        <div v-if="props.connection" class="connection-result" :class="{ success: props.connection.success, error: !props.connection.success }">
          <span class="result-icon"><Icon :name="props.connection.success ? 'check' : 'close'" :size="15" /></span>
          <span>{{ props.connection.message }}</span>
        </div>
        <div class="settings-actions">
          <button class="button button-ghost" type="button" :disabled="props.testing || props.saving" @click="emit('test')"><Icon name="refresh" :size="16" />{{ props.testing ? 'Проверяем…' : 'Проверить соединение' }}</button>
          <button class="button button-primary" type="submit" :disabled="props.testing || props.saving"><Icon name="check" :size="16" />{{ props.saving ? 'Подключаем…' : 'Сохранить и подключить' }}</button>
        </div>
      </form>

      <div class="settings-side">
        <div class="settings-card info-card">
          <div class="card-heading"><div class="card-icon blue"><Icon name="download" :size="20" /></div><div><h2>Локальная библиотека</h2><p>Скачанные треки доступны без сети.</p></div></div>
          <div class="directory-path"><Icon name="library" :size="17" /><span>{{ props.downloadDirectory || 'Music/ServLab' }}</span></div>
          <p class="muted-note">Нажмите «Скачать» у любого трека. При следующем воспроизведении клиент автоматически выберет локальную копию.</p>
        </div>
        <div class="settings-card security-card"><span class="security-icon">✦</span><div><strong>Приватность по умолчанию</strong><p>Токен не попадает в адрес аудио или обложки. Медиа-запросы проходят через локальный защищённый прокси клиента.</p></div></div>
      </div>
    </div>
  </section>
</template>
