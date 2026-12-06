<script setup>
import { ref, watch } from 'vue'
import { fmtTime, fmtRes, shortCmd, STATE_TXT, STATE_LABEL } from '../format'
import { Detail } from '../api'

const props = defineProps({
  proc: { type: Object, default: null },
  dtab: { type: String, required: true },
})
defineEmits(['close', 'dtab', 'kill', 'stop', 'cont', 'renice'])
const TABS = [['overview', '概览'], ['threads', '线程'], ['fds', '文件描述符'], ['net', '网络'], ['log', '日志']]
const KIND = { threads: 'threads', fds: 'fds', net: 'conns', log: 'log' }

const body = ref(''), loading = ref(false), error = ref('')
watch(() => [props.proc && props.proc.pid, props.dtab], async () => {
  const kind = KIND[props.dtab]
  body.value = ''; error.value = ''
  if (!kind || !props.proc) return
  loading.value = true
  try { body.value = await Detail(props.proc.pid, kind) }
  catch (e) { error.value = String(e?.message || e) }
  finally { loading.value = false }
}, { immediate: true })
</script>

<template>
  <aside v-if="proc" class="detail" aria-label="进程详情">
    <div class="d-hdr">
      <h2>{{ shortCmd(proc.cmd) }}</h2>
      <span class="pid">PID {{ proc.pid }} · {{ proc.user }}</span>
      <button class="btn" aria-label="关闭详情" @click="$emit('close')">
        <svg viewBox="0 0 24 24"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg>
      </button>
    </div>
    <div class="d-tabs">
      <button v-for="[k, label] in TABS" :key="k" class="d-tab" :aria-selected="String(dtab === k)" @click="$emit('dtab', k)">{{ label }}</button>
    </div>
    <div class="d-body">
      <template v-if="dtab === 'overview'">
        <div class="d-sec">基本信息</div>
        <dl class="kv">
          <dt>PID</dt><dd>{{ proc.pid }}</dd>
          <dt>用户</dt><dd>{{ proc.user }}</dd>
          <dt>状态</dt><dd><span class="st" :class="proc.state"><i></i>{{ STATE_TXT[proc.state] }} {{ STATE_LABEL[proc.state] }}</span></dd>
          <dt>启动时间</dt><dd>{{ proc.start }}</dd>
          <dt>Nice</dt><dd>{{ proc.ni }}</dd>
          <dt>CPU</dt><dd>{{ proc.cpu.toFixed(1) }}%</dd>
          <dt>内存</dt><dd>{{ proc.mem.toFixed(1) }}% ({{ fmtRes(proc.res) }})</dd>
          <dt>CPU 时间</dt><dd>{{ fmtTime(proc.cpuTime) }}</dd>
          <dt>线程数</dt><dd>{{ proc.threads }}</dd>
          <dt>监听端口</dt><dd>{{ proc.port != null ? ':' + proc.port : '无' }}</dd>
        </dl>
        <div class="d-sec">完整命令</div>
        <div class="mono-list">{{ proc.cmd }}</div>
      </template>
      <template v-else>
        <div class="d-sec">{{ { threads: '线程 (' + proc.threads + ')', fds: '文件描述符', net: '网络连接', log: '最近日志' }[dtab] }}</div>
        <div v-if="loading" class="mono-list">加载中…</div>
        <div v-else-if="error" class="mono-list" style="color:var(--action-destructive)">{{ error }}</div>
        <div v-else class="mono-list" :class="{ 'log-body': dtab === 'log' }">{{ body }}</div>
      </template>
    </div>
    <div class="d-actions">
      <button class="btn" :disabled="proc.state === 'stop' || proc.state === 'dead'" @click="$emit('stop')">暂停 (SIGSTOP)</button>
      <button class="btn" :disabled="proc.state !== 'stop'" @click="$emit('cont')">恢复 (SIGCONT)</button>
      <button class="btn" @click="$emit('renice')">调整优先级</button>
      <button class="btn btn-danger" :disabled="proc.state === 'dead'" @click="$emit('kill')">终止</button>
    </div>
  </aside>
</template>
