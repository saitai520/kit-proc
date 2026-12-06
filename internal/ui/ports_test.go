package ui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"kit-proc/internal/proc"
)

// --- Task 10: 端口列 + 端口搜索(Model 接线) ---

// portsStub 端口数据源: 可注入快照与错误, 记录调用次数(验证异步不阻塞)。
type portsStub struct {
	noopActions
	calls int
	err   error
}

func (s *portsStub) List() ([]proc.Process, error) {
	return []proc.Process{
		{PID: 601, User: "explore", State: proc.StateRun, CPU: 12.6, Cmd: "node dev-server.js"},
		{PID: 522, User: "postgres", State: proc.StateRun, CPU: 2.4, Cmd: "postgres: walwriter"},
		{PID: 733, User: "explore", State: proc.StateSleep, Cmd: "go build"},
	}, nil
}

func (s *portsStub) Ports() (map[int][]int, error) {
	s.calls++
	if s.err != nil {
		return nil, s.err
	}
	return map[int][]int{601: {3000, 3001}, 522: {5432}}, nil
}

// runCmd 执行命令并解包 tea.Batch, 返回首个真实消息。
func runCmd(cmd tea.Cmd) tea.Msg {
	msg := cmd()
	if bm, ok := msg.(tea.BatchMsg); ok {
		for _, c := range bm {
			if c != nil {
				return runCmd(c)
			}
		}
	}
	return msg
}

// drivePortCycle 模拟一次端口采集周期: 触发 tick → 执行异步命令 → 回填。
func drivePortCycle(t *testing.T, m Model, src *portsStub) Model {
	t.Helper()
	calls := src.calls
	next, cmd := m.Update(portsTickMsg{})
	if cmd == nil {
		t.Fatal("端口 tick 应返回异步采集命令")
	}
	if src.calls != calls {
		t.Fatalf("Update 不得同步调用 Ports, 期望 %d 次, 实得 %d 次", calls, src.calls)
	}
	mm, _ := next.(Model).Update(runCmd(cmd))
	return mm.(Model)
}

// 异步降频采集: tick 触发异步命令(不阻塞), 回填后 Port/端口列/搜索/详情/树一致。
func TestPortsAsyncLoadBackfillAndRender(t *testing.T) {
	src := &portsStub{}
	m := New(src)
	if src.calls != 0 {
		t.Fatalf("New 不得同步调用 Ports, 实得 %d 次", src.calls)
	}
	m = drivePortCycle(t, m, src)
	if src.calls != 1 {
		t.Fatalf("异步命令应调用一次 Ports, 实得 %d", src.calls)
	}
	// Port 回填 + 端口列完整渲染多端口(Ticket 12)
	if m.filtered[0].Port != 3000 {
		t.Errorf("端口应回填 3000, 实得 %d", m.filtered[0].Port)
	}
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	out := m.View()
	if !strings.Contains(out, ":3000") {
		t.Errorf("端口列应渲染 :3000: %q", out)
	}
	if !strings.Contains(out, ":3000,:3001") {
		t.Errorf("多端口应完整渲染 :3000,:3001: %q", out)
	}
	if !strings.Contains(out, ":5432") {
		t.Errorf("postgres 应渲染 :5432: %q", out)
	}
	// 搜索 ":3000" 可过滤出对应进程
	m.opts.Query = ":3000"
	m.applyFilter()
	if len(m.filtered) != 1 || m.filtered[0].PID != 601 {
		t.Errorf("搜索 :3000 应仅命中 PID 601, 实得 %v", m.filtered)
	}
	// 详情"监听端口"行与树视图元信息一致
	m.opts.Query = ""
	m.applyFilter()
	m = applyKey(m, tea.KeyEnter)
	if out := m.View(); !strings.Contains(out, "监听端口") || !strings.Contains(out, ":3000") {
		t.Errorf("详情应含监听端口行: %q", out)
	}
	m = applyKey(m, tea.KeyEnter) // 关详情
	m, _ = keyWithCmd(m, "2")     // 切树视图
	if out := m.renderTree(); !strings.Contains(out, ":3000") {
		t.Errorf("树视图元信息应含端口: %q", out)
	}
}

// 采集失败静默: 首次失败留空表(端口占位 -), 成功后再次失败保留上次结果。
func TestPortsErrorSilentKeepLast(t *testing.T) {
	src := &portsStub{err: errors.New("operation not permitted")}
	m := New(src)
	m = drivePortCycle(t, m, src)
	if src.calls != 1 {
		t.Fatalf("异步命令应调用一次 Ports, 实得 %d", src.calls)
	}
	if m.filtered[0].Port != 0 {
		t.Errorf("采集失败应静默留空, 实得 Port=%d", m.filtered[0].Port)
	}
	if strings.Contains(m.View(), ":3000") {
		t.Error("采集失败后端口列不应出现端口")
	}
	// 成功一次后再次失败: 保留上次结果
	src.err = nil
	m = drivePortCycle(t, m, src)
	if m.filtered[0].Port != 3000 {
		t.Fatalf("成功后应回填 3000, 实得 %d", m.filtered[0].Port)
	}
	src.err = errors.New("timeout")
	m = drivePortCycle(t, m, src)
	if m.filtered[0].Port != 3000 {
		t.Errorf("再次失败应保留上次结果 3000, 实得 %d", m.filtered[0].Port)
	}
}

// 2s 主刷新(reload 重建 procs)不得丢失端口回填, 否则端口列在两次采集间闪回 "-"。
func TestPortsSurviveTwoSecondRefresh(t *testing.T) {
	src := &portsStub{}
	m := New(src)
	m = drivePortCycle(t, m, src)
	if m.filtered[0].Port != 3000 {
		t.Fatalf("前置: 端口应已回填, 实得 %d", m.filtered[0].Port)
	}
	m = applyMsg(m, refreshMsg(time.Now()))
	if m.filtered[0].Port != 3000 {
		t.Errorf("2s 刷新后端口应保留 3000, 实得 %d", m.filtered[0].Port)
	}
}

// Init 返回刷新+端口采集+端口降频的组合命令。
func TestPortsInitReturnsCommands(t *testing.T) {
	m := New(&portsStub{})
	if m.Init() == nil {
		t.Fatal("Init 应返回命令(refresh/ports)")
	}
}
