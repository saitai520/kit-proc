package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"kit-proc/internal/proc"
)

// --- Task 9: 详情深分页(线程/fd/网络) ---

// detailStub 可注入 Detail 结果/错误的桩, 记录调用次数与参数。
type detailStub struct {
	noopActions
	calls    int
	err      error
	text     string
	lastPid  int
	lastKind proc.DetailKind
}

func (s *detailStub) List() ([]proc.Process, error) {
	return []proc.Process{
		{PID: 1, User: "u", State: proc.StateSleep, CPU: 2.0, Cmd: "one"},
		{PID: 2, User: "u", State: proc.StateSleep, CPU: 1.0, Cmd: "two"},
	}, nil
}

func (s *detailStub) Detail(pid int, kind proc.DetailKind) (string, error) {
	s.calls++
	s.lastPid, s.lastKind = pid, kind
	if s.err != nil {
		return "", s.err
	}
	return s.text, nil
}

// keyWithCmd 发送按键并保留返回的异步命令(applyKey 会丢弃)。
func keyWithCmd(m Model, s string) (Model, tea.Cmd) {
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)})
	return next.(Model), cmd
}

// openDetail 打开详情面板并返回模型。
func openDetail(t *testing.T, src proc.Source) Model {
	t.Helper()
	m := New(src)
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	return next.(Model)
}

// 懒加载 + 加载态 + 缓存: 首次切分页异步查询, 切走再切回不重复查询。
func TestDetailTabLazyLoadAndCache(t *testing.T) {
	src := &detailStub{text: "4u  TCP  *:8080 (LISTEN)"}
	m := openDetail(t, src)
	if m.tab != 0 {
		t.Fatalf("详情默认应为概览页, 实得 %d", m.tab)
	}
	if src.calls != 0 {
		t.Fatalf("概览页不应触发详情查询, 实得 %d 次", src.calls)
	}
	// l 切到线程页: Update 内不得同步调用 Detail, 返回异步命令, 渲染加载占位
	m, cmd := keyWithCmd(m, "l")
	if m.tab != 1 {
		t.Fatalf("l 应切到线程页, 实得 tab=%d", m.tab)
	}
	if src.calls != 0 {
		t.Fatalf("Update 不得阻塞调用 Detail, 实得 %d 次", src.calls)
	}
	if cmd == nil {
		t.Fatal("未缓存分页应返回异步查询命令")
	}
	if !strings.Contains(m.View(), "加载中") {
		t.Errorf("加载中占位缺失: %q", m.View())
	}
	// 异步完成回填, 结果呈现
	m = applyMsg(m, cmd())
	if src.calls != 1 || src.lastPid != 1 || src.lastKind != proc.DetailThreads {
		t.Fatalf("查询参数不符: calls=%d pid=%d kind=%s", src.calls, src.lastPid, src.lastKind)
	}
	if out := m.View(); !strings.Contains(out, "*:8080") {
		t.Errorf("查询结果未呈现: %q", out)
	}
	// 切走(概览)再切回: 缓存命中, 不重复查询
	m, cmd = keyWithCmd(m, "h")
	if m.tab != 0 || cmd != nil {
		t.Fatalf("切回概览不应发起查询, tab=%d cmd=%v", m.tab, cmd)
	}
	m, cmd = keyWithCmd(m, "l")
	if cmd != nil {
		t.Fatal("缓存命中不应再返回查询命令")
	}
	if src.calls != 1 {
		t.Fatalf("切走再切回不得重复查询, 实得 %d 次", src.calls)
	}
	if out := m.View(); !strings.Contains(out, "*:8080") {
		t.Errorf("缓存内容应呈现: %q", out)
	}
}

// 查询失败: 分页内可读文案而非空白。
func TestDetailTabFailureText(t *testing.T) {
	src := &detailStub{err: errors.New("operation not permitted")}
	m := openDetail(t, src)
	m, cmd := keyWithCmd(m, "l")
	m = applyMsg(m, cmd())
	out := m.View()
	// 注: 面板宽度会折行, 断言拆开的长词
	if !strings.Contains(out, "查询失败") || !strings.Contains(out, "permitted") {
		t.Errorf("失败文案缺失: %q", out)
	}
}

// 选中 pid 变化即失效缓存: tab 重置概览, 切分页时对新 pid 重新查询。
func TestDetailCacheResetOnPidChange(t *testing.T) {
	src := &detailStub{text: "tid 1"}
	m := openDetail(t, src)
	m, cmd := keyWithCmd(m, "l")
	m = applyMsg(m, cmd())
	if src.calls != 1 {
		t.Fatalf("前置: 首次查询应发生, 实得 %d", src.calls)
	}
	m = applyKey(m, tea.KeyDown) // 光标移到 pid 2
	if m.tab != 0 {
		t.Fatalf("pid 变化后应重置概览页, 实得 %d", m.tab)
	}
	m, cmd = keyWithCmd(m, "l")
	if cmd == nil {
		t.Fatal("pid 变化后缓存应失效, 需重新查询")
	}
	m = applyMsg(m, cmd())
	if src.calls != 2 || src.lastPid != 2 {
		t.Fatalf("应对新 pid 重新查询, 实得 calls=%d pid=%d", src.calls, src.lastPid)
	}
}

// 详情关闭时 h/l 不切换分页也不查询。
func TestDetailTabKeysIgnoredWhenClosed(t *testing.T) {
	src := &detailStub{}
	m := New(src)
	m, cmd := keyWithCmd(m, "l")
	if m.tab != 0 || cmd != nil || src.calls != 0 {
		t.Fatalf("详情关闭时 l 应无效, tab=%d cmd=%v calls=%d", m.tab, cmd, src.calls)
	}
}
