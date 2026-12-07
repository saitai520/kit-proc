export const STATE_LABEL = { run: 'R', sleep: 'S', wait: 'D', stop: 'T', dead: 'Z' }
export const STATE_TXT = { run: '运行', sleep: '睡眠', wait: '不可中断', stop: '已停止', dead: '僵尸' }
export const fmtTime = s => { const h = Math.floor(s / 3600), m = Math.floor(s % 3600 / 60); return h + ':' + String(m).padStart(2, '0') }
export const fmtRes = b => b >= 1048576 ? (b / 1048576).toFixed(1) + 'G' : (b / 1024).toFixed(1) + 'M'
export const shortCmd = cmd => cmd.split(' ')[0].split('/').pop()

/* 子串命中段: 返回 [起,止) 数组; 大小写不敏感 */
export function subHits(text, q) {
  if (!q) return []
  const lo = String(text).toLowerCase(), n = q.toLowerCase(), out = []
  for (let i = lo.indexOf(n); i >= 0; i = lo.indexOf(n, i + n.length)) out.push([i, i + n.length])
  return out
}
/* 模糊(子序列)命中: 间隙预算 max(2, len/3) — 匹配必须"紧凑", 长命令里散凑的不算 */
export function fuzzyHits(text, q) {
  const lo = String(text).toLowerCase(), n = q.toLowerCase()
  if (!n) return []
  const budget = Math.max(2, Math.floor(n.length / 3))
  let best = null, bestGaps = Infinity
  for (let s = lo.indexOf(n[0]); s >= 0; s = lo.indexOf(n[0], s + 1)) {
    const out = [s]
    let i = s + 1, gaps = 0, ok = true
    for (let k = 1; k < n.length; k++) {
      const j = lo.indexOf(n[k], i)
      if (j < 0) { ok = false; break }
      gaps += j - i
      out.push(j); i = j + 1
    }
    if (ok && gaps <= budget && gaps < bestGaps) { best = out; bestGaps = gaps }
  }
  return best
}
