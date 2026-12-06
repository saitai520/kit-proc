package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"kit-proc/internal/proc"
)

// --- Task 3: 行选择 + 详情概览面板 + Esc 分层 ---

func TestDetailLinesOverviewFields(t *testing.T) {
	p := proc.Process{
		PID: 401, State: proc.StateRun, NI: 5, CPU: 12.6, Mem: 2.4,
		Res: 310000, CPUTime: 452100, Threads: 7,
		Start: time.Date(2026, 12, 6, 8, 30, 0, 0, time.UTC),
		Cmd:   "node dev-server.js",
	}
	joined := strings.Join(detailLines(p), "\n")
	for _, want := range []string{"401", "运行 R", "2026-12-06 08:30", "Nice: 5", "12.6", "2.4", "302.7M", "125:35", "线程: 7"} {
		if !strings.Contains(joined, want) {
			t.Errorf("详情概览缺 %q: %q", want, joined)
		}
	}
}

// Important-1 保真: 概览 kv 第二行为用户行(原型 d-body 用户字段)。
func TestDetailLinesHasUserRow(t *testing.T) {
	p := proc.Process{PID: 401, User: "explore", State: proc.StateRun, Threads: 1}
	lines := detailLines(p)
	if lines[1] != "用户:   explore" {
		t.Errorf("概览第 2 行应为用户行, 实得 %q", lines[1])
	}
}

// Important-1 保真: 面板头部含 "PID x · user"(原型 d-pid)。
func TestDetailHeaderShowsPidAndUser(t *testing.T) {
	m := Model{filtered: []proc.Process{{PID: 401, User: "explore", State: proc.StateRun, Threads: 1, Cmd: "node"}}}
	out := m.renderDetail(m.filtered[0])
	if !strings.Contains(out, "PID 401 · explore") {
		t.Errorf("面板头部应含 PID 401 · explore: %q", out)
	}
}

func TestDetailRenderContainsFullCmd(t *testing.T) {
	m := Model{filtered: []proc.Process{{PID: 1, State: proc.StateSleep, Threads: 1, Cmd: "nginx: worker process"}}}
	out := m.renderDetail(m.filtered[0])
	if !strings.Contains(out, "nginx: worker process") {
		t.Errorf("详情应含完整命令: %q", out)
	}
	if !strings.Contains(out, "进程详情") {
		t.Errorf("详情应含面板标题: %q", out)
	}
}

func TestEnterTogglesDetailPanel(t *testing.T) {
	m := New(twoUserStub{})
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	if m.detailOpen {
		t.Fatal("初始详情应关闭")
	}
	m = applyKey(m, tea.KeyEnter)
	if !m.detailOpen {
		t.Fatal("Enter 应打开详情面板")
	}
	out := m.View()
	if !strings.Contains(out, "进程详情") || !strings.Contains(out, "iTerm2") {
		t.Errorf("详情打开后视图应含面板与当前进程完整命令: %q", out)
	}
	m = applyKey(m, tea.KeyEnter)
	if m.detailOpen {
		t.Fatal("详情打开时再按 Enter 应关闭")
	}
	m = applyKey(m, tea.KeyEnter)
	m = applyKey(m, tea.KeyEsc)
	if m.detailOpen {
		t.Fatal("Esc 应关闭详情面板")
	}
}

// Esc 分层(M4 裁定反转): 下拉 > 清搜索 > 详情面板, 对照原型 Esc 分层顺序
// 模态→清搜索→面板。旧断言(面板优先于清搜索)作废。
func TestEscLayering(t *testing.T) {
	// 详情打开 + 搜索聚焦: Esc 先清搜索并失焦, 保留面板
	m := New(twoUserStub{})
	m = applyKey(m, tea.KeyEnter) // 详情开
	m = typeStr(m, "/")
	m = typeStr(m, "iter") // 过滤剩 iTerm2
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	if !m.detailOpen {
		t.Error("第一层 Esc(清搜索)应保留详情面板")
	}
	if m.searchFocus || m.opts.Query != "" {
		t.Errorf("第一层 Esc 应清搜索并失焦, 实得 focus=%v query=%q", m.searchFocus, m.opts.Query)
	}
	// 再 Esc: 关详情面板
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.detailOpen {
		t.Error("第二层 Esc 应关详情面板")
	}
	// 下拉打开优先于面板: Esc 只关下拉
	m2 := New(twoUserStub{})
	m2 = applyKey(m2, tea.KeyEnter)
	m2 = typeStr(m2, "u")
	m2 = update(m2, tea.KeyMsg{Type: tea.KeyEsc})
	if m2.dropOpen {
		t.Error("Esc 应关下拉")
	}
	if !m2.detailOpen {
		t.Error("下拉层 Esc 不应动详情面板")
	}
}

// M5 保真: 再次选中同 pid(面板重开)重置到概览分页(原型树节点点击置 dtab="overview")。
func TestReopenDetailResetsToOverviewTab(t *testing.T) {
	m := New(twoUserStub{})
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = applyKey(m, tea.KeyEnter) // 详情开
	m = typeStr(m, "l")           // 切到线程页
	if m.tab != 1 {
		t.Fatalf("前置: 应切到线程页, 实得 tab=%d", m.tab)
	}
	m = applyKey(m, tea.KeyEsc)   // 关面板
	m = applyKey(m, tea.KeyEnter) // 同 pid 重开
	if !m.detailOpen || m.tab != 0 {
		t.Errorf("重开详情应回到概览页, 实得 open=%v tab=%d", m.detailOpen, m.tab)
	}
}

type refreshStub struct {
	noopActions
	calls int
}

func (s *refreshStub) List() ([]proc.Process, error) {
	s.calls++
	first := []proc.Process{
		{PID: 1, User: "u", State: proc.StateSleep, CPU: 0.1, Res: 1024, CPUTime: 60, Threads: 1, Start: time.Unix(1765000000, 0), Cmd: "one"},
		{PID: 2, User: "u", State: proc.StateRun, CPU: 2.0, Res: 2048, CPUTime: 120, Threads: 2, Start: time.Unix(1765000001, 0), Cmd: "two"},
		{PID: 3, User: "u", State: proc.StateSleep, CPU: 0.5, Res: 3072, CPUTime: 180, Threads: 3, Start: time.Unix(1765000002, 0), Cmd: "three"},
	}
	if s.calls == 1 {
		return first, nil
	}
	// 第二次采样: pid 2 终止, pid 3 CPU 变化且索引前移
	return []proc.Process{
		first[0],
		{PID: 3, User: "u", State: proc.StateRun, CPU: 9.9, Res: 3072, CPUTime: 200, Threads: 3, Start: first[2].Start, Cmd: "three"},
	}, nil
}

// 刷新后按 pid 保持选中, 面板内容跟随更新。
func TestRefreshKeepsSelectionByPid(t *testing.T) {
	src := &refreshStub{}
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = applyKey(m, tea.KeyDown)
	m = applyKey(m, tea.KeyDown) // cursor=2 → pid 3
	m = applyKey(m, tea.KeyEnter)
	m = update(m, refreshMsg{})
	if src.calls != 2 {
		t.Fatalf("刷新应重新采样, 实得 %d 次", src.calls)
	}
	if m.cursor != 1 {
		t.Errorf("刷新后光标应跟随 pid3 到索引 1, 实得 %d", m.cursor)
	}
	if !m.detailOpen {
		t.Fatal("刷新后详情面板应保持打开")
	}
	out := m.View()
	if !strings.Contains(out, "9.9") {
		t.Errorf("刷新后面板内容应跟随新数据(CPU 9.9): %q", out)
	}
}

// 选中的进程终止后刷新, 面板自动隐藏。
func TestRefreshClosesPanelWhenProcTerminated(t *testing.T) {
	src := &refreshStub{}
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = applyKey(m, tea.KeyEnter) // CPU 降序首行即 pid 2
	m = update(m, refreshMsg{})   // pid 2 消失
	if m.detailOpen {
		t.Error("选中进程终止后面板应自动关闭")
	}
	if m.cursor != 0 {
		t.Errorf("pid2 消失后光标应保持在界内(0), 实得 %d", m.cursor)
	}
}

// 窄终端(<60 列)时详情面板覆盖全屏, 不与表格并排。
func TestDetailPanelNarrowTerminalCoversScreen(t *testing.T) {
	m := New(twoUserStub{})
	m = applyMsg(m, tea.WindowSizeMsg{Width: 50, Height: 20})
	m = applyKey(m, tea.KeyEnter)
	out := m.View()
	if !strings.Contains(out, "进程详情") {
		t.Fatalf("窄终端详情打开应渲染面板: %q", out)
	}
	if strings.Contains(out, "排序:") {
		t.Errorf("窄终端面板应覆盖全屏(无表格页脚): %q", out)
	}
}

// 宽终端时表格与面板并排, 两者同时可见。
func TestDetailPanelSideBySideWide(t *testing.T) {
	m := New(twoUserStub{})
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = applyKey(m, tea.KeyEnter)
	lines := strings.Split(m.View(), "\n")
	foundHeader, foundPanel := false, false
	for _, l := range lines {
		if strings.Contains(l, "排序:") {
			foundHeader = true
		}
		if strings.Contains(l, "进程详情") {
			foundPanel = true
		}
	}
	if !foundHeader || !foundPanel {
		t.Errorf("宽终端应同时可见表格与面板: header=%v panel=%v", foundHeader, foundPanel)
	}
}

// refreshMsg 应触发重采样并驱动后续刷新。
func TestInitReturnsRefreshTick(t *testing.T) {
	m := New(twoUserStub{})
	if m.Init() == nil {
		t.Fatal("Init 应返回刷新 tick 命令")
	}
}

// --- Ticket 15: 详情面板底部操作行(原型 d-actions 保真) ---

// 操作行渲染四入口: 可用为 accent 标签 [P]/[R]/[N]/[K], 置灰为 muted+前缀-。
func TestActionBarRendersFourEntries(t *testing.T) {
	m := Model{filtered: []proc.Process{{PID: 1, State: proc.StateRun, Cmd: "nginx"}}}
	out := m.renderDetail(m.filtered[0])
	for _, want := range []string{"[P]暂停", "[N]优先级", "[K]终止"} {
		if !strings.Contains(out, want) {
			t.Errorf("运行态操作行应含可用入口 %q: %q", want, out)
		}
	}
	if !strings.Contains(out, "-[R]恢复") {
		t.Errorf("非 stop 态 [R]恢复 应置灰(前缀-): %q", out)
	}
}

// 按状态禁用语义(原型一致): stop/dead 禁 P, 非 stop 禁 R, dead 禁 K, N 恒可用。
func TestActionBarDisabledByState(t *testing.T) {
	cases := []struct {
		state   proc.State
		greyed  []string
		enabled []string
	}{
		{proc.StateRun, []string{"-[R]恢复"}, []string{"[P]暂停", "[K]终止"}},
		{proc.StateSleep, []string{"-[R]恢复"}, []string{"[P]暂停", "[K]终止"}},
		{proc.StateWait, []string{"-[R]恢复"}, []string{"[P]暂停", "[K]终止"}},
		{proc.StateStop, []string{"-[P]暂停"}, []string{"[R]恢复", "[K]终止"}},
		{proc.StateDead, []string{"-[P]暂停", "-[R]恢复", "-[K]终止"}, nil},
	}
	for _, c := range cases {
		m := Model{filtered: []proc.Process{{PID: 1, State: c.state, Cmd: "x"}}}
		out := m.renderDetail(m.filtered[0])
		for _, g := range c.greyed {
			if !strings.Contains(out, g) {
				t.Errorf("状态 %s 应置灰 %q: %q", c.state, g, out)
			}
		}
		for _, e := range c.enabled {
			if strings.Contains(out, "-"+e) {
				t.Errorf("状态 %s 入口 %q 不应置灰: %q", c.state, e, out)
			}
			if !strings.Contains(out, e) {
				t.Errorf("状态 %s 应含可用入口 %q: %q", c.state, e, out)
			}
		}
		// N 恒可用(含 dead)
		if strings.Contains(out, "-[N]优先级") {
			t.Errorf("状态 %s [N]优先级 恒可用不应置灰: %q", c.state, out)
		}
	}
}

// 面板内按键与标签文案一致且走既有路径: p/r 发信号, k 开终止弹窗, n 开 renice 弹窗。
func TestPanelKeysTriggerExistingPaths(t *testing.T) {
	src := newActionStub()
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = applyKey(m, tea.KeyEnter) // 光标 pid 401 (run)
	if !m.detailOpen {
		t.Fatal("前置: 详情面板应打开")
	}
	m = typeStr(m, "p")
	if len(src.sigs) != 1 || src.sigs[0] != "401:SIGSTOP" {
		t.Errorf("面板内 p 应走既有 sendSignal 路径, 实得 %v", src.sigs)
	}
	// run 态 r 置灰被拦(ticket 15 禁用语义); stop 态 r 可触发已在拦截测试覆盖
	m = typeStr(m, "r")
	if len(src.sigs) != 1 {
		t.Errorf("run 态面板内 r 应被拦截, 实得 %v", src.sigs)
	}
	m = typeStr(m, "k")
	if !m.sigOpen {
		t.Error("面板内 k 应打开终止确认弹窗")
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	m = typeStr(m, "n")
	if !m.reniceOpen {
		t.Error("面板内 n 应打开 renice 弹窗")
	}
}

// 置灰入口不可触发(与渲染一致): 面板打开时按状态拦截 p/r/k, n 恒可用。
func TestPanelDisabledKeysBlockedByState(t *testing.T) {
	build := func(state proc.State) (Model, *actionStub) {
		src := &actionStub{procs: []proc.Process{
			{PID: 9, User: "u", State: state, NI: 0, Cmd: "x"},
		}}
		m := New(src)
		m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
		m = applyKey(m, tea.KeyEnter)
		return m, src
	}
	// sleep 非 stop: r 置灰不可触发
	m, src := build(proc.StateSleep)
	m = typeStr(m, "r")
	if len(src.sigs) != 0 {
		t.Errorf("sleep 态面板内 r 应被拦截, 实得 %v", src.sigs)
	}
	// dead: p/k 置灰不可触发, k 也不应打开弹窗; n 恒可用
	m, src = build(proc.StateDead)
	m = typeStr(m, "p")
	if len(src.sigs) != 0 {
		t.Errorf("dead 态面板内 p 应被拦截, 实得 %v", src.sigs)
	}
	m = typeStr(m, "k")
	if m.sigOpen || len(src.sigs) != 0 {
		t.Errorf("dead 态面板内 k 应被拦截, sigOpen=%v sigs=%v", m.sigOpen, src.sigs)
	}
	m = typeStr(m, "n")
	if !m.reniceOpen {
		t.Error("dead 态 n 恒可用, renice 弹窗应打开")
	}
	// stop: p 置灰不可触发, r 可用
	m, src = build(proc.StateStop)
	m = typeStr(m, "p")
	if len(src.sigs) != 0 {
		t.Errorf("stop 态面板内 p 应被拦截, 实得 %v", src.sigs)
	}
	m = typeStr(m, "r")
	if len(src.sigs) != 1 || src.sigs[0] != "9:SIGCONT" {
		t.Errorf("stop 态面板内 r 应发送 SIGCONT, 实得 %v", src.sigs)
	}
}

// 面板打开时进程状态随 refreshMsg 变化, 操作行即时更新(复用 renderDetail 时机)。
func TestActionBarUpdatesOnRefresh(t *testing.T) {
	src := &refreshStub{} // pid3: sleep → run
	m := New(src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = applyKey(m, tea.KeyDown)
	m = applyKey(m, tea.KeyDown) // cursor=2 → pid 3
	m = applyKey(m, tea.KeyEnter)
	if out := m.View(); !strings.Contains(out, "-[R]恢复") {
		t.Errorf("sleep 态刷新前 [R]应置灰: %q", out)
	}
	m = update(m, refreshMsg{}) // pid3 变 run
	if out := m.View(); !strings.Contains(out, "-[R]恢复") {
		t.Errorf("刷新后 run 态 [R]仍应置灰(非 stop): %q", out)
	}
	if out := m.View(); !strings.Contains(out, "[P]暂停") {
		t.Errorf("刷新后 run 态 [P]应可用: %q", out)
	}
}
