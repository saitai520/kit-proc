/* 浏览器 fallback mock：数据表移植自原型 index.html，每次 list()/stats() 做 2s 量级微扰动 */
const PPID = { 455: 401, 461: 455, 470: 455, 601: 401, 615: 601, 622: 601, 701: 401, 715: 701, 720: 701, 733: 915, 741: 401, 915: 901, 1002: 915, 1044: 1049 }
const PORT = { 512: 80, 513: 80, 520: 5432, 521: 5432, 522: 5432, 530: 6379, 541: 3306, 601: 3000, 615: 5173, 622: 8100, 802: 53, 901: 22, 1044: 18080 }
const BASE = [
  [1, 'root', 'run', -20, 0.0, 0.1, 15200, '/sbin/launchd', 65432],
  [88, 'root', 'sleep', 0, 0.0, 0.2, 24300, '/usr/libexec/logd', 9821],
  [141, 'root', 'sleep', 0, 0.1, 0.3, 38100, '/usr/libexec/configd', 21340],
  [203, 'explore', 'sleep', 0, 0.0, 0.4, 51200, '/usr/sbin/cfprefsd', 1876],
  [268, 'root', 'sleep', -10, 0.0, 0.2, 28700, '/usr/libexec/SecurityAgent', 4210],
  [312, 'root', 'sleep', 0, 0.2, 0.5, 68400, '/usr/libexec/opendirectoryd', 54320],
  [401, 'explore', 'run', 0, 1.8, 1.2, 158000, '/Applications/iTerm.app/Contents/MacOS/iTerm2', 945300],
  [455, 'explore', 'sleep', 0, 0.3, 2.1, 271000, '/Applications/Chrome.app/Contents/MacOS/Chrome', 1204830],
  [461, 'explore', 'sleep', 0, 0.9, 1.8, 232000, '/Applications/Chrome.app Helper (Renderer)', 890210],
  [470, 'explore', 'sleep', 0, 0.4, 1.1, 148000, '/Applications/Chrome.app Helper (GPU)', 320400],
  [512, 'www-data', 'sleep', 0, 0.6, 0.8, 104000, 'nginx: worker process', 453200],
  [513, 'www-data', 'sleep', 0, 0.5, 0.8, 101000, 'nginx: worker process', 441800],
  [520, 'postgres', 'sleep', 0, 0.7, 3.2, 412000, 'postgres: checkpointer', 1204500],
  [521, 'postgres', 'sleep', 0, 0.2, 2.9, 376000, 'postgres: background writer', 986200],
  [522, 'postgres', 'run', 0, 2.4, 3.0, 389000, 'postgres: walwriter', 1102300],
  [530, 'redis', 'sleep', 0, 1.1, 1.5, 196000, 'redis-server *:6379', 2041800],
  [541, 'mysql', 'sleep', 0, 0.9, 4.8, 618000, 'mysqld --defaults-file=/etc/my.cnf', 1820400],
  [601, 'explore', 'run', 5, 12.6, 2.4, 310000, '/usr/local/bin/node dev-server.js', 452100],
  [615, 'explore', 'run', 10, 8.3, 1.9, 246000, 'vite build --watch', 384500],
  [622, 'explore', 'sleep', 0, 0.8, 1.4, 182000, '/usr/local/bin/python3 worker.py', 921400],
  [630, 'explore', 'wait', 0, 3.1, 0.6, 82000, 'mds_stores', 145200],
  [644, 'root', 'sleep', 0, 0.1, 0.3, 44200, '/usr/libexec/diskarbitrationd', 28410],
  [701, 'explore', 'run', 0, 4.2, 3.8, 492000, '/Applications/Cursor.app/Contents/MacOS/Cursor', 1892300],
  [715, 'explore', 'sleep', 0, 1.2, 2.2, 284000, 'Cursor Helper (PluginHost)', 640200],
  [720, 'explore', 'sleep', 0, 2.1, 3.1, 402000, 'Cursor Helper (Renderer)', 1240800],
  [733, 'explore', 'dead', 0, 0.0, 0.0, 0, 'go build -o kit-proc ./cmd/kit-proc', 15230],
  [741, 'explore', 'stop', 19, 0.0, 0.5, 68000, 'tail -f /var/log/system.log', 8210],
  [802, 'systemd+', 'sleep', 0, 0.2, 0.4, 52100, '/lib/systemd/systemd-resolved', 38240],
  [810, 'systemd+', 'sleep', 0, 0.1, 0.3, 41200, '/lib/systemd/systemd-timesyncd', 19280],
  [901, 'root', 'sleep', -5, 0.4, 0.9, 118000, '/usr/sbin/sshd -D', 421300],
  [915, 'explore', 'sleep', 0, 0.1, 0.2, 30100, 'sshd: explore@pts/2', 12480],
  [1002, 'explore', 'run', 0, 6.8, 1.7, 221000, '/usr/local/bin/go run ./main.go', 782400],
  [1044, 'explore', 'sleep', 0, 0.5, 1.0, 132000, 'docker-proxy -container-id a91f', 231400],
  [1049, 'root', 'run', 0, 1.9, 1.3, 168000, 'docker-containerd --config /etc/containerd', 640200],
  [1101, 'root', 'dead', 0, 0.0, 0.0, 0, 'cron', 320],
  [1108, 'root', 'sleep', 0, 0.0, 0.1, 18400, '/usr/sbin/cron -f', 4210],
]
let procs = BASE.map((r, i) => ({
  pid: r[0], user: r[1], state: r[2], ni: r[3], cpu: r[4] + Math.random() * 2, mem: r[5],
  res: r[6], cmd: r[7], cpuTime: r[8],
  threads: 2 + Math.floor(Math.random() * 24),
  port: PORT[r[0]] || 0,
  ppid: r[0] === 1 ? 0 : (PPID[r[0]] || 1),
  start: '12-06 09:' + String(10 + i).padStart(2, '0'),
}))
const byId = pid => procs.find(p => p.pid === pid)

function jitter() {
  let cpuSum = 0, memSum = 0
  for (const p of procs) {
    if (p.state === 'run') p.cpu = Math.max(0.1, Math.min(99, p.cpu + (Math.random() - .45) * 3))
    else if (p.state !== 'dead' && p.state !== 'stop') p.cpu = Math.max(0, Math.min(60, p.cpu + (Math.random() - .5) * 1.2))
    else p.cpu = 0
    cpuSum += p.cpu; memSum += p.mem
  }
  const cpuPct = Math.min(99, cpuSum / 4), memPct = Math.min(99, memSum)
  return { cpuPct, memPct, load1: cpuPct / 25 * 1.2, load5: cpuPct / 25, load15: cpuPct / 25 * 0.8 }
}

export const list = async () => { jitter(); return procs.map(p => ({ ...p })) }

export const ports = async () => {
  const out = {}
  for (const p of procs) if (p.port) out[String(p.pid)] = [p.port]
  return out
}

export const stats = async () => {
  const j = jitter()
  return { cpu: j.cpuPct, mem: j.memPct, swap: 12.4, load1: j.load1, load5: j.load5, load15: j.load15, uptimeSec: 654321 }
}

export const signal = async (pids, sig) => {
  for (const pid of pids) {
    const p = byId(pid)
    if (!p) continue
    if (sig === 'SIGKILL' || sig === 'SIGTERM') { p.state = 'dead'; p.cpu = 0 }
    else if (sig === 'SIGSTOP') p.state = 'stop'
    else if (sig === 'SIGCONT' && p.state === 'stop') p.state = 'sleep'
  }
}

export const renice = async (pid, nice) => { const p = byId(pid); if (p) p.ni = nice }

export const detail = async (pid, kind) => {
  const p = byId(pid)
  if (!p) throw new Error('进程 ' + pid + ' 不存在')
  if (kind === 'threads') {
    let h = ''
    const n = Math.min(p.threads, 12)
    for (let i = 0; i < n; i++) h += 'TID ' + (p.pid * 100 + i) + '  cpu ' + (Math.random() * p.cpu).toFixed(1) + '%  ' + (Math.random() > .8 ? 'running' : 'waiting') + '\n'
    if (p.threads > n) h += '... 其余 ' + (p.threads - n) + ' 个线程已折叠\n'
    return h
  }
  if (kind === 'fds') {
    return '0  pipe  → [pty]\n1  pipe  → [pty]\n2  pipe  → [pty]\n' +
      '3  sock  → 127.0.0.1:' + String(30000 + p.pid % 5000) + '\n' +
      '4  file  → /var/log/' + p.cmd.split(' ')[0].split('/').pop() + '.log\n' +
      '5  file  → /tmp/' + p.pid + '.sock'
  }
  if (kind === 'conns') {
    return 'tcp  0.0.0.0:' + String(8000 + p.pid % 2000) + '   LISTEN\n' +
      'tcp  127.0.0.1:' + String(40000 + p.pid % 9000) + ' ↔ 10.0.0.3:5432  ESTABLISHED\n' +
      'udp  0.0.0.0:68        -'
  }
  if (kind === 'log') {
    const levels = ['info', 'info', 'warn', 'err']
    let h = ''
    for (let i = 6; i >= 0; i--) {
      const lv = levels[Math.floor(Math.random() * levels.length)]
      const msg = { info: 'request handled in ' + (2 + Math.random() * 40).toFixed(0) + 'ms', warn: 'retry attempt, upstream slow', err: 'connection refused, backing off' }[lv]
      h += '09:' + String(40 + i).padStart(2, '0') + ':' + String((i * 7) % 60).padStart(2, '0') + ' [' + lv.toUpperCase() + '] ' + msg + '\n'
    }
    return h
  }
  throw new Error('未知详情类型 ' + kind)
}
