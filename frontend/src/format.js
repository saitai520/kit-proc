export const STATE_LABEL = { run: 'R', sleep: 'S', wait: 'D', stop: 'T', dead: 'Z' }
export const STATE_TXT = { run: '运行', sleep: '睡眠', wait: '不可中断', stop: '已停止', dead: '僵尸' }
export const fmtTime = s => { const h = Math.floor(s / 3600), m = Math.floor(s % 3600 / 60); return h + ':' + String(m).padStart(2, '0') }
export const fmtRes = b => b >= 1048576 ? (b / 1048576).toFixed(1) + 'G' : (b / 1024).toFixed(1) + 'M'
export const shortCmd = cmd => cmd.split(' ')[0].split('/').pop()
