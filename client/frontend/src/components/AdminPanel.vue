<script setup>
import { ref, watch } from 'vue'
import Icon from './Icon.vue'

const props = defineProps({
  clientName: { type: String, default: 'ServLab Music' },
  uploading: { type: Boolean, default: false },
  savingName: { type: Boolean, default: false },
  lastUpload: { type: Object, default: null },
})

const emit = defineEmits(['save-name', 'upload'])
const nameDraft = ref(props.clientName)
watch(() => props.clientName, (value) => { nameDraft.value = value })
</script>

<template>
  <section class="admin-page">
    <div class="page-heading">
      <div><span class="eyebrow">SERVER CONTROL</span><h1>Админ-панель</h1><p>Управление библиотекой и внешним видом клиента.</p></div>
      <div class="settings-orb"><Icon name="admin" :size="28" /></div>
    </div>

    <div class="settings-grid admin-grid">
      <section class="settings-card admin-upload-card">
        <div class="card-heading"><div class="card-icon blue"><Icon name="upload" :size="20" /></div><div><h2>Загрузить трек</h2><p>Файл попадёт прямо в музыкальную папку сервера.</p></div></div>
        <button class="upload-zone" type="button" :disabled="props.uploading" @click="emit('upload')">
          <Icon name="upload" :size="28" />
          <strong>{{ props.uploading ? 'Загружаем на сервер…' : 'Выбрать MP3 или FLAC' }}</strong>
          <span>Откроется системный файловый диалог · до 512 МиБ</span>
        </button>
        <div v-if="props.lastUpload" class="upload-result">
          <Icon name="check" :size="17" />
          <div><strong>{{ props.lastUpload.track?.title || 'Трек загружен' }}</strong><p>{{ props.lastUpload.warning || props.lastUpload.message }}</p></div>
        </div>
      </section>

      <form class="settings-card" @submit.prevent="emit('save-name', nameDraft)">
        <div class="card-heading"><div class="card-icon"><Icon name="settings" :size="20" /></div><div><h2>Название клиента</h2><p>Оно отображается в sidebar и при загрузке приложения.</p></div></div>
        <label class="field-label" for="client-name">Название</label>
        <div class="input-wrap"><input id="client-name" v-model="nameDraft" type="text" maxlength="80" required placeholder="ServLab Music" /></div>
        <div class="settings-actions"><button class="button button-primary" type="submit" :disabled="props.savingName || !nameDraft.trim()"><Icon name="check" :size="16" />{{ props.savingName ? 'Сохраняем…' : 'Сохранить название' }}</button></div>
      </form>
    </div>
  </section>
</template>
