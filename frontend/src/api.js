/* 统一走 Wails 注入的 window.go.main.App；纯浏览器 vite dev 无 window.go 时回退 mock */
import * as mock from './mock'

const b = typeof window !== 'undefined' ? window.go?.main?.App : null

export const List = () => b ? b.List() : mock.list()
export const Ports = () => b ? b.Ports() : mock.ports()
export const Stats = () => b ? b.Stats() : mock.stats()
export const Signal = (pids, sig) => b ? b.Signal(pids, sig) : mock.signal(pids, sig)
export const Renice = (pid, nice) => b ? b.Renice(pid, nice) : mock.renice(pid, nice)
export const Detail = (pid, kind) => b ? b.Detail(pid, kind) : mock.detail(pid, kind)
