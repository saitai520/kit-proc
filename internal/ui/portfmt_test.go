package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"kit-proc/internal/proc"
)

// --- Ticket 12: 多端口完整显示与搜索(原型保真) ---

// 共享格式化函数: 逗号连接全端口, 无端口 "-"
func TestFormatPorts(t *testing.T) {
	cases := []struct {
		in   []int
		want string
	}{
		{nil, "-"},
		{[]int{3000}, ":3000"},
		{[]int{3000, 3001}, ":3000,:3001"},
		{[]int{3000, 3001, 5432}, ":3000,:3001,:5432"},
	}
	for _, c := range cases {
		if got := FormatPorts(c.in); got != c.want {
			t.Errorf("FormatPorts(%v)=%q, 期望 %q", c.in, got, c.want)
		}
	}
}

// 主搜索命中端口集合中任意端口(含第二个及以后); 快照未回填退化匹配首端口
func TestFilterSortMatchesAnyPortInSet(t *testing.T) {
	procs := []proc.Process{
		{PID: 601, Port: 3000, Cmd: "node"},
		{PID: 700, Cmd: "bash"},
	}
	ports := map[int][]int{601: {3000, 3001}}
	for _, q := range []string{"3000", "3001", ":3001"} {
		got := FilterSort(procs, ViewOptions{Query: q, Ports: ports})
		if len(got) != 1 || got[0].PID != 601 {
			t.Errorf("query=%q 应仅命中 PID 601(集合任意端口), 实得 %v", q, pids(got))
		}
	}
	// 未回填: 退化为首端口(p.Port), 与现状兼容
	if got := FilterSort(procs, ViewOptions{Query: "3000"}); len(got) != 1 || got[0].PID != 601 {
		t.Errorf("未回填时搜首端口应命中, 实得 %v", pids(got))
	}
	if got := FilterSort(procs, ViewOptions{Query: "3001"}); len(got) != 0 {
		t.Errorf("未回填时搜第二端口不应命中, 实得 %v", pids(got))
	}
}

// 行为级: 列表完整渲染多端口(不再 +N)、搜第二端口命中、列表/树/详情三方一致
func TestMultiPortFullDisplaySearchAndConsistency(t *testing.T) {
	src := &portsStub{}
	m := New(src)
	m = drivePortCycle(t, m, src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	want := ":3000,:3001"

	// 列表完整渲染
	out := m.View()
	if !strings.Contains(out, want) {
		t.Errorf("列表端口列应完整渲染 %s: %q", want, out)
	}
	if strings.Contains(out, "+1") {
		t.Errorf("多端口不应再显示 +N: %q", out)
	}

	// 搜第二端口命中
	m.opts.Query = "3001"
	m.applyFilter()
	if len(m.filtered) != 1 || m.filtered[0].PID != 601 {
		t.Fatalf("搜第二端口 3001 应命中 PID 601, 实得 %v", m.filtered)
	}
	m.opts.Query = ""
	m.applyFilter()

	// 详情"监听端口"与列表一致
	m = applyKey(m, tea.KeyEnter)
	if out := m.View(); !strings.Contains(out, "监听端口: "+want) {
		t.Errorf("详情监听端口行应渲染 %s: %q", want, out)
	}
	m = applyKey(m, tea.KeyEnter) // 关详情

	// 树视图元信息与列表一致
	m, _ = keyWithCmd(m, "2")
	if out := m.renderTree(); !strings.Contains(out, " · "+want) {
		t.Errorf("树视图元信息应渲染 %s: %q", want, out)
	}
}

// 无端口进程仍显示占位符 "-"
func TestNoPortShowsDash(t *testing.T) {
	src := &portsStub{} // 733 无端口
	m := New(src)
	m = drivePortCycle(t, m, src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 120, Height: 30})
	if got := FormatCell(m.procs[2], 6); got != "-" {
		t.Errorf("无端口单元格应为 -, 实得 %q", got)
	}
}

// 超宽端口列按显示宽度截断加省略号(复用既有截断), 行不超终端
func TestWidePortColumnTruncatedWithEllipsis(t *testing.T) {
	src := &portsStub{}
	m := New(src)
	m = drivePortCycle(t, m, src)
	m = applyMsg(m, tea.WindowSizeMsg{Width: 40, Height: 30})
	out := m.View()
	for _, line := range strings.Split(out, "\n") {
		if w := VisibleWidth(line); w > 40 {
			t.Errorf("行宽 %d 超终端 40: %q", w, line)
		}
	}
	if !strings.Contains(out, "…") {
		t.Errorf("窄终端下多端口应截断加省略号: %q", out)
	}
}
