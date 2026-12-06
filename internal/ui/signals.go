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
		targets := m.targets()
		m.reniceOpen = false
		var failErr error
		fails := 0
		for _, pid := range targets {
			if err := m.source.Renice(pid, n); err != nil {
				fails++
				if failErr == nil {
					failErr = err
				}
			}
		}
		m.reload()
		m.applyPorts() // 含 applyFilter: 端口缓存回填, 与刷新路径一致(端口列不闪空)
		label := m.targetLabel(len(targets))
		if fails > 0 {
			return m.withMsgf(true, "renice 失败 (%d/%d 个): %v", fails, len(targets), failErr)
		}
		return m.withMsgf(false, "已将 %s nice 调整为 %d", label, n)
	case tea.KeyEsc:
		m.reniceOpen = false
	}
	return m, nil
}

// sendSignal 向群发目标(标记集合优先, 无标记回退选中)发送信号, 刷新数据并以页脚消息呈现结果。
// 终止类信号发送成功后清除对应标记。
func (m Model) sendSignal(sig proc.Signal) (tea.Model, tea.Cmd) {
	targets := m.targets()
	if len(targets) == 0 {
		return m, nil
	}
	// 目标表述先算好: 终止成功会清标记, 之后 batch() 已为假
	label := m.targetLabel(len(targets))
	var failErr error
	fails := 0
	for _, pid := range targets {
		if err := m.source.Signal(pid, sig); err != nil {
			fails++
			if failErr == nil {
				failErr = err
			}
			continue
		}
		if terminatingSig(sig) {
			delete(m.marked, pid)
		}
	}
	m.reload()
	m.applyPorts() // 含 applyFilter: 端口缓存回填, 与刷新路径一致(端口列不闪空)
	// I6 保真: 终止类信号确认成功后关闭详情面板(原型 kill-confirm 置 selPid=null;
	// mock 下被终止进程留在表中, 面板不会因进程消失而自动关闭)
	if fails == 0 && terminatingSig(sig) {
		m.detailOpen = false
	}
	if fails > 0 {
		return m.withMsgf(true, "%s 失败 (%d/%d 个): %v", sig, fails, len(targets), failErr)
	}
	return m.withMsgf(false, "已向 %s 发送 %s", label, sig)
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
	// 批量(有标记)时以数量表述, 单个保持 PID 表述
	if m.batch() {
		b.WriteString(fmt.Sprintf("── 终止 %d 个进程 ──\n", len(m.targets())))
	} else {
		b.WriteString(fmt.Sprintf("── 终止进程 PID %d ──\n", m.selected().PID))
	}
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
	// 原型 kill-desc 警示句(index.html:713), 恒显
	b.WriteString(dangerStyle.Render("强制 (SIGKILL) 后进程无法清理资源。") + "\n")
	b.WriteString("↑↓ 选择 · Enter 确认 · Esc 取消")
	return dialogStyle.Render(b.String())
}

// renderReniceDialog renice 输入弹窗(确定性输出, 可断言)。
func (m Model) renderReniceDialog() string {
	var b strings.Builder
	if m.batch() {
		b.WriteString(fmt.Sprintf("── renice %d 个进程 ──\n", len(m.targets())))
	} else {
		b.WriteString(fmt.Sprintf("── renice PID %d ──\n", m.selected().PID))
	}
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
