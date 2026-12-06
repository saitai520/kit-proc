// help.go 帮助浮层 + 页脚按键提示: ? 打开/Esc 关闭(模态限域), 内容按视图区分;
// 提示栏常驻页脚(与状态行上下两行), 随当前视图切换。
package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// keyHint 一条按键提示。
type keyHint struct{ key, desc string }

// listHints/treeHints/通用提示: 覆盖当前实际生效的全部快捷键(与 handleKeys 一致)。
var listHints = []keyHint{
	{"j/k", "移动"}, {"space", "标记"}, {"enter", "详情"}, {"h/l", "详情翻页"},
	{"k", "终止"}, {"n", "优先级"}, {"p", "暂停"}, {"r", "继续"},
	{"s", "状态"}, {"u", "用户"}, {"/", "搜索"}, {"x", "清过滤"},
	{"tab", "排序列"}, {"shift+tab", "反选列"}, {"`", "方向"}, {"1/2", "视图"},
	{"F5", "刷新"}, {"?", "帮助"}, {"q", "退出"}, {"ctrl+c", "退出"},
}

var treeHints = []keyHint{
	{"j/k", "移动"}, {"1/2", "视图"}, {"F5", "刷新"}, {"?", "帮助"}, {"q", "退出"},
}

// handleHelpKeys 帮助浮层按键: 仅 Esc 关闭, 其余吞掉(模态限域)。
func (m Model) handleHelpKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if msg.Type == tea.KeyEsc {
		m.helpOpen = false
	}
	return m, nil
}

// renderHelp 帮助浮层: 按视图分区列出全部快捷键。
func (m Model) renderHelp() string {
	var b strings.Builder
	b.WriteString("── 快捷键帮助 (Esc 关闭) ──\n")
	section := func(title string, hints []keyHint) {
		b.WriteString(title + "\n")
		for _, h := range hints {
			b.WriteString("  " + hintStyle.Render(padEnd(h.key, 8)) + " " + h.desc + "\n")
		}
	}
	section("· 列表视图", listHints)
	section("· 树视图", treeHints)
	return dialogStyle.Render(strings.TrimRight(b.String(), "\n"))
}

// hintLine 页脚按键提示行, 与当前视图语义一致。
func (m Model) hintLine() string {
	hints := listHints
	title := "列表视图"
	if m.view == 1 {
		hints, title = treeHints, "树视图"
	}
	parts := make([]string, 0, len(hints))
	for _, h := range hints {
		parts = append(parts, hintStyle.Render(h.key)+" "+h.desc)
	}
	return title + " · " + strings.Join(parts, " · ")
}
