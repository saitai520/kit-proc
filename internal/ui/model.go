// Package ui 进程表格 TUI。
package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"kit-proc/internal/proc"
)

// headers 十列表头, 与原型一致。
var headers = []string{"PID", "用户", "状态", "NI", "CPU", "内存", "端口", "常驻内存", "CPU 时间", "命令"}

// Model 表格主模型。本期仅光标行移动, 完整选择交互在 Task 3。
type Model struct {
	source proc.Source
	procs  []proc.Process
	cursor int
	width  int
	height int
}

// New 初始化模型并加载一次数据源。加载失败时 procs 为空, View 提示错误。
func New(source proc.Source) Model {
	m := Model{source: source}
	m.reload()
	return m
}

func (m *Model) reload() {
	procs, err := m.source.List()
	if err != nil {
		m.procs = nil
		return
	}
	m.procs = procs
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.procs)-1 {
				m.cursor++
			}
		}
	}
	return m, nil
}

func (m Model) View() string {
	if m.procs == nil {
		if _, err := m.source.List(); err != nil {
			return "读取进程失败: " + err.Error()
		}
	}

	cells := make([][]string, len(m.procs))
	for i, p := range m.procs {
		cells[i] = FormatCells(p)
	}
	widths := ComputeWidths(headers, cells)

	var b strings.Builder
	b.WriteString(renderRow(headers, widths, headerStyle))
	for i, row := range cells {
		style := rowStyle
		if i == m.cursor {
			style = cursorStyle
		}
		b.WriteString("\n")
		b.WriteString(renderRow(row, widths, style))
	}
	return b.String()
}

// renderRow 按列宽左对齐补空格并双空格分隔; 表头常驻 (本期不虚拟化不裁列)。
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
