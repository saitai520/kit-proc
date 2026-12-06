package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"kit-proc/internal/proc"
)

// --- Ticket 16: 详情第 5 分页"日志" ---

// 第 5 分页到位: 标签顺序 概览/线程/FD/网络/日志, l×4 到日志页并懒加载 DetailLog。
func TestDetailLogTabLazyLoad(t *testing.T) {
	src := &detailStub{text: "2026-12-06 08:00:01.123 If p[601:t] hello"}
	m := openDetail(t, src)
	for i := 0; i < 3; i++ { // 线程/FD/网络依次加载
		var cmd tea.Cmd
		m, cmd = keyWithCmd(m, "l")
		m = applyMsg(m, cmd())
	}
	m, cmd := keyWithCmd(m, "l")
	if m.tab != 4 {
		t.Fatalf("l×4 应到日志页(第 5 分页), 实得 tab=%d", m.tab)
	}
	if cmd == nil {
		t.Fatal("日志页未缓存应返回异步查询命令")
	}
	m = applyMsg(m, cmd())
	if src.lastKind != proc.DetailLog {
		t.Errorf("日志页应查询 DetailLog, 实得 %s", src.lastKind)
	}
	if out := m.View(); !strings.Contains(out, "hello") {
		t.Errorf("日志内容未呈现: %q", out)
	}
	// 缓存命中: 切走再切回不重复查询
	m, _ = keyWithCmd(m, "h")
	m, cmd = keyWithCmd(m, "l")
	if cmd != nil || src.calls != 4 {
		t.Fatalf("日志缓存命中不应重查, cmd=%v calls=%d", cmd, src.calls)
	}
}

// 日志查询失败: 分页内"日志查询失败: <原因>"可读文案而非空白。
func TestDetailLogTabFailureText(t *testing.T) {
	src := &detailStub{err: errors.New("operation not permitted")}
	m := openDetail(t, src)
	for i := 0; i < 4; i++ {
		var cmd tea.Cmd
		m, cmd = keyWithCmd(m, "l")
		m = applyMsg(m, cmd())
	}
	if m.tab != 4 {
		t.Fatalf("应到日志页, 实得 tab=%d", m.tab)
	}
	out := m.View()
	// 面板宽度折行, 长词拆开断言
	if !strings.Contains(out, "日志查询失败") || !strings.Contains(out, "permitted") {
		t.Errorf("日志失败文案缺失: %q", out)
	}
}
