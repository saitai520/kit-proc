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
/* 模糊(子序列)命中: 按顺序匹配 q 的每个字符, 返回命中的下标; 全部命中才有结果 */
export function fuzzyHits(text, q) {
  const lo = String(text).toLowerCase(), n = q.toLowerCase(), out = []
  let i = 0
  for (const ch of n) {
    i = lo.indexOf(ch, i)
    if (i < 0) return null
    out.push(i++)
  }
  return out
}
