<script setup>
defineProps({
  users: { type: Array, required: true },
  filterUser: { type: String, required: true },
  open: { type: Boolean, required: true },
})
defineEmits(['select'])
</script>

<template>
  <div style="position:relative">
    <button class="btn chipbtn" id="user-btn" :aria-expanded="String(open)" aria-haspopup="listbox" @click="$emit('toggle')">
      <svg viewBox="0 0 24 24"><path d="M19 21v-2a4 4 0 0 0-4-4H9a4 4 0 0 0-4 4v2"/><circle cx="12" cy="7" r="4"/></svg>
      <span>{{ filterUser === 'all' ? '全部用户' : filterUser }}</span>
    </button>
    <div v-if="open" class="dropdown" id="user-dd" role="listbox" aria-label="按用户过滤">
      <button v-for="u in users" :key="u" class="opt" role="option" :aria-checked="String(filterUser === u)" @click="$emit('select', u)">
        <span>{{ u === 'all' ? '全部用户' : u }}</span>
        <svg viewBox="0 0 24 24"><path d="M20 6 9 17l-5-5"/></svg>
      </button>
    </div>
  </div>
</template>
