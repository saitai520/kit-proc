// finalfix_test.go 终审修复波回归测试:
// Critical-1/Important-1 树视图光标与操作目标错位 + 详情面板在树视图消失;
// Important-2 View 每帧同步 ps; Minor-1 信号/renice 后端口列闪空。
package ui

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"kit-proc/internal/proc"
)

// treeActionStub 树形数据 + 信号记录: treeProcs 的树行序与 filtered 序不同
// (树行: 111,1,10,20,11,99,112; filtered 按 CPU 降序: 111,10,20,1,11,99,112)。
type treeActionStub struct {
	noopActions
	sigs []string
}

func (s *treeActionStub) List() ([]proc.Process, error) { return treeProcs(), nil }

func (s *treeActionStub) Signal(pid int, sig proc.Signal) error {
	s.sigs = append(s.sigs, fmt.Sprintf("%d:%s", pid, sig))
	return nil
}

// Critical-1 回归: 树视图光标指向第 2 行(高亮 PID 1)时, k 弹窗与 Enter 发送的
// 目标必须是高亮行 PID 1, 而非 filtered[1] 的 PID 10。
func TestTreeViewKillTargetsHighlightedRow(t *testing.T) {
	src := &treeActionStub{}
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m.view = 1
	m.cursor = 1 // 树行序第 2 行 = PID 1 (launchd)
	if got := m.treeRows()[m.cursor].Proc.PID; got != 1 {
		t.Fatalf("前置: 高亮行应为 PID 1, 实得 %d", got)
	}
	if got := m.filtered[m.cursor].PID; got == 1 {
		t.Fatalf("前置: filtered[%d] 不应也是 PID 1 (错位场景失效)", m.cursor)
	}
	m = typeStr(m, "k")
	if !m.sigOpen {
		t.Fatal("k 应打开终止确认弹窗")
	}
	out := m.View()
	if !strings.Contains(out, "终止进程 PID 1") {
		t.Errorf("弹窗应对准高亮行 PID 1: %q", out)
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if strings.Join(src.sigs, ",") != "1:SIGTERM" {
		t.Fatalf("树视图 k+Enter 应发送 1:SIGTERM(高亮行), 实得 %v", src.sigs)
	}
}

// Important-1 回归: 树视图下 detailOpen 时详情面板应渲染且显示高亮行 PID。
func TestTreeViewDetailRendersHighlightedRow(t *testing.T) {
	m := New(&treeActionStub{})
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m.view = 1
	m.cursor = 1 // 高亮 PID 1
	m.detailOpen = true
	out := m.View()
	if !strings.Contains(out, "进程详情") {
		t.Errorf("树视图下详情面板应可见: %q", out)
	}
	if !strings.Contains(out, "PID:    1") || !strings.Contains(out, "launchd") {
		t.Errorf("详情面板应显示高亮行 PID 1 (launchd): %q", out)
	}
	// h 切页在树视图仍生效(面板可见可切换)
	m2 := typeStr(m, "l")
	if m2.tab != 1 {
		t.Fatalf("树视图下 l 应切到线程页, 实得 tab=%d", m2.tab)
	}
	if !strings.Contains(m2.View(), "进程详情") {
		t.Errorf("切页后详情面板仍应可见: %q", m2.View())
	}
}

// Important-2 回归: 加载失败后 View 只读缓存错误, 不得每帧同步调 source.List()。
type errListStub struct {
	noopActions
	calls int
}

func (s *errListStub) List() ([]proc.Process, error) {
	s.calls++
	return nil, errors.New("boom")
}

func TestViewLoadErrorCachedNotRefetched(t *testing.T) {
	src := &errListStub{}
	m := New(src) // New 内 reload 一次
	if src.calls != 1 {
		t.Fatalf("New 应恰好采样一次, 实得 %d", src.calls)
	}
	for i := 0; i < 3; i++ {
		if out := m.View(); !strings.Contains(out, "读取进程失败: boom") {
			t.Errorf("第 %d 次渲染应呈现缓存错误: %q", i, out)
		}
	}
	if src.calls != 1 {
		t.Fatalf("View 不得同步调 source.List(), 期望仍 1 次, 实得 %d", src.calls)
	}
}

// Minor-1 回归: 信号操作后端口列应保留(与刷新路径一致), 不闪空。
type portActionStub struct {
	noopActions
	sigs []string
}

func (s *portActionStub) List() ([]proc.Process, error) {
	return []proc.Process{{PID: 601, User: "e", State: proc.StateRun, CPU: 5, Cmd: "node"}}, nil
}

func (s *portActionStub) Ports() (map[int][]int, error) { return map[int][]int{601: {3000}}, nil }

func (s *portActionStub) Signal(pid int, sig proc.Signal) error {
	s.sigs = append(s.sigs, fmt.Sprintf("%d:%s", pid, sig))
	return nil
}

func TestSignalKeepsPortsBackfill(t *testing.T) {
	src := &portActionStub{}
	m := New(src)
	next, cmd := m.Update(portsTickMsg{})
	m = update(next.(Model), runCmd(cmd))
	if m.filtered[0].Port != 3000 {
		t.Fatalf("前置: 端口回填后应 3000, 实得 %d", m.filtered[0].Port)
	}
	m = typeStr(m, "p")
	if strings.Join(src.sigs, ",") != "601:SIGSTOP" {
		t.Fatalf("前置: p 应发送 601:SIGSTOP, 实得 %v", src.sigs)
	}
	if m.filtered[0].Port != 3000 {
		t.Errorf("信号操作后端口列不应闪空, 期望 3000, 实得 %d", m.filtered[0].Port)
	}
}
