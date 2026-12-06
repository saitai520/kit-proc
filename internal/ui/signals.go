// signals.go 信号确认与 renice 弹窗: 纯校验函数 + 弹窗按键处理 + 模态渲染。
// 裁定: k=终止确认弹窗(SIGTERM/SIGKILL 危险标记/SIGHUP), p=SIGSTOP, r=SIGCONT,
// n=renice; 模态打开期间键盘限域于弹窗; 结果以页脚消息呈现, 3 秒后恢复状态行。
package ui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"kit-proc/internal/proc"
)

// sigOption 终止确认弹窗的一个选项; SIGKILL 带危险标记。
type sigOption struct {
	sig    proc.Signal
	danger bool
}

var sigOptions = []sigOption{
	{proc.SigTerm, false},
	{proc.SigKill, true},
	{proc.SigHup, false},
}

// ParseNice 校验 renice 输入: 严格十进制整数且在 -20..19。
func ParseNice(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("非法 nice 值: %q 不是整数", s)
	}
	if n < -20 || n > 19 {
		return 0, fmt.Errorf("nice 值超出范围 -20..19: %d", n)
	}
	return n, nil
}

// handleSignalKeys 终止确认弹窗按键: 上下选择, Enter 确认发送, Esc 取消。
func (m Model) handleSignalKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyUp:
		if m.sigIdx > 0 {
			m.sigIdx--
		}
	case tea.KeyDown:
		if m.sigIdx < len(sigOptions)-1 {
			m.sigIdx++
		}
	case tea.KeyEnter:
		m.sigOpen = false
		return m.sendSignal(sigOptions[m.sigIdx].sig)
	case tea.KeyEsc:
		m.sigOpen = false
	}
	return m, nil
}

// handleReniceKeys renice 弹窗按键: rune 输入/退格, Enter 校验并应用, Esc 取消。
// 非法输入行内报错, 弹窗保持打开。
func (m Model) handleReniceKeys(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyRunes:
		m.reniceBuf += string(msg.Runes)
		m.reniceErr = ""
	case tea.KeyBackspace, tea.KeyDelete:
		r := []rune(m.reniceBuf)
		if len(r) > 0 {
			m.reniceBuf = string(r[:len(r)-1])
		}
		m.reniceErr = ""
	case tea.KeyEnter:
		n, err := ParseNice(m.reniceBuf)
		if err != nil {
			m.reniceErr = err.Error()
			return m, nil
		}
		p := m.selected()
		m.reniceOpen = false
		if err := m.source.Renice(p.PID, n); err != nil {
			return m.withMsgf(true, "renice 失败 (PID %d): %v", p.PID, err)
		}
		m.reload()
		m.applyFilter()
		return m.withMsgf(false, "已将 PID %d nice 调整为 %d", p.PID, n)
	case tea.KeyEsc:
		m.reniceOpen = false
	}
	return m, nil
}

// sendSignal 对当前选中进程发送信号, 刷新数据并以页脚消息呈现结果。
func (m Model) sendSignal(sig proc.Signal) (tea.Model, tea.Cmd) {
	if len(m.filtered) == 0 {
		return m, nil
	}
	p := m.selected()
	if err := m.source.Signal(p.PID, sig); err != nil {
		return m.withMsgf(true, "%s 失败 (PID %d): %v", sig, p.PID, err)
	}
	m.reload()
	m.applyFilter()
	return m.withMsgf(false, "已向 PID %d 发送 %s", p.PID, sig)
}

// msgTimeoutMsg 页脚消息超时; 携带世代号, 过期世代不清新消息。
type msgTimeoutMsg struct{ gen int }

// withMsgf 设置页脚消息并安排 3 秒后恢复状态行。
func (m Model) withMsgf(isErr bool, format string, args ...any) (tea.Model, tea.Cmd) {
	m.msg = fmt.Sprintf(format, args...)
	m.msgErr = isErr
	m.msgGen++
	gen := m.msgGen
	return m, tea.Tick(3*time.Second, func(t time.Time) tea.Msg { return msgTimeoutMsg{gen} })
}

// renderSignalDialog 终止确认弹窗(确定性输出, 可断言)。
func (m Model) renderSignalDialog() string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("── 终止进程 PID %d ──\n", m.selected().PID))
	for i, o := range sigOptions {
		if i == m.sigIdx {
			b.WriteString("▸ ")
		} else {
			b.WriteString("  ")
		}
		if o.danger {
			b.WriteString(dangerStyle.Render("! " + string(o.sig)))
		} else {
			b.WriteString(string(o.sig))
		}
		b.WriteString("\n")
	}
	b.WriteString("↑↓ 选择 · Enter 确认 · Esc 取消")
	return dialogStyle.Render(b.String())
}

// renderReniceDialog renice 输入弹窗(确定性输出, 可断言)。
func (m Model) renderReniceDialog() string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("── renice PID %d ──\n", m.selected().PID))
	b.WriteString("nice 值: " + m.reniceBuf + "▏\n")
	if m.reniceErr != "" {
		b.WriteString(dangerStyle.Render(m.reniceErr))
	} else {
		b.WriteString("范围 -20..19")
	}
	b.WriteString("\nEnter 确认 · Esc 取消")
	return dialogStyle.Render(b.String())
}

// overlayDialog 模态期间整屏替换为居中弹窗盒(键盘已被限域, 全屏覆盖即模态)。
func (m Model) overlayDialog(box string) string {
	return lipgloss.Place(max(m.width, 10), max(m.height, 6), lipgloss.Center, lipgloss.Center, box)
}
