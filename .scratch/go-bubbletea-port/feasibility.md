# 技术可行性报告: 用 Go + Bubble Tea 将 kit-proc 原型落地为终端 TUI

> 评估日期: 2026-12-06。评估对象: `index.html`(单文件 HTML 产品原型)。范围: 技术可行性, 不含实现。

**结论先行**: 总体可行, 无阻断性障碍。原型约 85% 功能可 1:1 映射到 Bubble Tea 体系, 约 10% 需自研小组件, 约 5% 属 Web 特性需降级或舍弃。

## 一、技术栈对位

| 原型模块 | Web 实现 | TUI 对应方案 | 可行性 |
|---|---|---|---|
| 整体布局(header/主区/详情/页脚) | CSS flex | lipgloss JoinVertical/JoinHorizontal + 宽度计算 | 直接映射 |
| 进程表格 | table + sticky header | bubbles table: 自带列定义、光标行选中、表头常驻 | 直接映射 |
| 排序 | 点击表头 | 纯数据层操作; 表头渲染排序箭头字符 | 直接映射 |
| 搜索过滤 | input 事件 | bubbles textinput + 每次按键触发 Msg 重过滤 | 直接映射 |
| 用户下拉 | 自研 listbox | bubbles list 或自研轻量浮层(lipgloss Place 定位) | 小量自研 |
| 状态过滤 chip | 一行按钮 | 一行 styled key(数字键或 f 键循环) | 直接映射 |
| 进程树 | 手写 ASCII 树 | 直接输出 ├─ └─ 文本行 | 直接映射 |
| 详情面板 5 分页 | aside + tabs | bubbles viewport + 自绘 tab 行 | 直接映射 |
| 信号确认/renice 弹窗 | overlay modal | 模态 = 切换 focus 分支 + lipgloss 居中盒 | 直接映射 |
| 焦点陷阱/焦点环 | CSS focus + JS trap | 不需要, 单事件循环天然解决 | 免费获得 |
| Toast 反馈 | fixed toast | 页脚状态行瞬时消息(htop 惯例) | 直接映射(形式升级) |
| 键盘快捷键 | document keydown | key.Map(KeyMap), 全部快捷键一等公民 | 直接映射(更强) |
| 实时资源条 | setInterval 2s | tea.Tick 定时 Msg, 零差异 | 直接映射 |
| UI 记忆 | localStorage | 文件持久化(~/.config/kit-proc/ui.json, os.UserConfigDir) | 直接映射(换介质) |
| 8 交互态 | CSS states | 子集适用: selected/cursor/disabled/loading 有; hover 默认不存在 | 部分降级 |
| 主题/对比度门禁 | WCAG 门禁 | lipgloss AdaptiveColor; 终端色彩分档(truecolor/256/16/无色) termenv 检测 | 需重新定义验收标准 |
| 图标(lucide SVG) | 内联 SVG | Unicode 符号或 Nerd Font(可选降级 ASCII) | 降级 |
| 动效 | CSS transition | TUI 无补间; progress bubble 自带动画, 其余即时刷新 | 舍弃(genre 正确) |
| 响应式 280-951px | 媒体查询 | tea.WindowSizeMsg 按列数重排; 列按宽度裁剪; 移动端语境不存在 | 重新定义 |

## 二、Web 原型无法照搬、需重新设计的部分

1. hover 态与鼠标: 默认无。可开 tea.WithMouseCellMotion() 作可选增强, 键盘为主。
2. 样式体系: CSS token 层 → lipgloss 常量包(internal/ui/style); WCAG 门禁不适用, 验收改为 16/256/truecolor/无色四档渲染可读。
3. color-mix 半透明选中背景: lipgloss 无 alpha 混合, 用反色/Faint/自定义前后景对。
4. 触屏/折叠屏: 无对应物, 明确出栈。

## 三、数据层: 原型模拟 → 真实系统(工作量大头)

| 能力 | Linux | macOS(当前开发机) |
|---|---|---|
| 进程列表 | /proc/[pid]/stat,status,cmdline, 纯 Go 零依赖 | ps -axo 解析或 sysctl kinfo_proc; ps 全表几十 ms, 2s tick 无压力 |
| CPU% | 两次快照差分(utime/stime) | ps 两次采样差分或 libproc |
| 端口→PID | /proc/net/tcp{,6} inode ↔ /proc/[pid]/fd, 纯 Go 可做但代码量不小 | lsof -nP -iTCP -sTCP:LISTEN(约 100-300ms/次, 需缓存或降频) |
| kill/STOP/CONT | syscall.Kill 直接可用 | 同 |
| renice | syscall.Setpriority | 同(调低他人优先级需 root, EPERM 要有 UI 呈现) |
| 线程/fd/网络分页 | /proc/[pid]/task,fd 完整可得 | lsof -p, 网络分页较慢, 建议懒加载 |
| 权限边界 | 杀他人进程 EPERM → toast 错误分支 | 同 |

**数据层结论**: 列表/排序/信号/renice 低风险; 端口映射在 macOS 上是最大成本点(lsof 慢且输出解析脆弱), 建议懒加载或仅对选中进程查询。

## 四、框架与版本

- Bubble Tea 对 Go 版本要求宽松, Go 1.27 无阻碍; 建议锁 bubbletea v1 稳定线(v2 尚在变动期), bubbles/lipgloss 同代。
- 测试: 官方 teatest 包可驱动 Model 断言渲染输出。
- 打包分发: 单静态二进制。

## 五、风险清单(按 severity)

1. 中: macOS 端口→PID 数据源性能与解析稳定性(lsof 依赖 + 慢)。
2. 中: bubbles/table 不做虚拟化, 行数上千全量渲染; 数百行 2s 全量重绘可行, 需实测大进程数机器; 超出时自研差分渲染或降帧。
3. 低: 宽命令名/中文宽字符列宽截断, 用 runewidth 计算(CJK 双宽)。
4. 低: Esc 语义分层(弹窗→面板→清搜索)自写小状态栈, 逻辑可从原型直译。
5. 低: 终端最小宽度(约 80 列)列裁剪策略需重新设计。

## 六、结论与建议

原型本就按 htop 心智设计(键盘优先/密排表格/页脚按键提示), 在 TUI 里是原生形态。建议:

- 结构: cmd/kit-proc + internal/ui(lipgloss 样式包) + internal/proc(数据源接口, Linux/macOS 双实现) + internal/store(UI 记忆)。
- 顺序: 先做"表格+排序+过滤+选择+信号"主循环(约 60% 价值), 树/详情分页其次, 端口列最后(受数据源制约)。
- 粗量级: 主循环 MVP 约几个工作日, 全功能对齐原型(含双平台数据层)约 2-3 周, macOS 端口优化是主要不确定项。

**净结论**: 技术可行性"高"; 立项前要想清楚的不是 UI, 而是 macOS 上端口与 fd 数据的获取成本与刷新策略。

(附注: 基于既有生态知识, 未逐一联网核对 bubbletea/Go 1.27 最新版次; 立项时以当时版本文档为准。)

## 远期拓展(本期不做)

- **Linux /proc 数据源**: 2026-12-06 决策移出本期(用户裁定"远期拓展")。ticket 01 已将数据源抽象为接口, Linux 实现作为独立后续工作, 不阻塞本批 ticket。
- **详情"日志"分页**: 2026-12-06 审计后裁定舍弃。原型中该分页为模拟数据, 真实系统里进程无通用日志源; 如将来需要, 可做"对指定日志文件的 tail 跟随"并仅对有日志文件的进程开放。

## 审计记录

2026-12-06 原型↔报告↔ticket 追溯审计: 补 7 项缺口(NI/常驻内存/CPU 时间三列并入 01; 用户过滤下拉并入 02; 新增 10 号 ticket 承接资源统计条/帮助/页脚提示/手动刷新/色彩四档验收); 日志分页裁定舍弃(见上)。当前 ticket 总数 10。


