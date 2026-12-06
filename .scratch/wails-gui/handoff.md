# 交接: kit-proc Wails GUI 版 (feat/wails-gui)

新会话从这里开始。目标: 用 Wails 把现有 Go 后端 + 原型前端合成桌面 GUI。要求快, 不重写、不引入前端框架。

## 现状 (2026-12-06)

- 分支 `feat/wails-gui`, 基于 main@b69b814 (TUI 版已完成并合入 main)
- 环境已有: Go 1.27.3, node v24.11.1/npm; **wails CLI 未安装** (第一步 `go install github.com/wailsapp/wails/v2/cmd/wails@latest`)
- 上一阶段的教训(务必吸收): TUI 版按"行为对齐"验收, 交互体验被用户否定("笨笨的, 操作不自然")。GUI 版必须以**交互自然**为验收标准: 鼠标可点一切(点行选中、点表头排序、点 chip/tab/按钮)、无隐藏快捷键依赖、刷新不卡顿(异步/事件推送, 不阻塞渲染)。

## 可复用资产 (核心: 后端已 100% 就绪)

1. `internal/proc/` — 纯 Go, 与 TUI 零耦合, 直接当 Wails 服务用:
   - `Source` 接口: `List() / Signal(pid,sig) / Renice(pid,nice) / Detail(pid,kind) / Ports() / SystemStats()`
   - `NewMockSource()` (36 个模拟进程, 信号语义与原型一致, 可注错) / `NewPSSource()` (macOS ps/lsof/sysctl/log show 实采)
   - `DetailKind`: Threads/Fds/Conns/Log; 端口解析、系统统计解析均带 fixture 黄金测试
   - 这层及其测试**一行都不用动**
2. `index.html` (943 行) — 就是前端, 交互/样式/键盘层齐全, 已过设计门禁。数据层可整体替换:
   - mock 数据: BASE 数组 + PPID/PORT 表 (约 index.html:540-700 区域) → 换成 Wails 绑定调用
   - `applySignal(pids,sig)` (:700) → 调后端 Signal; UI 记忆 localStorage saveUI/loadUI (:527-535) **保留不动**(GUI 下 localStorage 就是对的, 不要用 Go 存)
   - 事件: 全键盘快捷键、按钮 click、toast、弹窗, 全部保留

## 架构 (最短路径)

- `wails init -n kit-proc-gui -t vanilla` (原生 JS 模板, 别选 vue/react), 把现有 `internal/proc` 整包拷入新工程或以 git submodule/直接同仓多目录方式并入 — **推荐: 在本仓库根直接建 wails 工程** (go.mod 已存在, wails init 产物合并进去, main.go 换成 wails 运行入口, 原 TUI 入口保留为 `cmd/kit-proc-tui`)
- `app.go` 暴露绑定 (约 60 行):
  ```go
  func (a *App) List() []proc.Process        // 内部持有 Source, 启动时按 flag 选 Mock/PSSource
  func (a *App) Ports() map[int][]int
  func (a *App) SystemStats() proc.SystemStats
  func (a *App) Signal(pids []int, sig string) error   // 里面循环调 source.Signal, 收集部分失败
  func (a *App) Renice(pid int, nice int) error
  func (a *App) Detail(pid int, kind string) (string, error) // kind 映射 DetailKind
  ```
- 刷新: 前端 `setInterval(2000)` 轮询 List+SystemStats(后端这层本来就快, ps ~100ms, GUI 下可接受; 若要更顺可用 Wails events 从 Go 侧推, 备选, 不做首选)
- mock 模式: `wails dev` 时用 MockSource (环境变量 KIT_PROC_MOCK=1), 保证无权限也能开发

## 里程碑与工时 (越快越好路径)

| 阶段 | 内容 | 工时 |
|---|---|---|
| M0 | 装 wails CLI, init vanilla 模板, 工程并仓, hello world 跑通 | 1-2h |
| M1 | app.go 六个绑定 + Source 接线, 前端表格吃真实数据 (替换 BASE/applySignal) | 2-4h |
| M2 | 树/详情五分页(含日志)/端口搜索/系统统计条 接通 | 2-3h |
| M3 | 信号/renice/批量标记 走后端, 错误 toast 展示 | 1-2h |
| M4 | `wails build` 出 .app, 冒烟 (含日志分页真机对照 log show) | 1h |

**合计约 1-1.5 人日**到可演示; 风险集中在 M0 (wails CLI 首次安装/模板并仓) 和 M2 的日志分页 (log show 慢查询要 loading 态, 别阻塞 UI)。

## 明确不做 (省时)

- 不引入任何前端框架/构建链, 保持单文件 vanilla JS
- 不重写原型交互, 只替换数据层
- Linux 源不做 (远期拓展既有裁定); journalctl 分支原样保留
- 不做窗口记忆之外的 Go 侧持久化 (UI 记忆留 localStorage)

## 验收 (对齐上一阶段教训)

- 全部控件鼠标可点, 键盘层为加速器而非唯一入口
- 2s 刷新无可见卡顿 (杀 500 进程的真实系统上滚列表不掉帧感)
- `go test ./...` 全绿 (internal/proc 测试原样通过)
- 原型逐屏对照: 列表/树/详情五分页/三个弹窗/帮助 与 index.html 视觉一致
