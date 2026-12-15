<script setup>
import logoUrl from '../assets/servlab-logo.png'

defineProps({
  size: { type: [Number, String], default: 32 },
  alt: { type: String, default: 'ServLab' },
})
</script>

<template>
  <img class="servlab-logo" :src="logoUrl" :width="size" :height="size" :alt="alt" />
</template>
