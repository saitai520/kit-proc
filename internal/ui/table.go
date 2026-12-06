package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-runewidth"
	"kit-proc/internal/proc"
)

// VisibleWidth 字符串的终端显示宽度 (CJK 计 2, 忽略 ANSI 转义序列)。
func VisibleWidth(s string) int {
	return lipgloss.Width(s)
}

// Truncate 按显示宽度截断, 超长时以省略号结尾。
func Truncate(s string, max int) string {
	if max <= 0 {
		return ""
	}
	if VisibleWidth(s) <= max {
		return s
	}
	const ellipsis = "…"
	ew := runewidth.StringWidth(ellipsis)
	limit := max - ew
	var b strings.Builder
	w := 0
	for _, r := range s {
		rw := runewidth.RuneWidth(r)
		if w+rw > limit {
			break
		}
		b.WriteRune(r)
		w += rw
	}
	b.WriteString(ellipsis)
	return b.String()
}

// ComputeWidths 每列取表头与所有单元格显示宽度的最大值。
func ComputeWidths(headers []string, cells [][]string) []int {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = VisibleWidth(h)
	}
	for _, row := range cells {
		for i, c := range row {
			if i < len(widths) && VisibleWidth(c) > widths[i] {
				widths[i] = VisibleWidth(c)
			}
		}
	}
	return widths
}

// ShrinkWidths 当列宽合计超出窗口总宽时收缩: 末列(命令列)先吸收差额,
// 仍不足则从最宽列逐列各减 1, 每列保底 1。宽度充裕时原样返回。
// 极窄窗口(各列保底+分隔符仍超宽)无法完全容纳, 以最小宽溢出。
func ShrinkWidths(widths []int, maxWidth int) []int {
	out := append([]int(nil), widths...)
	if maxWidth <= 0 || len(out) == 0 {
		return out
	}
	total := 2 * (len(out) - 1)
	for _, w := range out {
		total += w
	}
	if total <= maxWidth {
		return out
	}
	take := total - maxWidth
	last := len(out) - 1
	cut := take
	if cut > out[last]-1 {
		cut = out[last] - 1
	}
	if cut > 0 {
		out[last] -= cut
		take -= cut
	}
	for take > 0 {
		idx := -1
		for i, w := range out {
			if idx == -1 || w > out[idx] {
				idx = i
			}
		}
		if idx < 0 || out[idx] <= 1 {
			break // 全部到保底, 不再收缩
		}
		out[idx]--
		take--
	}
	return out
}

// FormatCells 一行十列的单元格文本。
func FormatCells(p proc.Process) []string {
	cells := make([]string, 10)
	for i := range cells {
		cells[i] = FormatCell(p, i)
	}
	return cells
}

// FormatCell 十列单元格文本。列序: PID/用户/状态/NI/CPU/内存/端口/常驻内存/CPU时间/命令。
func FormatCell(p proc.Process, col int) string {
	switch col {
	case 0:
		return fmt.Sprintf("%d", p.PID)
	case 1:
		return p.User
	case 2:
		return stateLabel(p.State)
	case 3:
		return fmt.Sprintf("%d", p.NI)
	case 4:
		// M3 保真: 百分比 + 8 格文字仪表, 分档变色(原型 cpubar, index.html:594)
		return fmt.Sprintf("%.1f ", p.CPU) + cpuBar(p.CPU)
	case 5:
		return fmt.Sprintf("%.1f", p.Mem)
	case 6:
		if p.Port == 0 {
			return "-"
		}
		return fmt.Sprintf(":%d", p.Port)
	case 7:
		return formatRes(p.Res)
	case 8:
		return formatTime(p.CPUTime)
	default:
		return p.Cmd
	}
}

// stateText 树元信息状态中文文案(原型 STATE_TXT): 运行/睡眠/不可中断/已停止/僵尸。
func stateText(s proc.State) string {
	switch s {
	case proc.StateRun:
		return "运行"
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

// cpuBar CPU 列 8 格文字仪表: 分档变色 — >70 crit 红, >40 hot 黄(原型 cpubar)。
func cpuBar(cpu float64) string {
	level := 0
	switch {
	case cpu > 70:
		level = 2
	case cpu > 40:
		level = 1
	}
	return levelStyles[level].Render(gaugeBar(cpu))
}

func stateLabel(s proc.State) string {
	switch s {
	case proc.StateRun:
		return "运行 R"
	case proc.StateSleep:
		return "睡眠 S"
	case proc.StateWait:
		return "不可中断 D"
	case proc.StateStop:
		return "已停止 T"
	default:
		return "僵尸 Z"
	}
}

func formatRes(b uint64) string {
	if b >= 1024*1024 {
		return fmt.Sprintf("%.1fG", float64(b)/(1024*1024))
	}
	return fmt.Sprintf("%.1fM", float64(b)/1024)
}

func formatTime(sec float64) string {
	total := int(sec)
	h := total / 3600
	m := total % 3600 / 60
	return fmt.Sprintf("%d:%02d", h, m)
}
