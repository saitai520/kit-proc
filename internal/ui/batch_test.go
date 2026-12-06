package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"kit-proc/internal/proc"
)

// --- 群发目标计算(纯函数) ---

func TestResolveTargetsMarksPriority(t *testing.T) {
	procs := newActionStub().procs
	got := resolveTargets(map[int]bool{88: true}, procs, procs[0], true)
	if len(got) != 1 || got[0] != 88 {
		t.Fatalf("有标记时应只作用标记 pid, 实得 %v", got)
	}
}

// 标记集合按 procs 顺序输出, 多个标记全量生效。
func TestResolveTargetsMarksOrderedByProcs(t *testing.T) {
	procs := newActionStub().procs
	got := resolveTargets(map[int]bool{88: true, 401: true}, procs, proc.Process{}, false)
	if len(got) != 2 || got[0] != 401 || got[1] != 88 {
		t.Fatalf("多标记应按 procs 顺序全量返回, 实得 %v", got)
	}
}

// 已消失 pid(刷新后被终止/退出)从群发目标中过滤掉。
func TestResolveTargetsFiltersVanished(t *testing.T) {
	procs := newActionStub().procs
	got := resolveTargets(map[int]bool{401: true, 99999: true}, procs, proc.Process{}, false)
	if len(got) != 1 || got[0] != 401 {
		t.Fatalf("消失 pid 应被过滤, 实得 %v", got)
	}
	if got := resolveTargets(map[int]bool{99999: true}, procs, procs[0], true); len(got) != 0 {
		t.Fatalf("标记全部消失时应得空目标而非回退选中, 实得 %v", got)
	}
}

// 无标记时回退当前选中进程。
func TestResolveTargetsFallbackToSelected(t *testing.T) {
	procs := newActionStub().procs
	got := resolveTargets(nil, procs, procs[1], true)
	if len(got) != 1 || got[0] != 88 {
		t.Fatalf("无标记应回退选中, 实得 %v", got)
	}
	if got := resolveTargets(nil, procs, proc.Process{}, false); len(got) != 0 {
		t.Fatalf("空列表应得空目标, 实得 %v", got)
	}
}

// --- Space 切换标记: 列表内联标识 + 页脚计数 ---

func TestSpaceTogglesMarkWithInlineBadgeAndFooterCount(t *testing.T) {
	src := newActionStub()
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, " ")
	out := m.View()
	if !strings.Contains(out, "[已标记]") {
		t.Errorf("标记行应内联显示 [已标记]: %q", out)
	}
	if !strings.Contains(out, "1 已标记") {
		t.Errorf("页脚应显示已标记计数: %q", out)
	}
	m = typeStr(m, " ") // 再按取消标记
	out = m.View()
	if strings.Contains(out, "[已标记]") || strings.Contains(out, "已标记") {
		t.Errorf("取消标记后不应再有标识与计数: %q", out)
	}
}

// 视图切换与过滤不丢失标记集合。
func TestMarksSurviveFilterAndViewSwitch(t *testing.T) {
	src := newActionStub()
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, " ")
	m = typeStr(m, "2") // 树视图
	m = typeStr(m, "1") // 回列表
	if !strings.Contains(m.View(), "1 已标记") {
		t.Errorf("视图切换不得丢失标记: %q", m.View())
	}
	m = typeStr(m, "/")
	m = typeStr(m, "log") // 过滤后只剩 pid 88, 标记的 401 不在视图内
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	if !strings.Contains(m.View(), "1 已标记") {
		t.Errorf("过滤不得丢失标记: %q", m.View())
	}
}

// 刷新后已消失进程的标记自动清除。
func TestRefreshPrunesVanishedMarks(t *testing.T) {
	src := newActionStub()
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = applyKey(m, tea.KeyDown)
	m = typeStr(m, " ") // 标记 pid 88
	if m.markCount() != 1 {
		t.Fatalf("应标记 1 个, 实得 %d", m.markCount())
	}
	src.procs = src.procs[:1] // pid 88 消失
	m = applyMsg(m, refreshMsg{})
	if m.markCount() != 0 {
		t.Fatalf("刷新后消失进程的标记应被清除, 实得 %d", m.markCount())
	}
}

// --- 群发: 弹窗表述批量数量 + 逐个发送 ---

func TestBatchKillDialogSaysNProcesses(t *testing.T) {
	m := New(newActionStub())
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, " ")          // 标记 401
	m = applyKey(m, tea.KeyDown) // 移到 88
	m = typeStr(m, " ")          // 标记 88
	m = typeStr(m, "k")
	out := m.View()
	if !strings.Contains(out, "终止 2 个进程") {
		t.Errorf("批量弹窗应以数量表述: %q", out)
	}
	if strings.Contains(out, "终止进程 PID") {
		t.Errorf("批量弹窗不应表述单个 PID: %q", out)
	}
}

func TestBatchKillSendsToAllAndClearsMarks(t *testing.T) {
	src := newActionStub()
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, " ")
	m = applyKey(m, tea.KeyDown)
	m = typeStr(m, " ")
	m = typeStr(m, "k")
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if strings.Join(src.sigs, ",") != "401:SIGTERM,88:SIGTERM" {
		t.Fatalf("应按 procs 顺序逐个群发, 实得 %v", src.sigs)
	}
	if m.markCount() != 0 {
		t.Fatalf("终止成功后标记应自动清除, 实得 %d", m.markCount())
	}
	if !strings.Contains(m.View(), "2 个进程") {
		t.Errorf("页脚应有批量成功消息: %q", m.View())
	}
}

// SIGSTOP/SIGCONT 不清除标记(进程未终止)。
func TestBatchStopKeepsMarks(t *testing.T) {
	src := newActionStub()
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, " ")
	m = applyKey(m, tea.KeyDown)
	m = typeStr(m, " ")
	m = typeStr(m, "p")
	if strings.Join(src.sigs, ",") != "401:SIGSTOP,88:SIGSTOP" {
		t.Fatalf("p 应群发 SIGSTOP, 实得 %v", src.sigs)
	}
	if m.markCount() != 2 {
		t.Fatalf("SIGSTOP 不得清除标记, 实得 %d", m.markCount())
	}
}

// 批量 renice: 逐个调用, 弹窗与消息以数量表述。
func TestBatchReniceAppliesToAll(t *testing.T) {
	src := newActionStub()
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, " ")
	m = applyKey(m, tea.KeyDown)
	m = typeStr(m, " ")
	m = typeStr(m, "n")
	if !strings.Contains(m.View(), "renice 2 个进程") {
		t.Errorf("renice 批量弹窗应以数量表述: %q", m.View())
	}
	// Important-4: 打开时预填首个目标(标记 401)的 NI=5, 退格清空后再键入
	if m.reniceBuf != "5" {
		t.Fatalf("批量打开应预填首个目标 NI=5, 实得 %q", m.reniceBuf)
	}
	m = applyKey(m, tea.KeyBackspace)
	m = typeStr(m, "5")
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if strings.Join(src.nices, ",") != "401:5,88:5" {
		t.Fatalf("应逐个群发 renice, 实得 %v", src.nices)
	}
	if !strings.Contains(m.View(), "2 个进程") {
		t.Errorf("页脚应有批量成功消息: %q", m.View())
	}
}

// 无标记时回退原行为(选中进程, 单 PID 表述)。
func TestNoMarksKeepsSingleBehavior(t *testing.T) {
	src := newActionStub()
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, "k")
	if !strings.Contains(m.View(), "终止进程 PID 401") {
		t.Errorf("无标记弹窗应保持单 PID 表述: %q", m.View())
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if strings.Join(src.sigs, ",") != "401:SIGTERM" {
		t.Fatalf("无标记应只发选中进程, 实得 %v", src.sigs)
	}
}

// failPIDStub 对指定 pid 的 Signal 返回错误, 其余走 actionStub。
type failPIDStub struct {
	*actionStub
	failPID int
}

func (s *failPIDStub) Signal(pid int, sig proc.Signal) error {
	if pid == s.failPID {
		return errors.New("EPERM: operation not permitted")
	}
	return s.actionStub.Signal(pid, sig)
}

// 群发部分失败: 以错误页脚消息呈现, 不静默。
func TestBatchSignalPartialFailureShowsError(t *testing.T) {
	src := &failPIDStub{actionStub: newActionStub(), failPID: 88}
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, " ")
	m = applyKey(m, tea.KeyDown)
	m = typeStr(m, " ")
	m = typeStr(m, "k")
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	out := m.View()
	if !strings.Contains(out, "失败") || !strings.Contains(out, "EPERM") {
		t.Errorf("部分失败应呈现错误消息: %q", out)
	}
}
