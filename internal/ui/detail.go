package ui

import (
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"kit-proc/internal/proc"
)

// detailWidth 详情面板宽(含边框)。
// 布局裁定: 宽终端(>=60 列)面板放主表右侧并排; 窄终端(<60 列)十列塞不下,
// 面板改为覆盖全屏(替代表格渲染), 避免列挤压错位。
// Ticket 15: 38 为操作行最坏态(全置灰 36 宽)预留, 保证四标签永不折词。
const detailWidth = 38

// detailStyle 面板样式: 圆角边框, Width 控制内容宽并自动折行(完整命令不截断)。
var detailStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Width(detailWidth - 2)

// currentRow 视图感知的当前行进程: 树视图下光标按 BuildTree DFS 行序索引,
// 列表态按 filtered 序。selected/群发目标/详情/持久化统一走此入口,
// 避免树视图光标高亮行与操作目标错位。无有效行返回 (零值, false)。
func (m Model) currentRow() (proc.Process, bool) {
	if m.view == 1 {
		rows := m.treeRows()
		if m.cursor >= 0 && m.cursor < len(rows) {
			return rows[m.cursor].Proc, true
		}
		return proc.Process{}, false
	}
	if m.cursor >= 0 && m.cursor < len(m.filtered) {
		return m.filtered[m.cursor], true
	}
	return proc.Process{}, false
}

// selected 光标当前指向的进程; 无有效行返回零值。
func (m Model) selected() proc.Process {
	p, _ := m.currentRow()
	return p
}

// detailLines 详情概览页纯文本行(不含完整命令), 供断言与渲染共用。
// 概览字段: PID/用户/状态/启动时间/Nice/CPU/内存/常驻内存/CPU时间/线程数;
// 线程/fd/网络深分页见下方 Task 9 状态机。
func detailLines(p proc.Process) []string {
	return []string{
		fmt.Sprintf("PID:    %d", p.PID),
		fmt.Sprintf("用户:   %s", p.User),
		fmt.Sprintf("状态:   %s", stateLabel(p.State)),
		fmt.Sprintf("启动:   %s", p.Start.Format("2006-01-02 15:04")),
		fmt.Sprintf("Nice: %d", p.NI),
		fmt.Sprintf("CPU:    %.1f%%", p.CPU),
		fmt.Sprintf("内存:   %.1f%%", p.Mem),
		fmt.Sprintf("常驻:   %s", formatRes(p.Res)),
		fmt.Sprintf("CPU时间: %s", formatTime(p.CPUTime)),
		fmt.Sprintf("线程: %d", p.Threads),
	}
}

// listenPortsLine 详情"监听端口"行(数据来自 Ports() 缓存, 与列表/树一致):
// 共享 FormatPorts 完整渲染; 无端口显示占位符。
func (m Model) listenPortsLine(p proc.Process) string {
	return "监听端口: " + FormatPorts(m.portList(p.PID, p.Port))
}

// renderDetail 详情面板渲染(确定性输出, 可断言)。
// Task 9: 标题行含分页标签, tab>0 时渲染对应分页内容而非概览。
func (m Model) renderDetail(p proc.Process) string {
	var b strings.Builder
	// Ticket 14: 头部可见关闭入口, 专用键位 c(与 Esc 关面板同路径); 头部含 PID · 用户(原型 d-pid)
	b.WriteString("── 进程详情 PID " + strconv.Itoa(p.PID) + " · " + p.User + " " +
		m.tabHeader() + " (h/l 切换) ── " + accentStyle.Render("[✕]关闭(c)") + "\n")
	if m.tab == 0 {
		for _, l := range detailLines(p) {
			b.WriteString(l)
			b.WriteString("\n")
		}
		b.WriteString(m.listenPortsLine(p))
		b.WriteString("\n")
		b.WriteString("命令: " + p.Cmd)
	} else {
		b.WriteString(m.tabContent(p.PID))
	}
	// Ticket 15: 底部常驻操作行(原型 d-actions), 按状态置灰; 按下即全局快捷键同路径
	b.WriteString("\n" + renderActionBar(p.State))
	return detailStyle.Render(b.String())
}

// --- Ticket 15: 操作行(原型 d-actions 保真) ---

// actionEntry 操作行一个入口: key 即面板内可按的键(与全局快捷键同一路径)。
type actionEntry struct {
	key     string
	label   string
	enabled bool
}

// actionEntries 按状态计算四入口(原型禁用语义):
// stop/dead 禁 P, 非 stop 禁 R, dead 禁 K, N 恒可用(原型 renice 对 dead 无禁用)。
func actionEntries(s proc.State) []actionEntry {
	return []actionEntry{
		{"P", "暂停", s != proc.StateStop && s != proc.StateDead},
		{"R", "恢复", s == proc.StateStop},
		{"N", "优先级", true},
		{"K", "终止", s != proc.StateDead},
	}
}

// actionEnabled 面板内按键对该状态进程是否可触发(与渲染置灰一致)。
func actionEnabled(s proc.State, key string) bool {
	for _, e := range actionEntries(s) {
		if e.key == key {
			return e.enabled
		}
	}
	return false
}

// renderActionBar 操作行: 可用入口 accent 标签, 置灰 muted+前缀-。
// 单空格分隔: 面板内容宽 32 放不下整行, 词边界折行; 双空格会使 lipgloss
// 在前缀 "-" 后断词(连字符为断点), 破坏置灰标签完整性。
func renderActionBar(s proc.State) string {
	parts := make([]string, 0, 4)
	for _, e := range actionEntries(s) {
		tag := "[" + e.key + "]" + e.label
		if e.enabled {
			parts = append(parts, accentStyle.Render(tag))
		} else {
			parts = append(parts, mutedStyle.Render("-"+tag))
		}
	}
	return strings.Join(parts, " ")
}

// --- Task 9: 深分页状态机(懒加载 + 缓存 + 异步回填) ---

// detailTabs 分页标签, tabKinds 与之对应; 0 号为既有概览(不查询)。
// Ticket 16: 第 5 分页"日志"。
var detailTabs = []string{"概览", "线程", "FD", "网络", "日志"}

var tabKinds = [5]proc.DetailKind{"", proc.DetailThreads, proc.DetailFds, proc.DetailConns, proc.DetailLog}

// detailKey 缓存键: 选中 pid + 分页类别。
type detailKey struct {
	pid  int
	kind proc.DetailKind
}

// detailEntry 一次详情查询的缓存条目(加载中/失败/成功三态)。
type detailEntry struct {
	text    string
	err     error
	loading bool
}

// detailMsg 异步详情查询完成回填(缓存键防串页)。
type detailMsg struct {
	pid  int
	kind proc.DetailKind
	text string
	err  error
}

// syncDetail 选中 pid 变化即失效缓存并回到概览(裁定: 不按时间失效)。
func (m *Model) syncDetail() {
	if pid := m.selected().PID; pid != m.detailPID {
		m.detailPID = pid
		m.tab = 0
		m.dcache = nil
	}
}

// switchDetailTab h/l 循环切换分页; 懒加载: 未缓存分页置加载态并发起异步查询,
// 不阻塞 2s 刷新循环。
func (m Model) switchDetailTab(d int) (tea.Model, tea.Cmd) {
	m.tab = (m.tab + d + len(detailTabs)) % len(detailTabs)
	kind := tabKinds[m.tab]
	if kind == "" {
		return m, nil
	}
	key := detailKey{m.detailPID, kind}
	if _, ok := m.dcache[key]; ok {
		return m, nil
	}
	if m.dcache == nil {
		m.dcache = map[detailKey]detailEntry{}
	}
	m.dcache[key] = detailEntry{loading: true}
	pid, src := m.detailPID, m.source
	return m, func() tea.Msg {
		text, err := src.Detail(pid, kind)
		return detailMsg{pid: pid, kind: kind, text: text, err: err}
	}
}

// tabHeader 分页标题行, 当前分页以 [] 标记。
func (m Model) tabHeader() string {
	parts := make([]string, len(detailTabs))
	for i, name := range detailTabs {
		if i == m.tab {
			parts[i] = "[" + name + "]"
		} else {
			parts[i] = name
		}
	}
	return strings.Join(parts, " ")
}

// tabContent 当前分页内容: 加载占位 / 失败可读文案 / 缓存文本, 均非空白。
func (m Model) tabContent(pid int) string {
	e, ok := m.dcache[detailKey{pid, tabKinds[m.tab]}]
	switch {
	case !ok:
		return "(按 h/l 切换到本页后加载)"
	case e.loading:
		return "加载中..."
	case e.err != nil:
		if tabKinds[m.tab] == proc.DetailLog {
			// 日志失败文案裁定形态: "日志查询失败: <原因>"
			return "日志查询失败: " + e.err.Error()
		}
		return "查询失败: " + e.err.Error()
	case e.text == "":
		return "暂无数据"
	}
	return e.text
}
