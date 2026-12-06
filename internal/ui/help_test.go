package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"kit-proc/internal/proc"
)

// countStub 记录 List 调用次数, 验证手动刷新真的触发了重采样。
type countStub struct {
	noopActions
	lists int
}

func (s *countStub) List() ([]proc.Process, error) {
	s.lists++
	return procStub{}.List()
}

func TestHelpOpenClose(t *testing.T) {
	m := New(procStub{})
	if m.helpOpen {
		t.Fatal("初始帮助应关闭")
	}
	m = typeStr(m, "?")
	if !m.helpOpen {
		t.Fatal("? 应打开帮助浮层")
	}
	out := m.View()
	if !strings.Contains(out, "快捷键") {
		t.Errorf("帮助浮层缺标题: %q", out)
	}
	// 内容覆盖全部实际生效快捷键的代表性键位
	for _, want := range []string{"q", "?", "F5", "tab", "/", "space", "k", "n", "p", "1", "2", "Esc"} {
		if !strings.Contains(out, want) {
			t.Errorf("帮助浮层缺键位 %s", want)
		}
	}
	m = applyKey(m, tea.KeyEsc)
	if m.helpOpen {
		t.Fatal("Esc 应关闭帮助浮层")
	}
}

func TestHelpModalKeyDomain(t *testing.T) {
	m := New(procStub{})
	m = typeStr(m, "?")
	before := m.cursor
	// 帮助打开期间常规按键被吞: j 不移动光标, q 不退出, / 不聚焦搜索
	m = typeStr(m, "j")
	if m.cursor != before {
		t.Errorf("帮助打开期间 j 不应移动光标")
	}
	m = typeStr(m, "/")
	if m.searchFocus {
		t.Error("帮助打开期间 / 不应聚焦搜索")
	}
	m = typeStr(m, "q")
	if m.helpOpen == false {
		// q 被吞后帮助仍需保持打开(退出仅由 Esc 关闭后生效)
		t.Fatal("帮助打开期间 q 不应关闭帮助")
	}
	if m.helpOpen {
		m = applyKey(m, tea.KeyEsc)
	}
	if m.helpOpen {
		t.Fatal("Esc 应关闭帮助")
	}
}

func TestManualRefreshTriggersReloadAndFeedback(t *testing.T) {
	src := &countStub{}
	m := New(src)
	first := src.lists
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("f5")})
	m = next.(Model)
	if src.lists != first+1 {
		t.Errorf("f5 应触发一次 List 重采样: %d → %d", first, src.lists)
	}
	if cmd == nil {
		t.Error("f5 应安排页脚消息 3 秒超时命令")
	}
	if !strings.Contains(m.View(), "已手动刷新") {
		t.Errorf("f5 后页脚应有反馈, 实得 %q", m.View())
	}
}

// Important 修复回归: 键盘路由与视图无关, 树视图页脚提示必须如实覆盖全部生效键。
func TestTreeHintCoversAllEffectiveKeys(t *testing.T) {
	m := New(procStub{})
	m = applyMsg(m, tea.WindowSizeMsg{Width: 260, Height: 30})
	m = typeStr(m, "2")
	out := m.View()
	for _, want := range []string{"space 标记", "k 终止", "n 优先级", "p 暂停",
		"/ 搜索", "x 清过滤", "tab 排序列", "enter 详情", "↑/↓ 移动", "esc 关闭面板"} {
		if !strings.Contains(out, want) {
			t.Errorf("树视图页脚提示缺 %q(该键在树视图下实际生效)", want)
		}
	}
}

func TestFooterHintLineFollowsView(t *testing.T) {
	// 宽终端: 提示行完整渲染(尾部键位不被截断)
	m := New(procStub{})
	m = applyMsg(m, tea.WindowSizeMsg{Width: 260, Height: 30})
	out := m.View()
	if !strings.Contains(out, "? 帮助") || !strings.Contains(out, "F5 刷新") {
		t.Errorf("列表视图页脚应含按键提示, 实得 %q", out)
	}
	m = typeStr(m, "2") // 切树视图
	out = m.View()
	if !strings.Contains(out, "树视图") {
		t.Errorf("树视图页脚提示应标明视图, 实得 %q", out)
	}
	if !strings.Contains(out, "? 帮助") {
		t.Error("树视图页脚仍应含帮助提示")
	}
}

func TestStatsLineRenderedInViews(t *testing.T) {
	m := New(procStub{})
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	out := m.View()
	if !strings.Contains(out, "CPU [") || !strings.Contains(out, "LOAD ") {
		t.Errorf("列表视图应含统计条, 实得 %q", out)
	}
	m = typeStr(m, "2")
	if out := m.View(); !strings.Contains(out, "CPU [") {
		t.Errorf("树视图应含统计条, 实得 %q", out)
	}
}
