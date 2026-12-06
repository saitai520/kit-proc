# Spiral Plan: kit-proc Go TUI(前端→后端螺旋)

Spec: `.scratch/go-bubbletea-port/feasibility.md` + `issues/*.md`(ticket 01-10 为需求源)。

## Global Constraints

- TDD: 红先于绿, 一切片一循环; 测试只写在已确认接缝上(seams 见下)
- 每张 ticket 对应 issue 文件验收清单, 全部勾选才算完成
- 数据源必须隐藏在 `internal/proc` 接口后; UI 全程用 mock 源开发与测试(前端先行), 真实源最后接入
- 冒烟命令: `go build ./... && go test ./...`; 提交信息中文, 结尾署名行按仓库惯例(Co-Authored-By: Claude Opus 5.5)
- YAGNI: 不做 ticket 外的功能; bubbletea v1 稳定线

## 确认接缝(Seams)

1. `internal/proc.Source` 接口(List/Signal/Renice/Stats 等) + MockSource: UI 与逻辑全部测试打在此接缝; 捕捉业务行为, 不捕捉真实 OS 行为
2. Bubble Tea Model 的 Update/View(teatest 驱动按键、断言渲染输出): 捕捉键盘交互与视图状态机; 不捕捉真实终端视觉效果
3. `internal/ui` 纯函数(过滤/排序/树构建): 捕捉核心逻辑; 不捕捉渲染
4. macOS 数据源: 用 ps/lsof 输出的 fixture 字符串做解析黄金测试; 不捕捉活系统差异
5. `internal/store` 持久化: 临时目录读写回环; 不捕捉配置目录真实路径

## Tasks(螺旋序, 前端→后端)

### Task 1: Ticket 01(前半) — 模块骨架 + proc 接口 + MockSource + 十列表格 UI

需求源: `.scratch/go-bubbletea-port/issues/01-scaffold-real-procsource.md`(本期只做 mock 数据源, 真实 ps 采样在 Task 7 接入; 该 issue 中"真实/差分采样"相关验收留待 Task 7)。

要求:
- go module(`kit-proc`), 目录: `cmd/kit-proc`(入口) / `internal/proc`(Source 接口 + Process 结构 + MockSource) / `internal/ui`(Bubble Tea model + lipgloss 样式包)
- Process 字段覆盖十列渲染所需: PID/User/State(CPU 占用枚举 run/sleep/wait/stop/dead)/NI/CPU%/Mem%/Port(可空)/Res(字节)/CPUTime(秒)/Cmd; MockSource 内置 36 条与原型一致的模拟进程(参考 index.html 内 BASE 数组的形态, 含 ppid/port 便于后续 ticket)
- 表格 UI: 十列齐(端口列本期可为占位符), CJK 双宽与长命令按显示宽度截断, 表头常驻, 选中高亮暂可用方向键移动光标行(完整选择交互在 Task 3), q/Ctrl+C 退出
- 终端 resize 自适应(WindowSizeMsg), 不 panic
- 测试接缝: proc.Source + MockSource(接口行为), internal/ui 纯函数(列宽/截断计算), teatest 断言渲染输出含表头与数据行、q 退出
- 冒烟: `go build ./... && go test ./...` 全绿

### Task 2: Ticket 02 — 排序 + 主搜索 + 状态过滤 + 用户过滤下拉

需求源: `issues/02-sort-search-statefilter.md`。阻塞: Task 1。
要点: 纯函数接缝实现 filterSort(过滤/排序合一, 无端口空值排末尾); `/` 聚焦搜索(textinput 实时过滤), 用户下拉(自研轻量浮层, 单选/回全部), 状态过滤循环键; 空态提示+清除; 页脚状态行(N 进程 · 运行数 · 排序键)。

### Task 3: Ticket 03 — 行选择 + 详情概览面板 + Esc 分层

需求源: `issues/03-select-detail-overview.md`。阻塞: Task 1。
要点: Enter 开/关右侧详情面板(基本信息+完整命令), 按状态禁用操作入口; Esc 分层: 弹窗→面板→清搜索; 刷新后选中与焦点保持。

### Task 4: Ticket 06 — 进程树视图

需求源: `issues/06-tree-view.md`。阻塞: Task 1。
要点: 按 ppid 构建树(MockSource 数据含真实祖先), ├─ └─ 缩进前缀, 环与孤儿安全(父不在表则落根, 防死循环); 树中可选节点开详情; 视图切换键保留选中与过滤语义。

### Task 5: Ticket 04 — 信号确认 + renice + EPERM

需求源: `issues/04-signals-renice.md`。阻塞: Task 3。
要点: Source 接口扩展 Signal(pid,sig)/Renice(pid,n) 返回 error; MockSource 可注入失败(EPERM 场景); k 弹确认框(SIGTERM/SIGKILL 危险标记/SIGHUP), P/R 快捷键, renice 输入校验(-20..19 整数, 非法行内报错), 页脚错误消息; 模态期间键盘限域。

### Task 6: Ticket 05 — 批量标记 + 群发

需求源: `issues/05-batch-mark-signals.md`。阻塞: Task 5。
要点: Space 切换标记(列表内联标识+计数行), K/P/R/N 优先标记集合、无标记回退选中, 确认框表述批量数量, 进程终止后自动清标记。

### Task 7: Ticket 01(后半) — macOS 真实数据源接入

需求源: `issues/01-scaffold-real-procsource.md` 剩余验收(真实采样/差分)。阻塞: Task 1(接口)。
要点: internal/proc 新增 ps 采集实现: `ps -axo pid,user,state,ni,pcpu,pmem,rss,time,command` 输出 fixture 黄金测试(接缝 4); CPU% 用两次快照差分; 差分周期 2s(tick 驱动); 默认源为真实源, MockSource 保留给测试与 `-mock` 标志; EPERM 等错误通道打通。

### Task 8: Ticket 10 — 资源统计条 + 帮助 + 页脚提示 + 手动刷新 + 色彩降级

需求源: `issues/10-stats-strip-chrome.md`。阻塞: Task 7(真实数据)。
要点: Source 接口扩展 SystemStats(CPU/Mem/Swap/Load/Uptime); macOS 用 sysctl/vm_stat 输出 fixture 黄金测试; ? 帮助浮层(覆盖全部实际快捷键, 按视图区分); 页脚按键提示随视图切换; 手动刷新键+反馈; termenv 色彩检测, 16/256/真彩/无色四档渲染验收。

### Task 9: Ticket 07 — 详情深分页(线程/fd/网络)

需求源: `issues/07-detail-deep-tabs.md`。阻塞: Task 3。
要点: 慢源(lsof)仅在首次打开分页时查询+缓存, 不阻塞 2s 刷新循环(异步 Cmd); 加载中状态; lsof 输出 fixture 黄金测试; 失败(权限/超时)分页内文案呈现。

### Task 10: Ticket 08 — 端口列 + 端口搜索

需求源: `issues/08-port-column-search.md`。阻塞: Task 2, Task 7。
要点: 端口→PID 映射(macOS lsof 懒加载/降频), 端口列渲染(空值占位+排序置底已具), 主搜索匹配端口, 与详情/树一致; 性能: 端口获取不阻塞刷新循环。

### Task 11: Ticket 09 — UI 记忆持久化

需求源: `issues/09-ui-state-persistence.md`。阻塞: Task 2, Task 3, Task 6。
要点: internal/store(临时目录回环测试, 接缝 5): 视图/排序/过滤/用户/选中六态读写 os.UserConfigDir 下单文件; 逐项校验非法回退; 存储不可用降级; 清除过滤同步清记忆。

### Task 3: Ticket 03 — 行选择 + 详情概览面板 + Esc 分层

需求源: `issues/03-select-detail-overview.md`。阻塞: Task 1。
要点: Enter 开/关右侧详情面板(基本信息+完整命令), 按状态禁用操作入口; Esc 分层: 弹窗→面板→清搜索; 2s(mock 源内部 tick 或手动脉冲)刷新后选中与焦点保持。

## 远期(本期不做)

- Linux /proc 数据源; 详情日志分页(已裁定舍弃, 见 feasibility.md)
