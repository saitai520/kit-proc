package ui

import (
	"fmt"
	"strings"

	"github.com/mattn/go-runewidth"
	"kit-proc/internal/proc"
)

// VisibleWidth 字符串的终端显示宽度 (CJK 计 2)。
func VisibleWidth(s string) int {
	return runewidth.StringWidth(s)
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
		return fmt.Sprintf("%.1f", p.CPU)
	case 5:
		return fmt.Sprintf("%.1f", p.Mem)
	case 6:
		if p.Port == 0 {
			return "-"
		}
		return fmt.Sprintf("%d", p.Port)
	case 7:
		return formatRes(p.Res)
	case 8:
		return formatTime(p.CPUTime)
	default:
		return p.Cmd
	}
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
