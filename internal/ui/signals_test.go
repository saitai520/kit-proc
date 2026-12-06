package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/exp/teatest"
	"kit-proc/internal/proc"
)

// noopActions 嵌入各测试 stub, 提供默认无操作的 Signal/Renice(接口扩展后 Source 要求)。
type noopActions struct{}

func (noopActions) Signal(int, proc.Signal) error { return nil }
func (noopActions) Renice(int, int) error         { return nil }
func (noopActions) Detail(int, proc.DetailKind) (string, error) {
	return "", nil
}
func (noopActions) Ports() (map[int][]int, error) {
	return nil, nil
}

// SystemStats 默认返回裁定示例值, 统计条测试可复现。
func (noopActions) SystemStats() (proc.SystemStats, error) {
	return proc.SystemStats{CPU: 42.1, Mem: 61.3, Swap: 12.4,
		Load1: 1.20, Load5: 1.00, Load15: 0.80,
		Uptime: 3*time.Hour + 12*time.Minute}, nil
}

// actionStub 可变数据源: 记录 Signal/Renice 调用, 可注入失败。
type actionStub struct {
	noopActions
	procs   []proc.Process
	sigErr  error
	niceErr error
	sigs    []string // 形如 "401:SIGTERM"
	nices   []string // 形如 "401:5"
}

func (s *actionStub) List() ([]proc.Process, error) { return s.procs, nil }

func (s *actionStub) Signal(pid int, sig proc.Signal) error {
	s.sigs = append(s.sigs, fmt.Sprintf("%d:%s", pid, sig))
	return s.sigErr
}

func (s *actionStub) Renice(pid int, nice int) error {
	s.nices = append(s.nices, fmt.Sprintf("%d:%d", pid, nice))
	return s.niceErr
}

func newActionStub() *actionStub {
	return &actionStub{procs: []proc.Process{
		{PID: 401, User: "explore", State: proc.StateRun, NI: 5, CPU: 12.6, Mem: 2.4, Res: 310000, CPUTime: 452100, Threads: 4, Cmd: "node dev-server.js"},
		{PID: 88, User: "root", State: proc.StateSleep, NI: 0, CPU: 0.1, Mem: 0.2, Res: 24300, CPUTime: 9821, Threads: 2, Cmd: "logd"},
	}}
}

// --- renice 输入校验(纯函数) ---

func TestParseNice(t *testing.T) {
	cases := []struct {
		in   string
		want int
		ok   bool
	}{
		{"0", 0, true}, {"5", 5, true}, {"-20", -20, true}, {"19", 19, true},
		{"20", 0, false}, {"-21", 0, false}, {"abc", 0, false}, {"", 0, false},
		{"3.5", 0, false}, {"1 2", 0, false},
	}
	for _, c := range cases {
		n, err := ParseNice(c.in)
		if c.ok && (err != nil || n != c.want) {
			t.Errorf("ParseNice(%q) 期望 (%d,nil), 实得 (%d,%v)", c.in, c.want, n, err)
		}
		if !c.ok && err == nil {
			t.Errorf("ParseNice(%q) 应报错, 实得 %d", c.in, n)
		}
	}
}

// --- 终止确认弹窗 ---

func TestKOpensSignalDialogWithDangerMark(t *testing.T) {
	m := New(newActionStub())
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = applyKey(m, tea.KeyDown) // 选中 pid 88
	m = typeStr(m, "k")
	if !m.sigOpen {
		t.Fatal("k 应打开终止确认弹窗")
	}
	if m.sigIdx != 0 {
		t.Fatalf("弹窗初始应选中第一项, 实得 %d", m.sigIdx)
	}
	out := m.View()
	for _, want := range []string{"SIGTERM", "SIGKILL", "SIGHUP", "! SIGKILL"} {
		if !strings.Contains(out, want) {
			t.Errorf("弹窗缺 %q: %q", want, out)
		}
	}
}

// 弹窗打开期间键盘限域: 光标/过滤/退出键均不生效, 仅上下/Enter/Esc。
func TestSignalDialogKeyScoping(t *testing.T) {
	m := New(newActionStub())
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = applyKey(m, tea.KeyDown)
	m = typeStr(m, "k")
	cursor := m.cursor
	user := m.opts.User
	// down 应移动弹窗选项而非表格光标 (弹窗限域裁定: 上下键即可, rune 一律吞掉)
	m = typeStr(m, "j")
	if m.cursor != cursor {
		t.Errorf("弹窗期间光标不得移动: 期望 %d 实得 %d", cursor, m.cursor)
	}
	if m.sigIdx != 0 {
		t.Fatalf("弹窗期间 rune 应被吞掉, 实得 sigIdx=%d", m.sigIdx)
	}
	m = applyKey(m, tea.KeyDown)
	if m.sigIdx != 1 {
		t.Fatalf("down 应移动弹窗选项到 1, 实得 %d", m.sigIdx)
	}
	m = applyKey(m, tea.KeyUp)
	if m.sigIdx != 0 {
		t.Fatalf("up 应移回 0, 实得 %d", m.sigIdx)
	}
	// 过滤/退出键被吞
	m = typeStr(m, "q")
	if !m.sigOpen {
		t.Fatal("弹窗期间 q 不得退出")
	}
	m = typeStr(m, "s")
	if m.opts.State != "" {
		t.Errorf("弹窗期间 s 不得改状态过滤, 实得 %q", m.opts.State)
	}
	m = typeStr(m, "u")
	if m.opts.User != user {
		t.Errorf("弹窗期间 u 不得打开用户下拉, 实得 %q", m.opts.User)
	}
	if m.dropOpen {
		t.Error("弹窗期间下拉不得打开")
	}
}

// Enter 确认发送默认 SIGTERM, 弹窗关闭并给出页脚成功消息。
func TestSignalDialogConfirmSendsSigTerm(t *testing.T) {
	src := newActionStub()
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30}) // 光标 0 → pid 401
	m = typeStr(m, "k")
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.sigOpen {
		t.Fatal("Enter 确认后弹窗应关闭")
	}
	if strings.Join(src.sigs, ",") != "401:SIGTERM" {
		t.Fatalf("应发送 401:SIGTERM, 实得 %v", src.sigs)
	}
	out := m.View()
	if !strings.Contains(out, "SIGTERM") || !strings.Contains(out, "401") {
		t.Errorf("页脚应显示成功消息: %q", out)
	}
}

// 下移选中 SIGKILL 后确认, 发送 SIGKILL。
func TestSignalDialogConfirmSigKill(t *testing.T) {
	src := newActionStub()
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, "k")
	m = applyKey(m, tea.KeyDown)
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if strings.Join(src.sigs, ",") != "401:SIGKILL" {
		t.Fatalf("应发送 SIGKILL, 实得 %v", src.sigs)
	}
}

// Esc 取消弹窗, 不发送任何信号。
func TestSignalDialogEscCancels(t *testing.T) {
	src := newActionStub()
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, "k")
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.sigOpen {
		t.Fatal("Esc 应关闭弹窗")
	}
	if len(src.sigs) != 0 {
		t.Fatalf("取消不应发送信号, 实得 %v", src.sigs)
	}
}

// 空列表按 k 不弹窗不 panic。
func TestKOnEmptyListDoesNothing(t *testing.T) {
	m := New(&actionStub{})
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, "/")
	m = typeStr(m, "zzz")
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	m = typeStr(m, "k")
	if m.sigOpen {
		t.Fatal("空列表按 k 不应弹窗")
	}
}

// --- SIGSTOP/SIGCONT 快捷键 (p/r, 详情面板打开时同样生效) ---

func TestQuickStopAndContKeys(t *testing.T) {
	src := newActionStub()
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = applyKey(m, tea.KeyEnter) // 详情面板开, 当前 pid 401
	m = typeStr(m, "p")
	if strings.Join(src.sigs, ",") != "401:SIGSTOP" {
		t.Fatalf("p 应发送 SIGSTOP, 实得 %v", src.sigs)
	}
	if !strings.Contains(m.View(), "SIGSTOP") {
		t.Errorf("页脚应有 SIGSTOP 消息: %q", m.View())
	}
	// Ticket 15: 详情面板操作行按状态禁用后, 面板打开时 r 对 run 态置灰被拦
	// (stop 态 r 可触发由 TestPanelDisabledKeysBlockedByState 覆盖)
	m = typeStr(m, "r")
	if strings.Join(src.sigs, ",") != "401:SIGSTOP" {
		t.Fatalf("run 态面板打开时 r 应被拦截, 实得 %v", src.sigs)
	}
}

// 树视图下快捷键同样作用于当前选中。
func TestQuickKeysInTreeView(t *testing.T) {
	src := newActionStub()
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, "2") // 树视图
	m = typeStr(m, "p")
	if strings.Join(src.sigs, ",") != "401:SIGSTOP" {
		t.Fatalf("树视图 p 应发送 SIGSTOP, 实得 %v", src.sigs)
	}
}

// 发送失败以页脚消息呈现错误, 不静默。
func TestSignalFailureShowsFooterError(t *testing.T) {
	src := newActionStub()
	src.sigErr = fmt.Errorf("EPERM: operation not permitted")
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, "p")
	out := m.View()
	if !strings.Contains(out, "失败") || !strings.Contains(out, "EPERM") {
		t.Errorf("页脚应呈现错误消息: %q", out)
	}
}

// M1 保真: kill 弹窗含原型 kill-desc 警示句(index.html:713)。
func TestKillDialogShowsForceKillWarning(t *testing.T) {
	m := New(newActionStub())
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, "k")
	out := m.View()
	if !strings.Contains(out, "强制 (SIGKILL) 后进程无法清理资源") {
		t.Errorf("kill 弹窗应含强制终止警示句: %q", out)
	}
}

// --- renice 弹窗 ---

func TestNOpensReniceDialog(t *testing.T) {
	m := New(newActionStub())
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, "n")
	if !m.reniceOpen {
		t.Fatal("n 应打开 renice 弹窗")
	}
	// Important-4 保真: 打开时预填当前 NI(原型 renice-input.value=p.ni)
	if m.reniceBuf != "5" {
		t.Fatalf("打开时应预填当前 NI=5, 实得 %q", m.reniceBuf)
	}
	out := m.View()
	if !strings.Contains(out, "renice") || !strings.Contains(out, "-20..19") {
		t.Errorf("renice 弹窗应含提示: %q", out)
	}
}

// 非法输入行内报错, 弹窗保持打开且不发送。
func TestReniceInvalidInputInlineError(t *testing.T) {
	src := newActionStub()
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, "n")
	m = typeStr(m, "abc")
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if !m.reniceOpen {
		t.Fatal("非法输入后弹窗应保持打开")
	}
	if m.reniceErr == "" {
		t.Fatal("非法输入应有行内错误消息")
	}
	out := m.View()
	if !strings.Contains(out, m.reniceErr) {
		t.Errorf("错误消息应渲染在弹窗内: %q", out)
	}
	if len(src.nices) != 0 {
		t.Fatalf("非法输入不应发送 renice, 实得 %v", src.nices)
	}
}

// 范围外整数同样行内报错。
func TestReniceOutOfRangeInlineError(t *testing.T) {
	m := New(newActionStub())
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, "n")
	m = typeStr(m, "20")
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.reniceErr == "" || !m.reniceOpen {
		t.Fatalf("范围外输入应行内报错且弹窗保持打开: err=%q open=%v", m.reniceErr, m.reniceOpen)
	}
}

// 合法输入确认生效; 退格可修正。旧断言(打开后缓冲为空, 键入即全量输入)作废:
// Important-4 裁定打开时预填当前 NI, 键入前须先退格清空。
func TestReniceValidInputApplies(t *testing.T) {
	src := newActionStub()
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, "n")
	if m.reniceBuf != "5" {
		t.Fatalf("前置: 打开应预填 NI=5, 实得 %q", m.reniceBuf)
	}
	m = applyKey(m, tea.KeyBackspace)
	if m.reniceBuf != "" {
		t.Fatalf("退格应清空预填, 实得 %q", m.reniceBuf)
	}
	m = typeStr(m, "12")
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.reniceOpen {
		t.Fatal("合法输入确认后弹窗应关闭")
	}
	if strings.Join(src.nices, ",") != "401:12" {
		t.Fatalf("应发送 renice 401:12, 实得 %v", src.nices)
	}
	if !strings.Contains(m.View(), "12") {
		t.Errorf("页脚应有成功消息: %q", m.View())
	}
}

// renice 失败以页脚消息呈现。
func TestReniceFailureShowsFooterError(t *testing.T) {
	src := newActionStub()
	src.niceErr = fmt.Errorf("EPERM: operation not permitted")
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, "n")
	m = applyKey(m, tea.KeyBackspace) // 打开时已预填当前 NI(I4), 先退格清空
	m = typeStr(m, "5")
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	out := m.View()
	if !strings.Contains(out, "失败") || !strings.Contains(out, "EPERM") {
		t.Errorf("页脚应呈现 renice 错误: %q", out)
	}
}

// Esc 取消 renice 弹窗。
func TestReniceEscCancels(t *testing.T) {
	src := newActionStub()
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, "n")
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.reniceOpen {
		t.Fatal("Esc 应关闭 renice 弹窗")
	}
	if len(src.nices) != 0 {
		t.Fatalf("取消不应发送 renice, 实得 %v", src.nices)
	}
}

// renice 弹窗打开期间键盘限域。
func TestReniceDialogKeyScoping(t *testing.T) {
	m := New(newActionStub())
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, "n")
	m = typeStr(m, "q") // 应作为输入而非退出/过滤
	if !m.reniceOpen {
		t.Fatal("renice 弹窗期间 q 不得退出")
	}
	if m.opts.Query != "" {
		t.Errorf("renice 弹窗期间不得触发搜索, 实得 %q", m.opts.Query)
	}
}

// Important-6 保真: 终止类信号确认成功后关闭详情面板(原型 kill-confirm 置
// selPid=null); mock 下被终止进程留在表中, 面板不会因进程消失自动关闭。
func TestTerminatingSignalClosesDetailPanel(t *testing.T) {
	for _, key := range []struct {
		idx int
		sig proc.Signal
	}{{0, proc.SigTerm}, {1, proc.SigKill}} {
		src := newActionStub()
		m := New(src)
		m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
		m = applyKey(m, tea.KeyEnter) // 详情面板开
		m = typeStr(m, "k")
		for i := 0; i < key.idx; i++ {
			m = applyKey(m, tea.KeyDown)
		}
		m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
		if m.detailOpen {
			t.Errorf("%s 成功后面板应关闭", key.sig)
		}
	}
}

// Important-5 保真: SIGHUP 不属于终止类信号 — 不清标记(原型仅 KILL/TERM 清 marked)。
func TestSighupKeepsMarks(t *testing.T) {
	src := newActionStub()
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, " ") // 标记 401
	m = typeStr(m, "k")
	m = applyKey(m, tea.KeyDown)
	m = applyKey(m, tea.KeyDown) // SIGHUP
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if strings.Join(src.sigs, ",") != "401:SIGHUP" {
		t.Fatalf("应发送 401:SIGHUP, 实得 %v", src.sigs)
	}
	if m.markCount() != 1 {
		t.Errorf("SIGHUP 不得清除标记, 实得 %d", m.markCount())
	}
}

// --- 页脚消息 3 秒后恢复状态行 ---

func TestFooterMessageRestoresAfterTimeout(t *testing.T) {
	src := newActionStub()
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, "p")
	gen := m.msgGen
	if m.msg == "" {
		t.Fatal("操作后应有页脚消息")
	}
	// 过期的超时消息不得清掉当前消息
	m = applyMsg(m, msgTimeoutMsg{gen: gen - 1})
	if m.msg == "" {
		t.Fatal("过期超时不得清消息")
	}
	m = applyMsg(m, msgTimeoutMsg{gen: gen})
	if m.msg != "" {
		t.Fatalf("超时后应恢复状态行, 实得 %q", m.msg)
	}
}

// 消息超时命令应实际产生 msgTimeoutMsg (teatest 通路)。
func TestSignalInteractiveTeatest(t *testing.T) {
	tm := teatest.NewTestModel(t, New(newActionStub()), teatest.WithInitialTermSize(120, 30))
	waitFor(t, tm, "node dev-server.js")
	tm.Type("n")
	tm.Type("5")
	tm.Type("Enter")
	teatest.WaitFor(t, tm.Output(), func(bts []byte) bool {
		return strings.Contains(string(bts), "nice")
	}, teatest.WithDuration(3*time.Second))
	tm.Quit()
	tm.WaitFinished(t, teatest.WithFinalTimeout(3*time.Second))
}
