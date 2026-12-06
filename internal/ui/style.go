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
	mutedStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))  // 置灰(操作行禁用入口)
)

// levelStyles 占用率分档样式(与 levelOf 一一对应): 正常绿 / 偏高黄 / 危险红。
// 色彩降级由 lipgloss/termenv 按 profile 自动映射, Ascii 档输出无转义。
var levelStyles = [3]lipgloss.Style{
	lipgloss.NewStyle().Foreground(lipgloss.Color("82")),
	lipgloss.NewStyle().Foreground(lipgloss.Color("220")),
	lipgloss.NewStyle().Foreground(lipgloss.Color("196")),
}

// hintStyle 页脚按键提示的键位部分(高亮)。
var hintStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
