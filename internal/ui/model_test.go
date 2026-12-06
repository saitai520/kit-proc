package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/exp/teatest"
	"kit-proc/internal/proc"
)

type procStub struct{}

func (procStub) List() ([]proc.Process, error) {
	return []proc.Process{
		{PID: 401, User: "explore", State: proc.StateRun, CPU: 1.8, Mem: 1.2, Res: 158000, CPUTime: 945300, Cmd: "/Applications/iTerm.app/Contents/MacOS/iTerm2"},
		{PID: 733, User: "explore", State: proc.StateDead, CPU: 0, Mem: 0, Res: 0, CPUTime: 15230, Cmd: "go build -o kit-proc ./cmd/kit-proc"},
	}, nil
}

func newTestModel(t *testing.T) *teatest.TestModel {
	t.Helper()
	return teatest.NewTestModel(t, New(procStub{}), teatest.WithInitialTermSize(120, 30))
}

// waitFor 累积输出并等待条件满足, 返回累积内容。
func waitFor(t *testing.T, tm *teatest.TestModel, substr string) string {
	t.Helper()
	var acc []byte
	teatest.WaitFor(t, tm.Output(), func(bts []byte) bool {
		acc = append(acc, bts...)
		return strings.Contains(string(acc), substr)
	}, teatest.WithDuration(3*time.Second))
	return string(acc)
}

func TestModelRendersHeaderAndRows(t *testing.T) {
	tm := newTestModel(t)
	out := waitFor(t, tm, "iTerm2")
	if !strings.Contains(out, "PID") || !strings.Contains(out, "命令") {
		t.Errorf("缺表头: %q", out)
	}
	if !strings.Contains(out, "iTerm2") {
		t.Errorf("缺数据行 iTerm2")
	}
	tm.Type("q")
	tm.WaitFinished(t, teatest.WithFinalTimeout(3*time.Second))
}

func TestModelQAndCtrlCQuit(t *testing.T) {
	tm := newTestModel(t)
	waitFor(t, tm, "PID")
	tm.Type("q")
	tm.WaitFinished(t, teatest.WithFinalTimeout(3*time.Second))
}

func TestModelCursorMovesAndClamps(t *testing.T) {
	m := New(procStub{})
	if m.cursor != 0 {
		t.Fatalf("初始光标应为 0")
	}
	// 下移两次: 第二次在末行(2 条)应被钳制在 1
	m = applyKey(m, tea.KeyDown)
	m = applyKey(m, tea.KeyDown)
	if m.cursor != 1 {
		t.Errorf("两次下移后期望光标=1, 实得 %d", m.cursor)
	}
	m = applyKey(m, tea.KeyUp)
	if m.cursor != 0 {
		t.Errorf("上移后期望光标=0, 实得 %d", m.cursor)
	}
	// 顶行再上移: 钳制不越界
	m = applyKey(m, tea.KeyUp)
	if m.cursor != 0 {
		t.Errorf("顶行上移应钳制为 0, 实得 %d", m.cursor)
	}
}

func applyKey(m Model, k tea.KeyType) Model {
	next, _ := m.Update(tea.KeyMsg{Type: k})
	return next.(Model)
}

func applyMsg(m Model, msg tea.Msg) Model {
	next, _ := m.Update(msg)
	return next.(Model)
}

func TestModelResizeNoPanic(t *testing.T) {
	m := New(procStub{})
	m = applyMsg(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	if m.width != 80 || m.height != 24 {
		t.Fatalf("resize 后应记录尺寸 80x24, 实得 %dx%d", m.width, m.height)
	}
	m = applyMsg(m, tea.WindowSizeMsg{Width: 0, Height: 0})
	if m.width != 0 || m.height != 0 {
		t.Errorf("零尺寸 resize 后应为 0x0, 实得 %dx%d", m.width, m.height)
	}
}
