<script setup>
defineProps({ toast: { type: Object, required: true } })
</script>

<template>
  <div v-if="toast.show" class="toast" :class="toast.ok ? 'ok' : 'err'" role="status">
    <svg v-if="toast.ok" viewBox="0 0 24 24"><path d="M20 6 9 17l-5-5"/></svg>
    <svg v-else viewBox="0 0 24 24"><circle cx="12" cy="12" r="10"/><path d="M12 8v4"/><path d="M12 16h.01"/></svg>
    <span>{{ toast.msg }}</span>
  </div>
</template>
