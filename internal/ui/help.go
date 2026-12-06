// help.go 帮助浮层 + 页脚按键提示: ? 打开/Esc 关闭(模态限域), 提示随当前视图。
// 裁定(评审修复): 键盘路由与视图无关(列表/树视图下同一套快捷键全部生效),
// 故帮助与页脚提示如实列出同一完整集合, 以视图标题区分上下文; 提示行按终端宽截断。
package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// keyHint 一条按键提示。
type keyHint struct{ key, desc string }

// allHints 当前实际生效的全部快捷键(与 Update/handleKeys 路由一致, 两视图通用):
// j/k 与 ↑↓ 移动, esc 分层关闭详情面板/浮层。
var allHints = []keyHint{
	{"j/k", "移动"}, {"↑/↓", "移动"}, {"space", "标记"}, {"enter", "详情"},
	{"h/l", "详情翻页"}, {"c", "关闭详情面板"},
	{"k", "终止"}, {"n", "优先级"}, {"p", "暂停"}, {"r", "继续"},
	{"s", "状态"}, {"u", "用户"}, {"/", "搜索"}, {"x", "清过滤"},
	{"tab", "排序列"}, {"shift+tab", "反选列"}, {"`", "方向"}, {"1/2", "视图"},
	{"F5", "刷新"}, {"?", "帮助"}, {"esc", "关闭面板"}, {"q", "退出"}, {"ctrl+c", "退出"},
}

// handleHelpKeys 帮助浮层按键: 仅 Esc 关闭, 其余吞掉(模态限域)。
func (m Model) handleHelpKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.Type == tea.KeyEsc {
		m.helpOpen = false
	}
	return m, nil
}

// renderHelp 帮助浮层: 如实列出全部生效快捷键(键盘路由与视图无关, 两视图通用)。
func (m Model) renderHelp() string {
	var b strings.Builder
	b.WriteString("── 快捷键帮助 (Esc 关闭) ──\n")
	b.WriteString("· 列表/树视图通用\n")
	for _, h := range allHints {
		b.WriteString("  " + hintStyle.Render(padEnd(h.key, 10)) + " " + h.desc + "\n")
	}
	return dialogStyle.Render(strings.TrimRight(b.String(), "\n"))
}

// hintLine 页脚按键提示行: 视图标题 + 全部生效快捷键, 超宽按终端宽截断(不破坏高度预算)。
func (m Model) hintLine() string {
	title := "列表视图"
	if m.view == 1 {
		title = "树视图"
	}
	parts := make([]string, 0, len(allHints))
	for _, h := range allHints {
		parts = append(parts, hintStyle.Render(h.key)+" "+h.desc)
	}
	line := title + " · " + strings.Join(parts, " · ")
	if m.width > 0 {
		line = ansi.Truncate(line, m.width, "…")
	}
	return line
}
