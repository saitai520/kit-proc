package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"kit-proc/internal/proc"
)

// treeStub 典型进程树: 1 为根, 10/11 挂 1, 20 挂 10, 99 孤儿, 111/112 互指成环。
func treeProcs() []proc.Process {
	return []proc.Process{
		{PID: 111, PPID: 112, User: "a", State: proc.StateRun, CPU: 3.0, Cmd: "loopA"},
		{PID: 20, PPID: 10, User: "b", State: proc.StateSleep, CPU: 1.0, Cmd: "grandchild"},
		{PID: 1, PPID: 0, User: "root", State: proc.StateRun, CPU: 0.5, Cmd: "launchd"},
		{PID: 11, PPID: 1, User: "a", State: proc.StateSleep, CPU: 0.2, Cmd: "childB"},
		{PID: 99, PPID: 555, User: "c", State: proc.StateWait, CPU: 0.1, Cmd: "orphan"}, // 父 555 不在集合
		{PID: 10, PPID: 1, User: "a", State: proc.StateRun, CPU: 2.0, Cmd: "childA"},
		{PID: 112, PPID: 111, User: "a", State: proc.StateDead, CPU: 0, Cmd: "loopB"},
	}
}

func rowPids(rows []TreeRow) []int {
	out := make([]int, len(rows))
	for i, r := range rows {
		out[i] = r.Proc.PID
	}
	return out
}

func assertOrder(t *testing.T, rows []TreeRow, want []int) {
	t.Helper()
	got := rowPids(rows)
	if len(got) != len(want) {
		t.Fatalf("行数期望 %d, 实得 %d: %v", len(want), len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("第 %d 行 PID 期望 %d, 实得 %v", i, want[i], got)
		}
	}
}

// 树按真实 ppid 构建: 1 为根, 10/11 挂 1, 20 挂 10 (子按 PID 升序)。
func TestBuildTreeNestsByPPID(t *testing.T) {
	rows := BuildTree([]proc.Process{
		{PID: 10, PPID: 1, Cmd: "childA"},
		{PID: 20, PPID: 10, Cmd: "grandchild"},
		{PID: 1, PPID: 0, Cmd: "launchd"},
		{PID: 11, PPID: 1, Cmd: "childB"},
	})
	assertOrder(t, rows, []int{1, 10, 20, 11})
	if rows[1].Depth != 1 || rows[2].Depth != 2 || rows[3].Depth != 1 {
		t.Fatalf("深度期望 0/1/2/1, 实得 %v", []int{rows[0].Depth, rows[1].Depth, rows[2].Depth, rows[3].Depth})
	}
}

// 环不死循环且两环成员均上浮为根; 其余节点不丢。
func TestBuildTreeCyclePromotesToRoots(t *testing.T) {
	rows := BuildTree(treeProcs())
	// 所有节点恰好出现一次
	seen := map[int]int{}
	for _, r := range rows {
		seen[r.Proc.PID]++
	}
	if len(seen) != 7 {
		t.Fatalf("7 节点都应出现, 实得 %d 个: %v", len(seen), seen)
	}
	for pid, n := range seen {
		if n != 1 {
			t.Fatalf("PID %d 应出现 1 次, 实得 %d 次", pid, n)
		}
	}
	// 环成员 111/112 上浮为根 (Depth=0)
	for _, r := range rows {
		if r.Proc.PID == 111 || r.Proc.PID == 112 {
			if r.Depth != 0 {
				t.Errorf("环成员 %d 应上浮为根, 实得深度 %d", r.Proc.PID, r.Depth)
			}
		}
	}
}

// 三节点环全部上浮为根且函数返回 (不死循环)。
func TestBuildTreeThreeCycleTerminates(t *testing.T) {
	rows := BuildTree([]proc.Process{
		{PID: 1, PPID: 3, Cmd: "a"},
		{PID: 2, PPID: 1, Cmd: "b"},
		{PID: 3, PPID: 2, Cmd: "c"},
	})
	assertOrder(t, rows, []int{1, 2, 3})
	for _, r := range rows {
		if r.Depth != 0 {
			t.Errorf("环成员 %d 深度应为 0, 实得 %d", r.Proc.PID, r.Depth)
		}
	}
}

// 孤儿(父不在集合)上浮为根。
func TestBuildTreeOrphanPromotedToRoot(t *testing.T) {
	rows := BuildTree([]proc.Process{
		{PID: 1, PPID: 0, Cmd: "root"},
		{PID: 99, PPID: 555, Cmd: "orphan"}, // 555 不存在
	})
	assertOrder(t, rows, []int{1, 99})
	if rows[1].Depth != 0 {
		t.Fatalf("孤儿深度应为 0, 实得 %d", rows[1].Depth)
	}
}

// 链尾进入环的节点(ρ形)挂到已上浮的环根上, 自身不重复不丢失。
func TestBuildTreeChainIntoCycle(t *testing.T) {
	rows := BuildTree([]proc.Process{
		{PID: 5, PPID: 1, Cmd: "tail"}, // 挂到环成员 1
		{PID: 1, PPID: 2, Cmd: "cycA"},
		{PID: 2, PPID: 1, Cmd: "cycB"},
	})
	seen := map[int]int{}
	for _, r := range rows {
		seen[r.Proc.PID]++
	}
	if len(seen) != 3 {
		t.Fatalf("3 节点都应出现, 实得 %v", seen)
	}
	for _, r := range rows {
		if r.Proc.PID == 5 && r.Depth != 1 {
			t.Errorf("尾节点应挂在环根下(深度 1), 实得 %d", r.Depth)
		}
	}
}

// 前缀: 非末子 ├─ 末子 └─, 孙代含延续缩进。
func TestBuildTreePrefixes(t *testing.T) {
	rows := BuildTree([]proc.Process{
		{PID: 1, PPID: 0, Cmd: "root"},
		{PID: 10, PPID: 1, Cmd: "first"},
		{PID: 11, PPID: 1, Cmd: "last"},
	})
	if rows[1].Prefix != "├─ " {
		t.Errorf("非末子前缀应 └─/├─, 实得 %q", rows[1].Prefix)
	}
	if rows[2].Prefix != "└─ " {
		t.Errorf("末子前缀应 └─ , 实得 %q", rows[2].Prefix)
	}
	if rows[0].Prefix != "" {
		t.Errorf("根无前缀, 实得 %q", rows[0].Prefix)
	}
	// 嵌套孙代: 父是末子 → 延续缩进为空格
	rows = BuildTree([]proc.Process{
		{PID: 1, PPID: 0, Cmd: "root"},
		{PID: 11, PPID: 1, Cmd: "last"},
		{PID: 20, PPID: 11, Cmd: "grand"},
	})
	if rows[2].Prefix != "   └─ " {
		t.Errorf("末子的末孙前缀应 \"   └─ \", 实得 %q", rows[2].Prefix)
	}
}

// 渲染行: 前缀 + 命令 + pid · user · cpu% · 状态, 光标行高亮。
func TestTreeViewRenderRowsAndCursor(t *testing.T) {
	lipgloss.SetColorProfile(termenv.ANSI256) // 测试环境非 TTY 默认无色, 显式开启以断言高亮
	m := New(treeSource{})
	m.view = 1
	m.applyFilter()
	m.cursor = 1
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	out := m.View()
	if !strings.Contains(out, "├─ ") || !strings.Contains(out, "└─ ") {
		t.Errorf("树视图应含 ├─/└─ 前缀: %q", out)
	}
	// M2 保真: 树元信息状态用中文(原型 STATE_TXT)
	if !strings.Contains(out, "launchd · 1 · root · 0.5% · 运行") {
		t.Errorf("节点行应含 命令·pid·user·cpu%%·中文状态: %q", out)
	}
	if strings.Contains(out, " · run") || strings.Contains(out, " · sleep") {
		t.Errorf("树元信息不得出现英文状态: %q", out)
	}
	// 光标在行 index 1 (PID 1 launchd): 该行高亮, 相邻行不高亮
	lines := strings.Split(out, "\n")
	if !strings.Contains(lines[3], "\x1b[48;") {
		t.Errorf("光标行应含背景色高亮: %q", lines[3])
	}
	if strings.Contains(lines[2], "\x1b[48;") || strings.Contains(lines[4], "\x1b[48;") {
		t.Errorf("非光标行不应高亮: %q", out)
	}
}

// 树视图中过滤键继续生效: 过滤后集合再建树 (父被滤掉 → 上浮为根)。
func TestTreeViewFilterThenRebuild(t *testing.T) {
	m := New(treeSource{})
	m.view = 1
	m = typeStr(m, "/")
	m = typeStr(m, "child")
	if len(m.filtered) != 3 {
		t.Fatalf("前置: child 应匹配 3 条, 实得 %d", len(m.filtered))
	}
	rows := m.treeRows()
	if len(rows) != 3 {
		t.Fatalf("树行数应 3, 实得 %d", len(rows))
	}
	// 父进程 launchd(1) 被滤掉 → 10/11 上浮为根; 20 仍挂 10
	for _, r := range rows {
		want := 0
		if r.Proc.PID == 20 {
			want = 1
		}
		if r.Depth != want {
			t.Errorf("PID %d 期望深度 %d, 实得 %d", r.Proc.PID, want, r.Depth)
		}
	}
}

// 1/2 切换视图且保留选中(PID 不变); 树视图下光标按树行序, 高亮行即选中行。
func TestViewSwitchKeepsSelection(t *testing.T) {
	m := New(treeSource{})
	m = applyKey(m, tea.KeyDown)
	m = applyKey(m, tea.KeyDown)
	pid := m.filtered[m.cursor].PID
	m = typeStr(m, "2")
	if m.view != 1 {
		t.Fatalf("按 2 应切树视图, 实得 %d", m.view)
	}
	if got := m.treeRows()[m.cursor].Proc.PID; got != pid {
		t.Fatalf("切视图后选中 PID 应保持 %d, 实得 %d", pid, got)
	}
	m = typeStr(m, "1")
	if m.view != 0 {
		t.Fatalf("按 1 应回列表视图, 实得 %d", m.view)
	}
	if m.filtered[m.cursor].PID != pid {
		t.Fatalf("切回列表选中 PID 应保持 %d, 实得 %d", pid, m.filtered[m.cursor].PID)
	}
}

// 树视图中 ↑↓ 沿可见行移动光标。
func TestTreeViewCursorMoves(t *testing.T) {
	m := New(treeSource{})
	m = typeStr(m, "2")
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	if m.cursor != 0 {
		t.Fatalf("初始光标 0, 实得 %d", m.cursor)
	}
	m = applyKey(m, tea.KeyDown)
	if m.cursor != 1 {
		t.Fatalf("下移后光标应 1, 实得 %d", m.cursor)
	}
	if m.treeRows()[m.cursor].Proc.PID != 1 {
		t.Fatalf("光标应对准第 2 可见行(PID 1 launchd), 实得 %d", m.treeRows()[m.cursor].Proc.PID)
	}
}

type treeSource struct{ noopActions }

func (treeSource) List() ([]proc.Process, error) {
	return treeProcs(), nil
}

// --- Ticket 13: 树视图标记显示(与列表同文案同 accent 色) + Space 切换 ---

// 树中被标记进程在节点元信息尾部内联显示 [已标记], 页脚计数同步。
func TestTreeRendersMarkBadgeAndFooterCount(t *testing.T) {
	lipgloss.SetColorProfile(termenv.ANSI256)
	m := New(treeSource{})
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, "2") // 树视图
	m = typeStr(m, " ") // Space 标记当前树行(launchd PID 1)
	out := m.View()
	if !strings.Contains(out, "[已标记]") {
		t.Errorf("树中被标记行应内联显示 [已标记]: %q", out)
	}
	if !strings.Contains(out, "1 已标记") {
		t.Errorf("页脚计数应与树视图标记同步: %q", out)
	}
	m = typeStr(m, " ") // 再按取消
	if out := m.View(); strings.Contains(out, "已标记") {
		t.Errorf("取消标记后树视图不应再有标识与计数: %q", out)
	}
}

// 树/列表双向一致: 树中标记, 回列表仍可见; 列表中取消, 树中同步消失。
func TestTreeMarksBidirectional(t *testing.T) {
	lipgloss.SetColorProfile(termenv.ANSI256)
	m := New(treeSource{})
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, "2")
	m = typeStr(m, " ") // 树中标记
	m = typeStr(m, "1") // 回列表
	if !strings.Contains(m.View(), "[已标记]") {
		t.Errorf("树中标记的进程回列表视图应仍显示 [已标记]: %q", m.View())
	}
	m = typeStr(m, "2")
	m = typeStr(m, " ") // 树中再按取消
	m = typeStr(m, "1")
	if out := m.View(); strings.Contains(out, "已标记") {
		t.Errorf("树中取消后列表不应再有标记: %q", out)
	}
}
