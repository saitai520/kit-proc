// Ticket 14: ctrl+c 全局直通退出 + 详情面板专用关闭键。
package ui

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/exp/teatest"
	"kit-proc/internal/store"
)

// isQuitCmd 断言命令正是 tea.Quit(按函数指针比较, 排除误配的其他命令)。
func isQuitCmd(t *testing.T, cmd tea.Cmd) bool {
	t.Helper()
	return cmd != nil && reflect.ValueOf(cmd).Pointer() == reflect.ValueOf(tea.Quit).Pointer()
}

// TestCtrlCQuitsFromAnyState 任何模态/浮层/搜索聚焦/下拉状态下 ctrl+c 均直通退出。
func TestCtrlCQuitsFromAnyState(t *testing.T) {
	cases := map[string]func(m Model) Model{
		"列表态":      func(m Model) Model { return m },
		"详情面板":     func(m Model) Model { m.detailOpen = true; return m },
		"信号弹窗":     func(m Model) Model { m.sigOpen = true; return m },
		"renice弹窗": func(m Model) Model { m.reniceOpen = true; return m },
		"帮助浮层":     func(m Model) Model { m.helpOpen = true; return m },
		"搜索聚焦":     func(m Model) Model { m.searchFocus = true; return m },
		"用户下拉":     func(m Model) Model { m.dropOpen = true; return m },
	}
	for name, open := range cases {
		t.Run(name, func(t *testing.T) {
			m := New(procStub{})
			m = open(m)
			_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
			if !isQuitCmd(t, cmd) {
				t.Fatalf("%s 下 ctrl+c 应直通退出(返回 tea.Quit), 实得 %v", name, cmd)
			}
		})
	}
}

// 行为级(真实程序循环): 帮助浮层打开期间 ctrl+c 退出整个程序。
func TestModelCtrlCQuitsFromHelpModal(t *testing.T) {
	tm := newTestModel(t)
	waitFor(t, tm, "PID")
	tm.Type("?")
	waitFor(t, tm, "快捷键帮助")
	tm.Send(tea.KeyMsg{Type: tea.KeyCtrlC})
	tm.WaitFinished(t, teatest.WithFinalTimeout(3*time.Second))
}

// ctrl+c 退出前同步落盘 UI 记忆(debounce 未到期也不丢)。
func TestCtrlCPersistsBeforeQuit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ui-state.json")
	m := newWithStore(procStub{}, path)
	m = typeStr(m, "2") // 切树视图(记忆项, 未触发 debounce 写盘)
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if !isQuitCmd(t, cmd) {
		t.Fatal("ctrl+c 应返回退出命令")
	}
	st, err := store.Load(path)
	if err != nil {
		t.Fatalf("ctrl+c 退出前应同步落盘: %v", err)
	}
	if st.View != 1 {
		t.Errorf("落盘应含树视图记忆, 实得 View=%d", st.View)
	}
}

// 详情面板头部可见关闭入口 + 专用键位 c 关闭(与 Esc 同路径)。
func TestDetailCloseKeyRendersAndCloses(t *testing.T) {
	m := New(twoUserStub{})
	m = applyKey(m, tea.KeyEnter)
	if !m.detailOpen {
		t.Fatal("Enter 应打开详情面板")
	}
	out := m.View()
	if !strings.Contains(out, "[✕]关闭(c)") {
		t.Errorf("详情面板头部应显示关闭入口 [✕]关闭(c): %q", out)
	}
	m = typeStr(m, "c")
	if m.detailOpen {
		t.Fatal("c 应关闭详情面板")
	}
}

// 帮助清单列出详情关闭键。
func TestHelpListsDetailCloseKey(t *testing.T) {
	m := New(procStub{})
	m = typeStr(m, "?")
	out := m.renderHelp()
	if !strings.Contains(out, "关闭详情面板") {
		t.Errorf("帮助应列出 c 关闭详情面板: %q", out)
	}
}
