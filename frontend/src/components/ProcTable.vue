<script setup>
import { fmtTime, fmtRes } from '../format'
defineProps({
  rows: { type: Array, required: true },
  selPid: { type: Number, default: null },
  sortKey: { type: String, required: true },
  sortDir: { type: Number, required: true },
  marked: { type: Object, required: true },
})
defineEmits(['sort', 'select', 'clear'])
const COLS = [
  ['pid', 'PID', ''], ['user', '用户', 'hidemb'], ['state', '状态', ''], ['ni', 'NI', 'hidemb'],
  ['cpu', 'CPU', ''], ['mem', '内存', ''], ['port', '端口', ''], ['res', '常驻内存', 'hidemb'],
  ['time', 'CPU 时间', 'hidemb'], ['cmd', '命令', ''],
]
</script>

<template>
  <div class="tblwrap">
    <table aria-label="进程列表">
      <thead>
        <tr>
          <th v-for="[k, label, cls] in COLS" :key="k" class="sortable" :class="cls" :title="k === 'res' ? '常驻内存(实际占用的物理内存)' : k === 'time' ? '进程自启动以来累计占用的 CPU 时间(时:分)' : undefined" @click="$emit('sort', k)">
            {{ label }} <span class="dir">{{ sortKey === k ? (sortDir < 0 ? '▼' : '▲') : '' }}</span>
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="p in rows" :key="p.pid" :data-pid="p.pid" tabindex="0" :aria-selected="String(p.pid === selPid)" @click="$emit('select', p.pid)">
          <td class="pid">{{ p.pid }}</td>
          <td class="user hidemb">{{ p.user }}</td>
          <td><span class="st" :class="p.state"><i></i>{{ { run: '运行 R', sleep: '睡眠 S', wait: '不可中断 D', stop: '已停止 T', dead: '僵尸 Z' }[p.state] }}</span></td>
          <td class="ni hidemb">{{ p.ni }}</td>
          <td class="cpu">{{ p.cpu.toFixed(1) }}<span class="cpubar"><i :class="p.cpu > 70 ? 'crit' : p.cpu > 40 ? 'hot' : ''" :style="{ width: Math.min(100, p.cpu) + '%' }"></i></span></td>
          <td class="mem">{{ p.mem.toFixed(1) }}%</td>
          <td :class="p.port != null ? 'port' : 'mute'">{{ p.port != null ? ':' + p.port : '-' }}</td>
          <td class="mute hidemb">{{ fmtRes(p.res) }}</td>
          <td class="mute hidemb">{{ fmtTime(p.cpuTime) }}</td>
          <td class="cmd">{{ p.cmd }} <span v-if="marked.has(p.pid)" style="color:var(--accent)">[已标记]</span></td>
        </tr>
      </tbody>
    </table>
    <div class="empty" v-if="!rows.length">
      <svg viewBox="0 0 24 24"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>
      <span>没有匹配的进程</span>
      <button class="btn" @click="$emit('clear')">清除过滤条件</button>
    </div>
  </div>
</template>
