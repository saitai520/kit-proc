<script setup>
import { computed } from 'vue'
import { STATE_TXT } from '../format'
const props = defineProps({
  procs: { type: Array, required: true },
  selPid: { type: Number, default: null },
})
defineEmits(['select'])
/* 与原型一致：树始终构建自全部进程（不受过滤影响），按 pid 升序 */
const flat = computed(() => {
  const all = [...props.procs].sort((a, b) => a.pid - b.pid)
  const byId = {}, kids = {}, roots = []
  for (const p of all) byId[p.pid] = p
  for (const p of all) {
    const parent = byId[p.ppid]
    if (p.ppid && parent && parent !== p) (kids[parent.pid] = kids[parent.pid] || []).push(p)
    else roots.push(p)
  }
  const out = []
  const seen = new Set()
  function walk(p, prefix) {
    if (seen.has(p.pid)) return
    seen.add(p.pid)
    out.push({ ...p, prefix })
    const cs = kids[p.pid] || []
    cs.forEach((c, i) => walk(c, prefix + (i < cs.length - 1 ? '├─ ' : '└─ ')))
  }
  roots.forEach(r => walk(r, ''))
  return out
})
</script>

<template>
  <div class="treeview">
    <div v-if="!flat.length" class="empty"><span>没有匹配的进程</span></div>
    <div v-for="p in flat" :key="p.pid" class="tnode" :data-pid="p.pid" tabindex="0" :aria-selected="String(p.pid === selPid)" @click="$emit('select', p.pid)">
      <span class="branch">{{ p.prefix }}</span><span class="t-cmd">{{ p.cmd }}</span>
      <span class="t-meta">{{ p.pid }} · {{ p.user }}{{ p.port != null ? ' · :' + p.port : '' }} · {{ p.cpu.toFixed(1) }}% cpu · {{ STATE_TXT[p.state] }}</span>
    </div>
  </div>
</template>
