// Ticket 09: UI 选择记忆持久化 — 保存触发/debounce/装载恢复。
package ui

import (
	"slices"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"kit-proc/internal/proc"
	"kit-proc/internal/store"
)

// saveDelay 保存 debounce 间隔; 变量以便测试缩短。
var saveDelay = 500 * time.Millisecond

// saveTickMsg debounce 到期脉冲, 触发一次状态写盘。
type saveTickMsg struct{}

// uiState 当期六态快照, 用于变更检测与写盘映射。
func (m Model) uiState() store.UIState {
	pid := -1
	if m.cursor >= 0 && m.cursor < len(m.filtered) {
		pid = m.filtered[m.cursor].PID
	}
	return store.UIState{
		View:    m.view,
		SortCol: m.opts.SortCol,
		SortAsc: m.opts.SortAsc,
		Query:   m.opts.Query,
		User:    m.opts.User,
		State:   string(m.opts.State),
		PID:     pid,
	}
}

// persist 写盘当期状态; 失败静默(存储不可用降级为不记忆)。
func (m Model) persist() {
	if m.storePath == "" {
		return
	}
	_ = store.Save(m.storePath, m.uiState())
}

// saveIfChanged 持久化状态变更时安排 debounce 保存, 未变更/未启用返回 nil。
func (m Model) saveIfChanged(before store.UIState) tea.Cmd {
	if m.storePath == "" || m.uiState() == before {
		return nil
	}
	return tea.Tick(saveDelay, func(time.Time) tea.Msg { return saveTickMsg{} })
}

// applyState 装载恢复: 逐项校验, 非法值静默回退默认; 最后按 pid 定位选中。
func (m *Model) applyState(st store.UIState) {
	if st.View == 0 || st.View == 1 {
		m.view = st.View
	}
	if st.SortCol >= 0 && st.SortCol < len(headers) {
		m.opts.SortCol = st.SortCol
	}
	m.opts.SortAsc = st.SortAsc
	m.opts.Query = st.Query
	m.opts.User = st.User
	if slices.Contains(stateCycle, proc.State(st.State)) {
		m.opts.State = proc.State(st.State)
	}
	m.applyFilter()
	if st.PID >= 0 {
		i := slices.IndexFunc(m.filtered, func(p proc.Process) bool { return p.PID == st.PID })
		if i >= 0 {
			m.cursor = i
		}
	}
}

// newWithStore 按给定状态文件路径构建模型并装载恢复(测试注入口)。
func newWithStore(source proc.Source, path string) Model {
	m := Model{source: source, opts: ViewOptions{SortCol: 4, SortAsc: false}, storePath: path}
	m.reload()
	m.applyFilter()
	if st, err := store.Load(path); err == nil {
		m.applyState(st)
	}
	return m
}
