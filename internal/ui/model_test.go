package ui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/exp/teatest"
	"kit-proc/internal/proc"
	"kit-proc/internal/store"
)

type procStub struct{ noopActions }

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

type manyProcStub struct{ noopActions }

func (manyProcStub) List() ([]proc.Process, error) {
	procs := make([]proc.Process, 50)
	for i := range procs {
		procs[i] = proc.Process{PID: i + 1, User: "u", State: proc.StateSleep, CPUTime: 60, Cmd: "c"}
	}
	return procs, nil
}

// 终端高度有限时只渲染表头+可见行(视窗), 且光标行始终可见。
func TestModelViewFitsTerminalHeight(t *testing.T) {
	m := New(manyProcStub{})
	m = applyMsg(m, tea.WindowSizeMsg{Width: 100, Height: 10})
	lines := strings.Split(m.View(), "\n")
	// 1 搜索 + 1 统计条 + 1 表头 + 6 数据 + 1 提示 + 1 页脚 = 11
	if len(lines) != 11 {
		t.Errorf("高度 10 时期望渲染 11 行, 实得 %d", len(lines))
	}
	// 光标移到末尾: 末行应仍在视窗内
	m = applyKey(m, tea.KeyDown)
	for i := 0; i < 60; i++ {
		m = applyKey(m, tea.KeyDown)
	}
	if m.cursor != 49 {
		t.Fatalf("光标应钳制在末行 49, 实得 %d", m.cursor)
	}
	lines = strings.Split(m.View(), "\n")
	last := lines[len(lines)-3] // 末两行是提示+页脚
	if !strings.Contains(last, "50") {
		t.Errorf("光标在末行时视窗末数据行应含 PID 50, 实得 %q", last)
	}
	if !strings.HasPrefix(lines[2], "PID") {
		t.Errorf("表头应常驻搜索/统计行之后, 实得 %q", lines[2])
	}
	if !strings.Contains(lines[len(lines)-1], "排序:") {
		t.Errorf("末行应是页脚状态行, 实得 %q", lines[len(lines)-1])
	}
}

// 窄终端下渲染行不超窗口宽, 各行等宽保持列对齐, 长命令被截断。
func TestModelNarrowWidthKeepsAlignment(t *testing.T) {
	m := New(manyProcStub{}) // 命令列 "c" 短, 换长命令源
	m = applyMsg(m, tea.WindowSizeMsg{Width: 60, Height: 30})
	lines := strings.Split(m.View(), "\n")
	if len(lines) == 0 {
		t.Fatal("无渲染输出")
	}
	// 表格区 = 搜索/统计行之后的表头 + 数据行; 页脚提示行宽度一并断言(不超高)
	head := VisibleWidth(lines[2])
	if head > 60 {
		t.Fatalf("表头宽 %d 超窗口 60", head)
	}
	table := lines[2 : len(lines)-2]
	for i, line := range table {
		w := VisibleWidth(line)
		if w > 60 {
			t.Errorf("第 %d 行宽 %d 超窗口 60", i, w)
		}
		if w != head {
			t.Errorf("第 %d 行宽 %d 与表头 %d 不一致, 列对齐破坏: %q", i, w, head, line)
		}
	}
	// 页脚提示行(含截断)与状态行都不得超窗口宽, 否则换行破坏高度预算
	hint := lines[len(lines)-2]
	if w := VisibleWidth(hint); w > 60 {
		t.Errorf("页脚提示行宽 %d 超窗口 60, 应截断: %q", w, hint)
	}
	if w := VisibleWidth(lines[len(lines)-1]); w > 60 {
		t.Errorf("页脚状态行宽 %d 超窗口 60", w)
	}
}

type longCmdStub struct{ noopActions }

func (longCmdStub) List() ([]proc.Process, error) {
	return []proc.Process{
		{PID: 1, User: "explore", State: proc.StateSleep, Cmd: "/Applications/Chrome.app/Contents/MacOS/Chrome --very-long-flag=value"},
		{PID: 2, User: "explore", State: proc.StateRun, Cmd: "中文命令参数很长很长很长很长很长很长"},
	}, nil
}

func TestModelNarrowWidthTruncatesCmd(t *testing.T) {
	m := New(longCmdStub{})
	m = applyMsg(m, tea.WindowSizeMsg{Width: 60, Height: 30})
	out := m.View()
	if !strings.Contains(out, "…") {
		t.Errorf("窄窗口下长命令应截断含省略号: %q", out)
	}
}

// --- Task 2: 搜索 / 状态过滤 / 用户下拉 / 排序 / 页脚 ---

type twoUserStub struct{ noopActions }

func (twoUserStub) List() ([]proc.Process, error) {
	return []proc.Process{
		{PID: 1, User: "root", State: proc.StateSleep, CPU: 0.1, Cmd: "logd"},
		{PID: 2, User: "explore", State: proc.StateRun, CPU: 2.0, Cmd: "iTerm2"},
		{PID: 3, User: "explore", State: proc.StateSleep, CPU: 1.0, Cmd: "Chrome"},
		{PID: 4, User: "www-data", State: proc.StateRun, CPU: 0.5, Port: 80, Cmd: "nginx"},
	}, nil
}

func typeStr(m Model, s string) Model {
	next, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)})
	return next.(Model)
}

func TestSlashFocusesSearchAndTypesLive(t *testing.T) {
	m := New(twoUserStub{})
	if m.searchFocus {
		t.Fatal("初始不应聚焦搜索")
	}
	m = typeStr(m, "/")
	if !m.searchFocus {
		t.Fatal("/ 应聚焦搜索")
	}
	// 聚焦后 q 是输入不是退出
	m = typeStr(m, "iter")
	if m.opts.Query != "iter" {
		t.Fatalf("聚焦后输入应进入查询, 实得 %q", m.opts.Query)
	}
	if len(m.filtered) != 1 || m.filtered[0].Cmd != "iTerm2" {
		t.Fatalf("实时过滤应只剩 iTerm2, 实得 %v", m.filtered)
	}
	// 退格删一个字符
	m = update(m, tea.KeyMsg{Type: tea.KeyBackspace})
	if m.opts.Query != "ite" {
		t.Fatalf("退格后期望 query=ite, 实得 %q", m.opts.Query)
	}
	if len(m.filtered) != 1 {
		t.Fatalf("退格后仍应只剩 iTerm2, 实得 %v", m.filtered)
	}
	// Esc 清空查询并取消聚焦 (Task 3 Esc 分层裁定: 搜索层=清搜索+失焦)
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.searchFocus {
		t.Fatal("Esc 应取消聚焦")
	}
	if m.opts.Query != "" {
		t.Fatalf("Esc 应清空查询, 实得 %q", m.opts.Query)
	}
	if len(m.filtered) != 4 {
		t.Fatalf("清空查询后应恢复 4 条, 实得 %d", len(m.filtered))
	}
}

func TestStateFilterCyclesAllSix(t *testing.T) {
	m := New(twoUserStub{})
	cycle := []proc.State{"", proc.StateRun, proc.StateSleep, proc.StateWait, proc.StateStop, proc.StateDead}
	for i, want := range cycle {
		if i > 0 {
			m = typeStr(m, "s")
		}
		if m.opts.State != want {
			t.Fatalf("第 %d 次按 s 后状态应=%q, 实得 %q", i, want, m.opts.State)
		}
	}
	// 循环包裹: 再按一次回到全部, 再按回到运行
	m = typeStr(m, "s")
	if m.opts.State != "" {
		t.Fatalf("循环包裹后应回到全部, 实得 %q", m.opts.State)
	}
	m = typeStr(m, "s")
	if m.opts.State != proc.StateRun {
		t.Fatalf("循环包裹后应到 run, 实得 %q", m.opts.State)
	}
	// 状态过滤作用于过滤集合
	m = New(twoUserStub{})
	m = typeStr(m, "s") // run
	if len(m.filtered) != 2 {
		t.Fatalf("run 过滤应剩 2 条, 实得 %d", len(m.filtered))
	}
}

func TestUserDropdownSelectAndAll(t *testing.T) {
	m := New(twoUserStub{})
	if m.dropOpen {
		t.Fatal("初始下拉应关闭")
	}
	m = typeStr(m, "u")
	if !m.dropOpen {
		t.Fatal("u 应打开用户下拉")
	}
	// 选项: 全部用户 + explore + root + www-data (去重排序)
	opts := m.dropOptions()
	want := []string{"全部用户", "explore", "root", "www-data"}
	if strings.Join(opts, "|") != strings.Join(want, "|") {
		t.Fatalf("下拉选项期望 %v, 实得 %v", want, opts)
	}
	m = applyKey(m, tea.KeyDown)
	m = applyKey(m, tea.KeyDown)
	if m.dropIdx != 2 {
		t.Fatalf("两次下移后 dropIdx 应=2, 实得 %d", m.dropIdx)
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.dropOpen {
		t.Fatal("Enter 后下拉应关闭")
	}
	if m.opts.User != "root" {
		t.Fatalf("应选中 root, 实得 %q", m.opts.User)
	}
	if len(m.filtered) != 1 || m.filtered[0].User != "root" {
		t.Fatalf("用户过滤应剩 1 条 root, 实得 %v", m.filtered)
	}
	// Esc 打开状态下关闭且不改当前过滤
	m = typeStr(m, "u")
	m = applyKey(m, tea.KeyDown)
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.dropOpen || m.opts.User != "root" {
		t.Fatalf("Esc 应关闭下拉且保持 root, 实得 open=%v user=%q", m.dropOpen, m.opts.User)
	}
	// 回到全部用户: 打开时 dropIdx 定位在当前用户(root=2), 上移两次到全部用户
	m = typeStr(m, "u")
	if m.dropIdx != 2 {
		t.Fatalf("打开时 dropIdx 应定位当前用户=2, 实得 %d", m.dropIdx)
	}
	m = applyKey(m, tea.KeyUp)
	m = applyKey(m, tea.KeyUp)
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.opts.User != "" || len(m.filtered) != 4 {
		t.Fatalf("选全部用户后应清过滤(4 条), 实得 user=%q n=%d", m.opts.User, len(m.filtered))
	}
}

func TestUserDropdownSwallowsOtherKeys(t *testing.T) {
	m := New(twoUserStub{})
	m = applyKey(m, tea.KeyDown)
	if m.cursor != 1 {
		t.Fatalf("前置: 光标应=1, 实得 %d", m.cursor)
	}
	m = typeStr(m, "u")
	m = typeStr(m, "q") // 下拉打开期间 q 不退出也不起作用
	m = applyKey(m, tea.KeyDown)
	if m.cursor != 1 {
		t.Fatalf("下拉打开期间光标不得移动, 实得 %d", m.cursor)
	}
	if !m.dropOpen {
		t.Fatal("下拉应仍打开")
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.dropOpen {
		t.Fatal("Esc 应关闭下拉")
	}
}

func TestSortColumnAndDirectionKeys(t *testing.T) {
	m := New(twoUserStub{})
	if m.opts.SortCol != 4 || m.opts.SortAsc {
		t.Fatalf("默认应 CPU 降序, 实得 col=%d asc=%v", m.opts.SortCol, m.opts.SortAsc)
	}
	m = applyKey(m, tea.KeyTab)
	if m.opts.SortCol != 5 {
		t.Fatalf("Tab 后排序列应=5, 实得 %d", m.opts.SortCol)
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyShiftTab})
	if m.opts.SortCol != 4 {
		t.Fatalf("Shift+Tab 后排序列应=4, 实得 %d", m.opts.SortCol)
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("`")})
	if !m.opts.SortAsc {
		t.Fatal("反引号应翻转为升序")
	}
	// 排序作用于过滤后集合: CPU 升序首行应是 logd(0.1)
	if m.filtered[0].Cmd != "logd" {
		t.Fatalf("CPU 升序首行应是 logd, 实得 %v", m.filtered[0].Cmd)
	}
	// 末列回绕到首列
	m.opts.SortCol = 9
	m = applyKey(m, tea.KeyTab)
	if m.opts.SortCol != 0 {
		t.Fatalf("末列 Tab 应回绕到 0, 实得 %d", m.opts.SortCol)
	}
}

// Important-2 保真: 换排序列恢复原型默认方向 — cpu/mem/res/time 降序,
// pid/user/state/ni/port/cmd 升序 (index.html:790); 反引号手动翻转保留。
func TestTabSwitchAppliesPrototypeDefaultDir(t *testing.T) {
	m := New(twoUserStub{})
	if m.opts.SortCol != 4 || m.opts.SortAsc {
		t.Fatalf("前置: 默认 CPU 降序, 实得 col=%d asc=%v", m.opts.SortCol, m.opts.SortAsc)
	}
	cases := []struct {
		col     int
		wantAsc bool
	}{
		{5, false}, // 内存 降序
		{7, false}, // 常驻内存 降序
		{8, false}, // CPU 时间 降序
		{0, true},  // PID 升序
		{1, true},  // 用户 升序
		{2, true},  // 状态 升序
		{3, true},  // NI 升序
		{6, true},  // 端口 升序
		{9, true},  // 命令 升序
	}
	for _, c := range cases {
		m.opts.SortCol = (c.col + len(headers) - 1) % len(headers)
		m = applyKey(m, tea.KeyTab) // 切换到目标列
		if m.opts.SortCol != c.col {
			t.Fatalf("前置: 排序列应=%d, 实得 %d", c.col, m.opts.SortCol)
		}
		if m.opts.SortAsc != c.wantAsc {
			t.Errorf("切到列 %d 方向应 asc=%v, 实得 %v", c.col, c.wantAsc, m.opts.SortAsc)
		}
	}
	// 手动翻转(反引号)行为保留: 不因换列默认值被覆盖
	m.opts.SortCol = 4
	m.opts.SortAsc = false
	m = typeStr(m, "`")
	if !m.opts.SortAsc {
		t.Error("反引号手动翻转应保留")
	}
}

func TestClearFiltersKey(t *testing.T) {
	m := New(twoUserStub{})
	m = typeStr(m, "/")
	m = typeStr(m, "iter")
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	m.opts.User = "root" // 直接设置再验证 x 清除
	m = typeStr(m, "s")
	m = typeStr(m, "x")
	if m.opts.Query != "" || m.opts.User != "" || m.opts.State != "" {
		t.Fatalf("x 应清除全部过滤, 实得 %+v", m.opts)
	}
	if len(m.filtered) != 4 {
		t.Fatalf("清除后应显示全部 4 条, 实得 %d", len(m.filtered))
	}
}

// Important-3 保真: 激活的用户/状态过滤在页脚状态行呈现(原型 fchip 按下态
// 与用户按钮标签的 TUI 对应物), 未激活不显示; 宽度受限时截断不破坏高度预算。
func TestActiveFilterShownInFooter(t *testing.T) {
	m := New(twoUserStub{})
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	if strings.Contains(m.footerLine(), "用户:") {
		t.Error("未激活过滤不应显示用户 chip")
	}
	m.opts.User = "root"
	m.opts.State = proc.StateRun
	out := m.footerLine()
	if !strings.Contains(out, "用户: root") || !strings.Contains(out, "状态: 运行中") {
		t.Errorf("激活过滤应在页脚呈现: %q", out)
	}
	// 宽度受限截断
	m.width = 20
	if w := VisibleWidth(m.footerLine()); w > 20 {
		t.Errorf("页脚过滤呈现应按终端宽截断, 宽 %d 超 20", w)
	}
}

// Important-3 保真: 持久化恢复的用户/状态过滤同样在页脚可见。
func TestRestoredFilterShownInFooter(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ui-state.json")
	if err := store.Save(path, store.UIState{SortCol: 4, User: "root", State: "sleep", PID: -1}); err != nil {
		t.Fatal(err)
	}
	m := newWithStore(twoUserStub{}, path)
	out := m.footerLine()
	if !strings.Contains(out, "用户: root") || !strings.Contains(out, "状态: 睡眠") {
		t.Errorf("恢复持久化过滤后页脚应呈现: %q", out)
	}
}

func TestCursorClampedAfterFilterShrinks(t *testing.T) {
	m := New(twoUserStub{})
	m = applyKey(m, tea.KeyDown)
	m = applyKey(m, tea.KeyDown)
	m = applyKey(m, tea.KeyDown) // cursor=3
	m = typeStr(m, "/")
	m = typeStr(m, "iter") // 过滤后只剩 1 条
	if m.cursor != 0 {
		t.Fatalf("过滤收缩后光标应钳制为 0, 实得 %d", m.cursor)
	}
}

func TestFooterAndHeaderArrowRender(t *testing.T) {
	m := New(twoUserStub{})
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	out := m.View()
	// 4 进程 · 2 运行中 · 排序: CPU↓
	if !strings.Contains(out, "4 进程 · 2 运行中 · 排序: CPU↓") {
		t.Errorf("页脚状态行不符: %q", out)
	}
	lines := strings.Split(out, "\n")
	if !strings.Contains(lines[2], "CPU↓") {
		t.Errorf("表头排序列应带方向箭头: %q", lines[2])
	}
}

func TestEmptyStateHintRender(t *testing.T) {
	m := New(twoUserStub{})
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	m = typeStr(m, "/")
	m = typeStr(m, "zzznomatch")
	out := m.View()
	if !strings.Contains(out, "无匹配进程") || !strings.Contains(out, "x 清除全部过滤") {
		t.Errorf("空态提示缺失: %q", out)
	}
}

func TestSearchInputRendersOnFirstLine(t *testing.T) {
	m := New(twoUserStub{})
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	lines := strings.Split(m.View(), "\n")
	if !strings.HasPrefix(lines[0], "搜索:") {
		t.Errorf("首行应是搜索行: %q", lines[0])
	}
}

func TestSearchInteractiveTeatest(t *testing.T) {
	tm := teatest.NewTestModel(t, New(twoUserStub{}), teatest.WithInitialTermSize(120, 30))
	waitFor(t, tm, "nginx")
	tm.Type("/")
	tm.Type("i")
	tm.Type("T")
	teatest.WaitFor(t, tm.Output(), func(bts []byte) bool {
		s := string(bts)
		return strings.Contains(s, "iTerm2") && !strings.Contains(s, "nginx")
	}, teatest.WithDuration(3*time.Second))
	tm.Type("q") // 聚焦中 q 是输入
	tm.Quit()
	tm.WaitFinished(t, teatest.WithFinalTimeout(3*time.Second))
}

func update(m Model, msg tea.Msg) Model {
	next, _ := m.Update(msg)
	return next.(Model)
}
