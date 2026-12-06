/* 数据层: Wails v3 生成绑定, 纯浏览器 vite dev 回退 mock。
   判定: 非http(s)协议(打包后 wails:// 等)必是 wails 环境; 否则用一次 Stats() 探测,
   后端不可达则整会话走 mock (仅影响浏览器 dev, 打包应用不受影响)。 */
import * as mock from './mock'
import * as bindings from '../bindings/kit-proc'

const app = bindings.App

let probe = null
function hasWails() {
  if (probe === null) {
    probe = location.protocol.startsWith('http')
      ? app.Stats().then(() => true, () => false)
      : Promise.resolve(true)
  }
  return probe
}

const via = (wailsFn, mockFn, ...args) => hasWails().then(ok => (ok ? wailsFn(...args) : mockFn(...args)))

export const List = () => via(app.List, mock.list)
export const Ports = () => via(app.Ports, mock.ports)
export const Stats = () => via(app.Stats, mock.stats)
export const Signal = (pids, sig) => via(app.Signal, mock.signal, pids, sig)
export const Renice = (pid, nice) => via(app.Renice, mock.renice, pid, nice)
export const Detail = (pid, kind) => via(app.Detail, mock.detail, pid, kind)
