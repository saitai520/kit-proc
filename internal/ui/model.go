// Package ui 进程表格 TUI。
package ui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"kit-proc/internal/proc"
	"kit-proc/internal/store"
)

// headers 十列表头, 与原型一致。
var headers = []string{"PID", "用户", "状态", "NI", "CPU", "内存", "端口", "常驻内存", "CPU 时间", "命令"}

// stateCycle 状态过滤循环顺序: 全部→运行→睡眠→不可中断→停止→僵尸→全部。
var stateCycle = []proc.State{"", proc.StateRun, proc.StateSleep, proc.StateWait, proc.StateStop, proc.StateDead}

// Model 表格主模型。
type Model struct {
	source      proc.Source
	procs       []proc.Process
	filtered    []proc.Process
	loadErr     error // 最近一次 List 失败缓存(View 只读, 不再每帧同步采样)
	opts        ViewOptions
	cursor      int
	view        int // 0=列表 1=树
	searchFocus bool
	dropOpen    bool
	detailOpen  bool
	dropIdx     int
	width       int
	height      int
	// Ticket 04: 信号/renice 弹窗与页脚消息
	// Ticket 05: 批量标记集合(按 pid 全局持有, 过滤/视图切换不丢失)
	marked     map[int]bool
	sigOpen    bool
	sigIdx     int
	reniceOpen bool
	reniceBuf  string
	reniceErr  string
	msg        string
	msgErr     bool
	msgGen     int
	// Ticket 07: 详情深分页(线程/fd/网络) — 缓存按 (pid,kind), pid 变化即失效
	detailPID int
	tab       int
	dcache    map[detailKey]detailEntry
	// Ticket 08: 监听端口快照(pid → 端口列表), 10s 降频异步采集
	ports map[int][]int
	// Ticket 10: 资源统计条 + 帮助浮层
	helpOpen bool
	stats    proc.SystemStats
	statsOK  bool
	// Ticket 09: UI 记忆状态文件路径, 空 = 未启用(路径不可用降级)
	storePath string
}

// New 初始化模型并加载一次数据源; 装载时恢复上次 UI 记忆。
// 状态路径不可用时静默降级为不记忆。加载失败时 procs/filtered 为空。
func New(source proc.Source) Model {
	p, _ := store.Path()
	return newWithStore(source, p)
}

func (m *Model) reload() {
	// 统计采集失败(如非 macOS 平台)时保留上次值/零值, 不阻塞进程列表
	if st, err := m.source.SystemStats(); err == nil {
		m.stats, m.statsOK = st, true
	}
	procs, err := m.source.List()
	if err != nil {
		m.procs = nil
		m.loadErr = err
		return
	}
	m.procs = procs
	m.loadErr = nil
}

// locateCursor 在当前视图的行序中定位 pid 并设置光标(树视图按树行序);
// 找不到返回 false, 光标不变。
func (m *Model) locateCursor(pid int) bool {
	if pid < 0 {
		return false
	}
	if m.view == 1 {
		for i, r := range m.treeRows() {
			if r.Proc.PID == pid {
				m.cursor = i
				return true
			}
		}
		return false
	}
	if i := slices.IndexFunc(m.filtered, func(p proc.Process) bool { return p.PID == pid }); i >= 0 {
		m.cursor = i
		return true
	}
	return false
}

// applyPorts 端口快照回填: 取每进程首个监听端口写入 Port, 重算过滤。
// 已消失的 pid 不残留(下次 reload 后 Port 归零)。
func (m *Model) applyPorts() {
	for i := range m.procs {
		if ps := m.ports[m.procs[i].PID]; len(ps) > 0 {
			m.procs[i].Port = ps[0]
		}
	}
	m.applyFilter()
}

// applyFilter 重算 filtered, 按 pid 保持选中(刷新后焦点不丢), 并钳制光标;
// 任何过滤/排序变更或刷新后调用。选中进程从列表消失(如已终止)时关闭详情面板。
func (m *Model) applyFilter() {
	tracked := m.cursor >= 0
	var pid int
	if p, ok := m.currentRow(); ok {
		pid, tracked = p.PID, true
	}
	o := m.opts
	o.Ports = m.ports // 搜索需端口集合任意端口命中
	m.filtered = FilterSort(m.procs, o)
	// 刷新后已消失进程的标记自动清除
	if len(m.marked) > 0 {
		for pid := range m.marked {
			if !slices.ContainsFunc(m.procs, func(p proc.Process) bool { return p.PID == pid }) {
				delete(m.marked, pid)
			}
		}
	}
	if tracked {
		if m.locateCursor(pid) {
			return
		}
		m.detailOpen = false
	}
	if m.cursor >= len(m.filtered) {
		m.cursor = len(m.filtered) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
}

// refreshMsg 2s 刷新脉冲, 驱动列表重采样。
type refreshMsg time.Time

// portsTickMsg 端口采集 10s 降频脉冲(独立于 2s 主刷新)。
type portsTickMsg time.Time

// portsLoadedMsg 异步端口采集完成回填; 失败时 ports 为 nil(静默保留上次结果)。
type portsLoadedMsg struct{ ports map[int][]int }

func refreshTick() tea.Cmd {
	return tea.Tick(2*time.Second, func(t time.Time) tea.Msg { return refreshMsg(t) })
}

func portsTick() tea.Cmd {
	return tea.Tick(10*time.Second, func(t time.Time) tea.Msg { return portsTickMsg(t) })
}

// fetchPorts 异步端口采集命令, 不阻塞刷新循环。
func (m Model) fetchPorts() tea.Cmd {
	src := m.source
	return func() tea.Msg {
		ports, _ := src.Ports() // 失败静默: nil 保留上次结果
		return portsLoadedMsg{ports: ports}
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(refreshTick(), m.fetchPorts(), portsTick())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case refreshMsg:
		m.reload()
		m.applyPorts() // ps 数据不含端口, 用缓存回填(重算过滤)
		m.syncDetail() // 选中 pid 变化(含被终止)即失效深分页缓存
		return m, refreshTick()
	case portsTickMsg:
		return m, tea.Batch(m.fetchPorts(), portsTick())
	case portsLoadedMsg:
		if msg.ports != nil { // 采集失败静默保留上次结果
			m.ports = msg.ports
			m.applyPorts()
		}
	case detailMsg:
		key := detailKey{msg.pid, msg.kind}
		if e, ok := m.dcache[key]; ok && e.loading {
			m.dcache[key] = detailEntry{text: msg.text, err: msg.err}
		}
	case msgTimeoutMsg:
		if msg.gen == m.msgGen {
			m.msg = ""
		}
	case tea.KeyMsg:
		k := msg.String()
		// Ticket 14: ctrl+c 任何状态(模态/浮层/搜索聚焦)无条件直通退出, 退出前落盘 UI 记忆
		if k == "ctrl+c" {
			m.persist()
			return m, tea.Quit
		}
		// 模态弹窗最顶层: 打开期间键盘限域于弹窗
		if m.sigOpen {
			return m.handleSignalKeys(msg)
		}
		if m.reniceOpen {
			return m.handleReniceKeys(msg)
		}
		if m.helpOpen {
			return m.handleHelpKeys(msg)
		}
		// F5 手动刷新: 立即重采样并以页脚消息反馈(r/R 已被信号占用, 故用 F5)
		if k == "f5" {
			m.reload()
			m.applyPorts() // 与 2s 刷新同路径: ps 数据不含端口, 用缓存回填
			m.syncDetail()
			return m.withMsgf(false, "已手动刷新")
		}
		if !m.dropOpen && !m.searchFocus && k == "q" {
			m.persist() // debounce 未到期即退出, 同步落盘防丢
			return m, tea.Quit
		}
		if m.dropOpen {
			next := m.handleDropKeys(msg)
			return next, next.saveIfChanged(m.uiState())
		}
		if m.searchFocus {
			next := m.handleSearchKeys(msg)
			return next, next.saveIfChanged(m.uiState())
		}
		// Ticket 07: 详情面板内 h/l 切换深分页(懒加载, 不阻塞刷新循环)
		if m.detailOpen && (k == "h" || k == "l") {
			d := -1
			if k == "l" {
				d = 1
			}
			return m.switchDetailTab(d)
		}
		// Ticket 15: 面板打开时置灰入口不可触发(与操作行渲染同一状态判断, n 恒可用)
		if m.detailOpen && (k == "p" || k == "r" || k == "k") {
			if p, ok := m.currentRow(); ok && !actionEnabled(p.State, strings.ToUpper(k)) {
				return m, nil
			}
		}
		// SIGSTOP/SIGCONT 快捷键(需返回消息定时命令, 在 Update 层路由)
		if k == "p" {
			return m.sendSignal(proc.SigStop)
		}
		if k == "r" {
			return m.sendSignal(proc.SigCont)
		}
		// Ticket 07: 光标移动/排序/过滤等按键后同步详情缓存; 记忆变更时安排保存
		next := m.handleKeys(msg)
		next.syncDetail()
		return next, next.saveIfChanged(m.uiState())
	case saveTickMsg:
		m.persist()
		return m, nil
	}
	return m, nil
}

// handleKeys 常态按键。
func (m Model) handleKeys(msg tea.KeyMsg) Model {
	switch msg.String() {
	case "up":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.filtered)-1 {
			m.cursor++
		}
	case "k":
		// k=终止确认弹窗(裁定取代原 k=上移; 上移用方向键)
		if len(m.filtered) > 0 {
			m.sigOpen = true
			m.sigIdx = 0
		}
	case "n":
		if len(m.filtered) > 0 {
			m.reniceOpen = true
			m.reniceBuf = strconv.Itoa(m.renicePrefill())
			m.reniceErr = ""
		}
	case " ":
		// Space 切换当前行标记(无行不响应)
		if p, ok := m.currentRow(); ok {
			if m.marked == nil {
				m.marked = map[int]bool{}
			}
			pid := p.PID
			if m.marked[pid] {
				delete(m.marked, pid)
			} else {
				m.marked[pid] = true
			}
		}
	case "enter":
		// Enter 语义裁定: 列表态开详情, 详情态再按关闭;
		// M5 保真: 重开(含同 pid 再次选中)重置到概览分页(原型树点击置 dtab="overview")
		if m.detailOpen {
			m.detailOpen = false
		} else if len(m.filtered) > 0 {
			m.detailOpen = true
			m.tab = 0
			m.dcache = nil
		}
	case "esc", "c":
		// Ticket 14: Esc/c 关闭详情面板(c 为面板头部可见关闭入口的专用键位)
		if m.detailOpen {
			m.detailOpen = false
		}
	case "/":
		m.searchFocus = true
	case "?":
		m.helpOpen = true
	case "s":
		idx := slices.Index(stateCycle, m.opts.State)
		m.opts.State = stateCycle[(idx+1)%len(stateCycle)]
		m.applyFilter()
	case "u":
		m.dropOpen = true
		m.dropIdx = max(0, slices.Index(m.dropOptions(), m.opts.User))
	case "tab", "shift+tab":
		d := 1
		if msg.String() == "shift+tab" {
			d = -1
		}
		m.opts.SortCol = (m.opts.SortCol + d + len(headers)) % len(headers)
		m.opts.SortAsc = defaultDir(m.opts.SortCol) // 换列恢复原型默认方向(反引号手动翻转保留)
		m.applyFilter()
	case "`":
		m.opts.SortAsc = !m.opts.SortAsc
		m.applyFilter()
	case "x":
		m.opts = ViewOptions{SortCol: m.opts.SortCol, SortAsc: m.opts.SortAsc}
		m.applyFilter()
	case "1":
		m.switchView(0)
	case "2":
		m.switchView(1)
	}
	return m
}

// switchView 切换列表/树视图, 保持当前选中进程(PID)不变(按目标视图行序重定位)。
func (m *Model) switchView(v int) {
	if m.view == v {
		return
	}
	pid := -1
	if p, ok := m.currentRow(); ok {
		pid = p.PID
	}
	m.view = v
	m.cursor = 0
	m.locateCursor(pid)
}

// handleSearchKeys 搜索聚焦期间按键: 输入/退格/Esc, 其余吞掉。
func (m Model) handleSearchKeys(msg tea.KeyMsg) Model {
	switch msg.Type {
	case tea.KeyRunes:
		m.opts.Query += string(msg.Runes)
		m.applyFilter()
	case tea.KeyBackspace, tea.KeyDelete:
		r := []rune(m.opts.Query)
		if len(r) > 0 {
			m.opts.Query = string(r[:len(r)-1])
		}
		m.applyFilter()
	case tea.KeyEsc:
		// M4 保真: Esc 分层为 模态→清搜索→面板; 搜索聚焦时 Esc 恒清搜索并失焦,
		// 面板由常态 Esc(下层)关闭
		m.searchFocus = false
		m.opts.Query = ""
		m.applyFilter()
	}
	return m
}

// handleDropKeys 用户下拉打开期间按键: 上下/Enter/Esc, 其余吞掉。
func (m Model) handleDropKeys(msg tea.KeyMsg) Model {
	switch msg.Type {
	case tea.KeyUp:
		m.dropIdx = max(0, m.dropIdx-1)
	case tea.KeyDown:
		m.dropIdx = min(m.dropIdx+1, len(m.dropOptions())-1)
	case tea.KeyEnter:
		m.opts.User = m.dropOptions()[m.dropIdx]
		if m.opts.User == allUsersLabel {
			m.opts.User = ""
		}
		m.dropOpen = false
		m.applyFilter()
	case tea.KeyEsc:
		m.dropOpen = false
	}
	return m
}

// allUsersLabel 用户下拉的"全部用户"选项哨兵。
const allUsersLabel = "全部用户"

// dropOptions 下拉选项: 全部用户 + 去重用户列表(M5 保真: 按首次出现序,
// 对应原型 users 数组顺序, 非字母序)。
func (m Model) dropOptions() []string {
	users := make([]string, 0, 8)
	seen := map[string]bool{}
	for _, p := range m.procs {
		if !seen[p.User] {
			seen[p.User] = true
			users = append(users, p.User)
		}
	}
	return append([]string{allUsersLabel}, users...)
}

// searchLine 首行搜索框文本。
func (m Model) searchLine() string {
	if m.searchFocus {
		return "搜索: " + m.opts.Query + "▏"
	}
	return "搜索: " + m.opts.Query + "  (/ 聚焦 · x 清除过滤)"
}

// statsLine 顶栏资源统计条(搜索行下方); 采集不可用时为空; 超宽按终端宽截断。
func (m Model) statsLine() string {
	if !m.statsOK {
		return ""
	}
	s := RenderStats(m.stats)
	if m.width > 0 {
		s = ansi.Truncate(s, m.width, "…")
	}
	return s
}

// footerLines 页脚两行: 常驻按键提示行(随视图) + 状态行(消息期间被消息替代)。
func (m Model) footerLines() string {
	return m.hintLine() + "\n" + m.footerLine()
}

// filterStateLabel 状态过滤激活时页脚的中文短标签(原型 fchip 文案)。
func filterStateLabel(s proc.State) string {
	switch s {
	case proc.StateRun:
		return "运行中"
	case proc.StateSleep:
		return "睡眠"
	case proc.StateWait:
		return "不可中断"
	case proc.StateStop:
		return "已停止"
	default:
		return "僵尸"
	}
}

// footerLine 页脚状态行: N 进程 · M 运行中 · 排序: <键>; 激活的用户/状态过滤
// 以 chip 形态追加呈现(原型 fchip 按下态对应物); 有消息时显示消息(3 秒超时恢复);
// 整行按终端宽截断, 不破坏高度预算。
func (m Model) footerLine() string {
	if m.msg != "" {
		s := okMsgStyle.Render(m.msg)
		if m.msgErr {
			s = dangerStyle.Render(m.msg)
		}
		return ansi.Truncate(s, m.lineWidth(), "…")
	}
	runs := 0
	for _, p := range m.filtered {
		if p.State == proc.StateRun {
			runs++
		}
	}
	dir := "↓"
	if m.opts.SortAsc {
		dir = "↑"
	}
	s := fmt.Sprintf("%d 进程 · %d 运行中 · 排序: %s%s", len(m.filtered), runs, headers[m.opts.SortCol], dir)
	if m.opts.User != "" {
		s += " · 用户: " + m.opts.User
	}
	if m.opts.State != "" {
		s += " · 状态: " + filterStateLabel(m.opts.State)
	}
	if n := m.markCount(); n > 0 {
		s += fmt.Sprintf(" · %d 已标记", n)
	}
	return ansi.Truncate(s, m.lineWidth(), "…")
}

// lineWidth 状态行可用宽: 终端宽; 零值(未 resize)不截断。
func (m Model) lineWidth() int {
	if m.width > 0 {
		return m.width
	}
	return 1 << 30
}

// renderDropdown 用户过滤浮层(轻量自研, 不引 bubbles/list)。
func (m Model) renderDropdown() string {
	var b strings.Builder
	b.WriteString("── 用户过滤 ──\n")
	for i, o := range m.dropOptions() {
		if i == m.dropIdx {
			b.WriteString("▸ ")
		} else {
			b.WriteString("  ")
		}
		b.WriteString(o)
		if i < len(m.dropOptions())-1 {
			b.WriteString("\n")
		}
	}
	return dropdownStyle.Render(b.String())
}

func (m Model) View() string {
	// 模态弹窗: 整屏替换为居中弹窗盒
	if m.sigOpen {
		return m.overlayDialog(m.renderSignalDialog())
	}
	if m.reniceOpen {
		return m.overlayDialog(m.renderReniceDialog())
	}
	if m.helpOpen {
		return m.overlayDialog(m.renderHelp())
	}
	if m.procs == nil && m.loadErr != nil {
		return "读取进程失败: " + m.loadErr.Error()
	}
	if m.view == 1 {
		// 窄终端: 详情面板覆盖全屏, 与列表视图同策略
		if m.detailOpen && m.width > 0 && m.width < 60 {
			return m.renderDetail(m.selected())
		}
		out := m.renderTree()
		// 树视图同样支持详情面板并排(树在左面板在右), 与列表视图布局一致
		if m.detailOpen {
			return lipgloss.JoinHorizontal(lipgloss.Top, out, m.renderDetail(m.selected()))
		}
		return out
	}

	// 窄终端(<60 列): 详情打开时面板覆盖全屏, 十列表与面板并排会挤压错位
	if m.detailOpen && m.width > 0 && m.width < 60 {
		return m.renderDetail(m.selected())
	}

	// Ticket 10: 统计条渲染行数参与视窗高度预算
	statsLines := 0
	if m.statsOK {
		statsLines = 1
	}

	cells := make([][]string, len(m.filtered))
	for i, p := range m.filtered {
		cells[i] = FormatCells(p)
		// Ticket 12: 端口列完整渲染多端口, 超宽由 renderRow 既有截断收口
		cells[i][6] = FormatPorts(m.portList(p.PID, p.Port))
		// Ticket 05: 命令列内联标记标识(accent 样式)
		if m.marked[p.PID] {
			cells[i][9] = accentStyle.Render(cells[i][9] + " [已标记]")
		}
	}
	hdrs := slices.Clone(headers)
	hdrs[m.opts.SortCol] += arrow(m.opts.SortAsc)
	// 面板并排时表格收缩出面板宽度, 整行不超终端
	tableW := m.width
	if m.detailOpen {
		tableW -= detailWidth + 1
	}
	widths := ShrinkWidths(ComputeWidths(hdrs, cells), tableW)

	var b strings.Builder
	b.WriteString(m.searchLine())
	b.WriteString("\n")
	if sl := m.statsLine(); sl != "" {
		b.WriteString(sl)
		b.WriteString("\n")
	}
	b.WriteString(renderRow(hdrs, widths, headerStyle))

	// 无匹配空态: 居中提示 + 清除键
	if len(cells) == 0 {
		b.WriteString("\n")
		b.WriteString(lipgloss.PlaceHorizontal(max(m.width, 10), lipgloss.Center, "无匹配进程 · 按 x 清除全部过滤"))
		b.WriteString("\n")
		b.WriteString(m.footerLines())
		return b.String()
	}

	// 视窗: 高度有限时只渲染表头+可见行(搜索行/统计条/提示行/状态行预留), 光标行保持可见
	maxRows := m.height - 3 - statsLines
	if maxRows < 1 {
		maxRows = 1
	}
	start := 0
	if len(cells) > maxRows {
		if m.cursor >= maxRows {
			start = m.cursor - maxRows + 1
		}
		cells = cells[start : start+maxRows]
	}
	for i, row := range cells {
		style := rowStyle
		if start+i == m.cursor {
			style = cursorStyle
		}
		b.WriteString("\n")
		b.WriteString(renderRow(row, widths, style))
	}
	// 用户下拉浮层打开时追加在表体后
	if m.dropOpen {
		b.WriteString("\n")
		b.WriteString(m.renderDropdown())
	}
	b.WriteString("\n")
	b.WriteString(m.footerLines())
	// 详情打开: 面板并排在主表右侧
	if m.detailOpen {
		return lipgloss.JoinHorizontal(lipgloss.Top, b.String(), m.renderDetail(m.selected()))
	}
	return b.String()
}

// arrow 排序方向箭头。
func arrow(asc bool) string {
	if asc {
		return "↑"
	}
	return "↓"
}

// renderRow 按列宽左对齐补空格并双空格分隔。
func renderRow(cells []string, widths []int, style lipgloss.Style) string {
	parts := make([]string, len(cells))
	for i, c := range cells {
		if i >= len(widths) {
			break
		}
		parts[i] = padEnd(Truncate(c, widths[i]), widths[i])
	}
	return style.Render(strings.Join(parts, "  "))
}
