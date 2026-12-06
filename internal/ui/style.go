package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// 样式包: 表头 / 普通行 / 光标行。
var (
	headerStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("8"))
	rowStyle    = lipgloss.NewStyle()
	cursorStyle = lipgloss.NewStyle().Background(lipgloss.Color("236"))
)

// padEnd 左对齐补空格至显示宽度。
func padEnd(s string, w int) string {
	pad := w - VisibleWidth(s)
	if pad <= 0 {
		return s
	}
	return s + strings.Repeat(" ", pad)
}

// dropdownStyle 用户过滤浮层样式。
var dropdownStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)

// dialogStyle 信号/renice 模态弹窗样式; dangerStyle 危险项(SIGKILL/错误); okMsgStyle 成功消息。
var (
	dialogStyle = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
	dangerStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	okMsgStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("82"))
	accentStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("51")) // 标记标识
)
