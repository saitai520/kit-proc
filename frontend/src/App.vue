<script setup>
import { ref, reactive, computed, onMounted, onBeforeUnmount, nextTick } from 'vue'
import { List, Ports, Stats, Signal, Renice } from './api'
import { STATE_TXT, fuzzyHits } from './format'
import StatsBar from './components/StatsBar.vue'
import FilterChips from './components/FilterChips.vue'
import ProcTable from './components/ProcTable.vue'
import TreeView from './components/TreeView.vue'
import DetailPane from './components/DetailPane.vue'
import KillModal from './components/KillModal.vue'
import ReniceModal from './components/ReniceModal.vue'
import HelpModal from './components/HelpModal.vue'
import Toast from './components/Toast.vue'
import UserDropdown from './components/UserDropdown.vue'

/* ===== UI state memory (localStorage, 同原型) ===== */
const UI_KEY = 'kit-proc-ui'
const SORT_KEYS = { pid: 1, user: 1, state: 1, ni: 1, cpu: 1, mem: 1, port: 1, res: 1, time: 1, cmd: 1 }
const view = ref('list'), sortKey = ref('cpu'), sortDir = ref(-1)
const filterQ = ref(''), filterUser = ref('all'), filterState = ref('all'), filterPort = ref(false)
const theme = ref(matchMedia('(prefers-color-scheme: light)').matches ? 'light' : 'dark')
const selPid = ref(null)
const marked = reactive(new Set())
let lastSel = null

function saveUI() {
  try { localStorage.setItem(UI_KEY, JSON.stringify({ view: view.value, sortKey: sortKey.value, sortDir: sortDir.value, filterQ: filterQ.value, filterUser: filterUser.value, filterState: filterState.value, filterPort: filterPort.value, theme: theme.value, selPid: selPid.value })) } catch (e) {}
}
function loadUI() {
  try {
    const s = JSON.parse(localStorage.getItem(UI_KEY) || 'null')
    if (!s) return
    if (s.view === 'tree' || s.view === 'list') view.value = s.view
    if (SORT_KEYS[s.sortKey]) sortKey.value = s.sortKey
    if (s.sortDir === 1 || s.sortDir === -1) sortDir.value = s.sortDir
    if (typeof s.filterQ === 'string') filterQ.value = s.filterQ
    if (typeof s.filterUser === 'string') filterUser.value = s.filterUser
    if (STATE_TXT[s.filterState]) filterState.value = s.filterState
    if (typeof s.filterPort === 'boolean') filterPort.value = s.filterPort
    if (s.theme === 'light' || s.theme === 'dark') theme.value = s.theme
    if (Number.isInteger(s.selPid)) selPid.value = s.selPid
  } catch (e) {}
}
loadUI()
document.documentElement.dataset.theme = theme.value
function toggleTheme() {
  theme.value = theme.value === 'dark' ? 'light' : 'dark'
  document.documentElement.dataset.theme = theme.value
  saveUI()
}

/* ===== data ===== */
const procs = ref([])
const portsMap = ref(null) // null = 尚未加载过
const stats = ref({ cpu: 0, mem: 0, swap: -1, load1: 0, load5: 0, load15: 0, uptimeSec: 0 })
const searchEl = ref(null)
const userOpen = ref(false)
const dtab = ref('overview')
const kill = reactive({ open: false, targets: [] })
const renice = reactive({ open: false, pid: null })
const helpOpen = ref(false)
let lastFocus = null

/* Ports 结果优先于 List 的单 port 字段 */
const procsView = computed(() => procs.value.map(p => ({
  ...p,
  port: portsMap.value === null ? (p.port > 0 ? p.port : null) : (portsMap.value[String(p.pid)]?.[0] ?? null),
})))

const qLow = computed(() => filterQ.value.toLowerCase())
const subHit = p => { const q = qLow.value; return String(p.pid).includes(q) || p.user.includes(q) || p.cmd.toLowerCase().includes(q) || (p.port != null && String(p.port).includes(q)) }
/* 子串命中即关闭模糊降级: 打到精确子串时结果立刻收敛 */
const fuzzyOn = computed(() => qLow.value !== '' && !procsView.value.some(subHit))
const rows = computed(() => {
  const q = qLow.value
  return procsView.value.filter(p => {
    if (filterUser.value !== 'all' && p.user !== filterUser.value) return false
    if (filterState.value !== 'all' && p.state !== filterState.value) return false
    if (filterPort.value && p.port == null) return false
    if (q && !(subHit(p) || (fuzzyOn.value && fuzzyHits(p.cmd, q)))) return false
    return true
  }).sort((a, b) => {
    const va = a[sortKey.value], vb = b[sortKey.value]
    if (va == null) return 1
    if (vb == null) return -1
    if (typeof va === 'string') return va.localeCompare(vb) * -sortDir.value
    return (va - vb) * sortDir.value
  })
})
const users = computed(() => ['all', ...new Set(procsView.value.map(p => p.user))])
const selProc = computed(() => selPid.value == null ? null : procsView.value.find(x => x.pid === selPid.value))
const runCount = computed(() => rows.value.filter(p => p.state === 'run').length)
const SORT_NAME = { pid: 'PID', user: '用户', state: '状态', ni: 'NI', cpu: 'CPU', mem: '内存', port: '端口', res: '常驻内存', time: 'CPU 时间', cmd: '命令' }

/* ===== toast ===== */
const toast = reactive({ show: false, ok: true, msg: '' })
let toastT = null
function showToast(msg, ok = true) {
  toast.show = true; toast.ok = ok; toast.msg = msg
  clearTimeout(toastT)
  toastT = setTimeout(() => { toast.show = false }, 2600)
}

/* ===== polling ===== */
let timer = null, tickCount = 0
async function tick() {
  try { procs.value = await List() } catch (e) { /* 轮询失败静默保留上次数据 */ }
  try { stats.value = await Stats() } catch (e) {}
  if (tickCount++ % 5 === 0) Ports().then(pp => { portsMap.value = pp }).catch(() => {})
}

/* ===== modal helpers ===== */
function closeModal(name) {
  if (name === 'kill') kill.open = false
  else if (name === 'renice') renice.open = false
  else helpOpen.value = false
  if (lastFocus) { lastFocus.focus(); lastFocus = null }
}

/* ===== signals ===== */
function applySignalLocal(pids, sig) {
  for (const pid of pids) {
    const p = procs.value.find(x => x.pid === pid)
    if (!p) continue
    if (sig === 'SIGKILL' || sig === 'SIGTERM') { p.state = 'dead'; p.cpu = 0 }
    else if (sig === 'SIGSTOP') p.state = 'stop'
    else if (sig === 'SIGCONT' && p.state === 'stop') p.state = 'sleep'
  }
}
async function sendSignal(pids, sig, okMsg) {
  try { await Signal(pids, sig) }
  catch (e) { showToast(String(e?.message || e), false); return false }
  applySignalLocal(pids, sig)
  if (okMsg) showToast(okMsg)
  return true
}
function confirmKill(pids) {
  if (!pids.length) { showToast('请先选择要终止的进程', false); return }
  lastFocus = document.activeElement
  kill.targets = pids; kill.open = true
}
async function onKillConfirm(sig) {
  if (!(await sendSignal(kill.targets, sig))) return
  kill.open = false
  if (lastFocus) { lastFocus.focus(); lastFocus = null }
  showToast('信号 ' + sig + ' 已发送至 ' + kill.targets.length + ' 个进程')
  if (sig === 'SIGKILL' || sig === 'SIGTERM') { marked.clear(); selPid.value = null }
}
function openRenice(pids) {
  if (!pids.length) { showToast('请先选择要调整的进程', false); return }
  lastFocus = document.activeElement
  renice.pid = pids[0]; renice.open = true
}
async function onReniceConfirm(v) {
  try { await Renice(renice.pid, v) }
  catch (e) { showToast(String(e?.message || e), false); return }
  const p = procs.value.find(x => x.pid === renice.pid)
  if (p) p.ni = v
  showToast('PID ' + renice.pid + ' 的 Nice 值已调整为 ' + v)
  renice.open = false
  if (lastFocus) { lastFocus.focus(); lastFocus = null }
}

/* ===== interactions ===== */
function onSearch(e) { filterQ.value = e.target.value.trim(); saveUI() }
function onSort(k) {
  if (sortKey.value === k) sortDir.value = -sortDir.value
  else { sortKey.value = k; sortDir.value = (k === 'cpu' || k === 'mem' || k === 'res' || k === 'time') ? -1 : 1 }
  saveUI()
}
function switchView(v) { view.value = v; saveUI() }
function selectFromList(pid) { selPid.value = pid; lastSel = pid; saveUI() }
function selectFromTree(pid) { selPid.value = pid; lastSel = pid; dtab.value = 'overview'; saveUI() }
function clearFilters() {
  filterQ.value = ''; if (searchEl.value) searchEl.value.value = ''
  filterUser.value = 'all'; filterState.value = 'all'; filterPort.value = false
  saveUI()
}
function focusRow(pid) { nextTick(() => { document.querySelector('tr[data-pid="' + pid + '"]')?.focus() }) }
function manualRefresh() { tick(); showToast('已刷新进程数据') }

/* ===== keyboard (与原型同层级的 Esc / 加速器) ===== */
function onKey(e) {
  if (e.key === 'Tab') {
    const open = document.querySelector('.overlay')
    if (!open) return
    const f = [...open.querySelectorAll('button,input')].filter(el => !el.disabled)
    if (!f.length) return
    const first = f[0], last = f[f.length - 1]
    if (e.shiftKey && document.activeElement === first) { e.preventDefault(); last.focus() }
    else if (!e.shiftKey && (document.activeElement === last || !open.contains(document.activeElement))) { e.preventDefault(); first.focus() }
    return
  }
  if (e.key === 'Escape') {
    if (kill.open) { closeModal('kill'); return }
    if (renice.open) { closeModal('renice'); return }
    if (helpOpen.value) { closeModal('help'); return }
    if (document.activeElement === searchEl.value) { clearSearch(); searchEl.value.blur(); return }
    if (userOpen.value) { userOpen.value = false; return }
    if (selProc.value) { selPid.value = null; saveUI(); return }
    return
  }
  if (e.target.tagName === 'INPUT') return
  if (e.key === '/') { e.preventDefault(); searchEl.value.focus(); return }
  if (e.key === '?') { lastFocus = document.activeElement; helpOpen.value = true; return }
  if (e.key === '1') { switchView('list'); return }
  if (e.key === '2') { switchView('tree'); return }
  const targets = marked.size ? [...marked] : selPid.value != null ? [selPid.value] : []
  if (view.value !== 'list') {
    /* 树视图下信号快捷键作用于选中节点 */
    if (e.key === 'k' || e.key === 'K') { confirmKill(targets); return }
    if (e.key === 'p' || e.key === 'P') { if (targets.length) sendSignal(targets, 'SIGSTOP', '已暂停 ' + targets.length + ' 个进程'); return }
    if (e.key === 'r' || e.key === 'R') { if (targets.length) sendSignal(targets, 'SIGCONT', '已恢复 ' + targets.length + ' 个进程'); return }
    if (e.key === 'n' || e.key === 'N') { openRenice(targets); return }
    return
  }
  const rs = rows.value
  const idx = rs.findIndex(p => p.pid === selPid.value)
  if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
    e.preventDefault()
    const n = e.key === 'ArrowDown' ? Math.min(rs.length - 1, idx + 1) : Math.max(0, idx - 1)
    selPid.value = rs[Math.max(0, n)].pid; lastSel = selPid.value; saveUI()
    focusRow(selPid.value)
    return
  }
  if (e.key === 'Enter' && idx >= 0) {
    if (selPid.value === rs[idx].pid) { selPid.value = null }
    else { selPid.value = rs[idx].pid; dtab.value = 'overview' }
    saveUI(); return
  }
  if (e.key === 'Enter' && idx < 0 && lastSel && rs.some(p => p.pid === lastSel)) {
    selPid.value = lastSel; dtab.value = 'overview'; saveUI(); return
  }
  if (e.key === ' ' && idx >= 0) {
    e.preventDefault()
    const p = rs[idx]
    if (marked.has(p.pid)) marked.delete(p.pid); else marked.add(p.pid)
    return
  }
  if (e.key === 'k' || e.key === 'K') { confirmKill(targets); return }
  if (e.key === 'p' || e.key === 'P') { if (targets.length) sendSignal(targets, 'SIGSTOP', '已暂停 ' + targets.length + ' 个进程'); return }
  if (e.key === 'r' || e.key === 'R') { if (targets.length) sendSignal(targets, 'SIGCONT', '已恢复 ' + targets.length + ' 个进程'); return }
  if (e.key === 'n' || e.key === 'N') { openRenice(targets); return }
}
function clearSearch() { if (searchEl.value) searchEl.value.value = ''; filterQ.value = ''; saveUI() }

function onDocClick(e) {
  if (!e.target.closest('#user-dd') && !e.target.closest('#user-btn')) userOpen.value = false
}

onMounted(() => {
  window.addEventListener('keydown', onKey)
  document.addEventListener('click', onDocClick)
  tick()
  timer = setInterval(tick, 2000)
})
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKey)
  document.removeEventListener('click', onDocClick)
  clearInterval(timer)
})
</script>

<template>
  <header class="hdr">
    <span class="brand"><b>kit</b>-proc</span>
    <nav class="tabs" role="tablist" aria-label="视图">
      <button class="tab" role="tab" :aria-selected="String(view === 'list')" :tabindex="view === 'list' ? 0 : -1" @click="switchView('list')">进程列表</button>
      <button class="tab" role="tab" :aria-selected="String(view === 'tree')" :tabindex="view === 'tree' ? 0 : -1" @click="switchView('tree')">进程树</button>
    </nav>
    <div class="hdr-actions">
      <div class="search">
        <svg viewBox="0 0 24 24"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>
        <input ref="searchEl" id="search" type="search" placeholder="搜索 PID / 用户 / 命令 / 端口 (命令支持模糊)" aria-label="搜索进程(支持 PID、用户、命令、端口, 命令支持模糊匹配)" :value="filterQ" @input="onSearch">
        <span class="s-hint" aria-hidden="true">/</span>
      </div>
      <UserDropdown :users="users" :filter-user="filterUser" :open="userOpen" @toggle="userOpen = !userOpen" @select="u => { filterUser = u; userOpen = false; saveUI() }" />
      <button class="btn" :aria-label="theme === 'dark' ? '切换到浅色主题' : '切换到深色主题'" @click="toggleTheme">
        <svg v-if="theme === 'dark'" viewBox="0 0 24 24"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/></svg>
        <svg v-else viewBox="0 0 24 24"><path d="M21 12.8A9 9 0 1 1 11.2 3 7 7 0 0 0 21 12.8Z"/></svg>
      </button>
      <button class="btn" aria-label="刷新进程列表" @click="manualRefresh">
        <svg viewBox="0 0 24 24"><path d="M21 12a9 9 0 1 1-2.64-6.36"/><path d="M21 3v6h-6"/></svg>
        <span class="hidemb">刷新</span>
      </button>
      <button class="btn" aria-label="帮助" @click="lastFocus = document.activeElement; helpOpen = true">
        <svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="10"/><path d="M9.1 9a3 3 0 0 1 5.8 1c0 2-3 3-3 3"/><path d="M12 17h.01"/></svg>
      </button>
    </div>
  </header>

  <StatsBar :stats="stats" />
  <FilterChips :filter-state="filterState" :filter-port="filterPort" :total="rows.length" :run="runCount" :marked="marked.size" @change="s => { filterState = s; saveUI() }" @toggle-port="() => { filterPort = !filterPort; saveUI() }" />

  <main class="main">
    <section class="master">
      <div v-show="view === 'list'" role="tabpanel" aria-label="进程列表视图" style="flex:1;display:flex;flex-direction:column;min-height:0">
        <ProcTable :rows="rows" :sel-pid="selPid" :sort-key="sortKey" :sort-dir="sortDir" :marked="marked" :q="filterQ" :fuzzy="fuzzyOn" @sort="onSort" @select="selectFromList" @clear="clearFilters" />
      </div>
      <div v-show="view === 'tree'" role="tabpanel" aria-label="进程树视图" style="flex:1;overflow:auto">
        <TreeView :procs="procsView" :sel-pid="selPid" @select="selectFromTree" />
      </div>
    </section>
    <DetailPane :proc="selProc" :dtab="dtab" @close="selPid = null; saveUI()" @dtab="k => dtab = k"
      @kill="confirmKill([selPid])"
      @stop="sendSignal([selPid], 'SIGSTOP', '已暂停 PID ' + selPid)"
      @cont="sendSignal([selPid], 'SIGCONT', '已恢复 PID ' + selPid)"
      @renice="openRenice([selPid])" />
  </main>

  <footer class="ftr">
    <span><span class="key">↑↓</span>选择</span>
    <span><span class="key">Enter</span>详情</span>
    <span><span class="key">Space</span>标记</span>
    <span class="hidemb"><span class="key">K</span>终止</span>
    <span class="hidemb"><span class="key">N</span>优先级</span>
    <span class="hidemb"><span class="key">/</span>搜索</span>
    <span class="hidemb"><span class="key">?</span>帮助</span>
    <span class="grow">{{ rows.length }} 进程 · 排序: {{ SORT_NAME[sortKey] }}</span>
  </footer>

  <KillModal v-if="kill.open" :procs="procsView" :targets="kill.targets" @confirm="onKillConfirm" @cancel="closeModal('kill')" />
  <ReniceModal v-if="renice.open" :proc="procsView.find(x => x.pid === renice.pid)" @confirm="onReniceConfirm" @cancel="closeModal('renice')" />
  <HelpModal v-if="helpOpen" @close="closeModal('help')" />
  <Toast :toast="toast" />
</template>
