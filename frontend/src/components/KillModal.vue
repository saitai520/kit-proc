<script setup>
import { computed, ref, onMounted } from 'vue'
import { shortCmd } from '../format'

const props = defineProps({
  procs: { type: Array, required: true },
  targets: { type: Array, required: true },
})
const emit = defineEmits(['confirm', 'cancel'])
const SIGS = [['SIGKILL', 'SIGKILL (9) 强制'], ['SIGTERM', 'SIGTERM (15) 优雅退出'], ['SIGHUP', 'SIGHUP (1) 重载']]
const sig = ref('SIGKILL')
const p = computed(() => props.procs.find(x => x.pid === props.targets[0]))
const desc = computed(() => {
  const t = props.targets.length > 1 ? props.targets.length + ' 个进程'
    : p.value ? shortCmd(p.value.cmd) + ' (PID ' + p.value.pid + ')' : 'PID ' + props.targets[0]
  return { t }
})
onMounted(() => { const m = document.getElementById('kill-modal'); const f = m && m.querySelector('button,input'); if (f) f.focus() })
</script>

<template>
  <div class="overlay" id="kill-modal" @click.self="$emit('cancel')">
    <div class="modal" role="dialog" aria-modal="true" aria-labelledby="kill-title">
      <h3 id="kill-title"><span class="icn"><svg viewBox="0 0 24 24"><path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3Z"/><path d="M12 9v4"/><path d="M12 17h.01"/></svg></span>终止进程</h3>
      <p>即将向 <code>{{ desc.t }}</code> 发送信号,强制 (SIGKILL) 后进程无法清理资源。</p>
      <div class="field">
        <label>选择信号</label>
        <div class="sig-grid">
          <button v-for="[v, label] in SIGS" :key="v" class="sig" :class="{ 'sig-danger': v === 'SIGKILL' }" :aria-pressed="String(sig === v)" @click="sig = v">{{ label }}</button>
        </div>
      </div>
      <div class="m-actions">
        <button class="btn" @click="$emit('cancel')">取消</button>
        <button class="btn btn-danger" @click="$emit('confirm', sig)">确认发送信号</button>
      </div>
    </div>
  </div>
</template>
