package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"kit-proc/internal/proc"
)

// detailWidth 详情面板宽(含边框)。
// 布局裁定: 宽终端(>=60 列)面板放主表右侧并排; 窄终端(<60 列)十列塞不下,
// 面板改为覆盖全屏(替代表格渲染), 避免列挤压错位。
const detailWidth = 34

// detailStyle 面板样式: 圆角边框, Width 控制内容宽并自动折行(完整命令不截断)。
var detailStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Width(detailWidth - 2)

// selected 光标当前指向的进程; 列表为空返回零值。
func (m Model) selected() proc.Process {
	if m.cursor >= 0 && m.cursor < len(m.filtered) {
		return m.filtered[m.cursor]
	}
	return proc.Process{}
}

// detailLines 详情概览纯文本行(不含完整命令), 供断言与渲染共用。
// 概览字段(裁定本期范围): PID/状态/启动时间/Nice/CPU/内存/常驻内存/CPU时间/线程数;
// 线程/fd/网络分页与操作按钮属后续 ticket。
func detailLines(p proc.Process) []string {
	return []string{
		fmt.Sprintf("PID:    %d", p.PID),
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

// renderDetail 详情面板渲染(确定性输出, 可断言)。
func (m Model) renderDetail(p proc.Process) string {
	var b strings.Builder
	b.WriteString("── 进程详情 ──\n")
	for _, l := range detailLines(p) {
		b.WriteString(l)
		b.WriteString("\n")
	}
	b.WriteString("命令: " + p.Cmd)
	return detailStyle.Render(b.String())
}
