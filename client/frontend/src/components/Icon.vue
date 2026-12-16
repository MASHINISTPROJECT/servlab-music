<script setup>
const props = defineProps({
  name: { type: String, required: true },
  size: { type: [Number, String], default: 20 },
})
</script>

<template>
  <svg
    class="icon"
    :width="props.size"
    :height="props.size"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-width="1.8"
    stroke-linecap="round"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <template v-if="props.name === 'home'"><path d="m3 10 9-7 9 7v10a1 1 0 0 1-1 1h-5v-6H9v6H4a1 1 0 0 1-1-1Z" /></template>
    <template v-else-if="props.name === 'search'"><circle cx="10.8" cy="10.8" r="6.8" /><path d="m16 16 5 5" /></template>
    <template v-else-if="props.name === 'library'"><path d="M4 4v16M9 4v16M14 5l5-1 3 15-5 1Z" /></template>
    <template v-else-if="props.name === 'album'"><circle cx="12" cy="12" r="9" /><circle cx="12" cy="12" r="2.5" /><path d="M12 3v6.5M21 12h-6.5" /></template>
    <template v-else-if="props.name === 'settings'"><path d="M12 8.5a3.5 3.5 0 1 0 0 7 3.5 3.5 0 0 0 0-7Z" /><path d="m19.4 15 .1.1a1.8 1.8 0 0 1-2.5 2.5l-.1-.1a1.8 1.8 0 0 0-3 .9v.2a1.8 1.8 0 0 1-3.6 0v-.2a1.8 1.8 0 0 0-3-.9l-.1.1a1.8 1.8 0 0 1-2.5-2.5l.1-.1a1.8 1.8 0 0 0-.9-3h-.2a1.8 1.8 0 0 1 0-3.6H4a1.8 1.8 0 0 0 .9-3l-.1-.1a1.8 1.8 0 0 1 2.5-2.5l.1.1a1.8 1.8 0 0 0 3-.9v-.2a1.8 1.8 0 0 1 3.6 0v.2a1.8 1.8 0 0 0 3 .9l.1-.1a1.8 1.8 0 0 1 2.5 2.5l-.1.1a1.8 1.8 0 0 0 .9 3h.2a1.8 1.8 0 0 1 0 3.6h-.2a1.8 1.8 0 0 0-.9 3Z" transform="scale(.82) translate(2.6 2.6)" /></template>
    <template v-else-if="props.name === 'play'"><path d="m8 5 11 7-11 7Z" fill="currentColor" stroke="none" /></template>
    <template v-else-if="props.name === 'pause'"><path d="M7 5h3v14H7zM14 5h3v14h-3z" fill="currentColor" stroke="none" /></template>
    <template v-else-if="props.name === 'next'"><path d="m5 5 10 7-10 7ZM19 5v14" fill="currentColor" stroke="none" /></template>
    <template v-else-if="props.name === 'prev'"><path d="m19 5-10 7 10 7ZM5 5v14" fill="currentColor" stroke="none" /></template>
    <template v-else-if="props.name === 'volume'"><path d="M4 10v4h4l5 4V6l-5 4Z" /><path d="M16 9a4 4 0 0 1 0 6M18.5 6.5a8 8 0 0 1 0 11" /></template>
    <template v-else-if="props.name === 'mute'"><path d="M4 10v4h4l5 4V6l-5 4Z" /><path d="m17 9 4 6m0-6-4 6" /></template>
    <template v-else-if="props.name === 'download'"><path d="M12 3v12m-5-5 5 5 5-5M4 20h16" /></template>
    <template v-else-if="props.name === 'refresh'"><path d="M20 11a8 8 0 0 0-14-4L4 9" /><path d="M4 4v5h5M4 13a8 8 0 0 0 14 4l2-2" /><path d="M20 20v-5h-5" /></template>
    <template v-else-if="props.name === 'music'"><path d="M9 18V5l11-2v13" /><circle cx="6" cy="18" r="3" /><circle cx="17" cy="16" r="3" /></template>
    <template v-else-if="props.name === 'check'"><path d="m5 12 4 4L19 6" /></template>
    <template v-else-if="props.name === 'close'"><path d="m6 6 12 12M18 6 6 18" /></template>
    <template v-else-if="props.name === 'external'"><path d="M14 4h6v6M20 4l-9 9" /><path d="M18 13v6a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V7a1 1 0 0 1 1-1h6" /></template>
    <template v-else-if="props.name === 'playlist'"><path d="M4 6h10M4 10h10M4 14h7" /><path d="M15 14V5l5-1v9" /><circle cx="13" cy="16" r="2" /><circle cx="18" cy="15" r="2" /></template>
    <template v-else-if="props.name === 'admin'"><path d="m12 3 7 3v5c0 4.5-2.8 7.7-7 10-4.2-2.3-7-5.5-7-10V6Z" /><path d="M9 12h6M12 9v6" /></template>
    <template v-else-if="props.name === 'upload'"><path d="M12 16V4m-5 5 5-5 5 5M4 20h16" /></template>
    <template v-else-if="props.name === 'shuffle'"><path d="M3 7h3c4 0 5 10 9 10h6M18 14l3 3-3 3M3 17h3c1.8 0 3-2 4.2-4.5M14 7c.7 0 1.3 0 2 0h5M18 4l3 3-3 3" /></template>
    <template v-else-if="props.name === 'repeat'"><path d="m17 2 4 4-4 4M3 11V9a3 3 0 0 1 3-3h15M7 22l-4-4 4-4M21 13v2a3 3 0 0 1-3 3H3" /></template>
    <template v-else><circle cx="12" cy="12" r="8" /></template>
  </svg>
</template>
