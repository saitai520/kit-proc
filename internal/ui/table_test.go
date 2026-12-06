package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"kit-proc/internal/proc"
)

func TestVisibleWidth(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"abc", 3},
		{"中文", 4}, // CJK 双宽
		{"用nginx", 7},
		{"", 0},
	}
	for _, c := range cases {
		if got := VisibleWidth(c.in); got != c.want {
			t.Errorf("VisibleWidth(%q)=%d, 期望 %d", c.in, got, c.want)
		}
	}
}

func TestTruncateByDisplayWidth(t *testing.T) {
	cases := []struct {
		in    string
		max   int
		want  string
		wless bool // 结果宽度只需 <= max
	}{
		{"short", 10, "short", false},
		{"a-very-long-command --flag", 10, "", true}, // 截断含省略号, 宽 <= 10
		{"中文命令测试很长", 8, "", true},                    // CJK 按双宽截断
		{"精确匹配宽", 10, "精确匹配宽", false},                // 宽 9 <= 10, 不截
	}
	for _, c := range cases {
		got := Truncate(c.in, c.max)
		if !c.wless {
			if got != c.want {
				t.Errorf("Truncate(%q,%d)=%q, 期望 %q", c.in, c.max, got, c.want)
			}
			continue
		}
		if VisibleWidth(got) > c.max {
			t.Errorf("Truncate(%q,%d)=%q 宽度 %d 超限", c.in, c.max, got, VisibleWidth(got))
		}
		if !strings.HasSuffix(got, "…") {
			t.Errorf("Truncate(%q,%d)=%q 应以省略号结尾", c.in, c.max, got)
		}
		if !strings.HasPrefix(c.in, strings.TrimSuffix(got, "…")) {
			t.Errorf("Truncate(%q,%d)=%q 应为原串前缀+省略号", c.in, c.max, got)
		}
	}
}

func TestComputeWidths(t *testing.T) {
	headers := []string{"PID", "命令"}
	cells := [][]string{{"1", "/sbin/launchd"}, {"401", "中文进程名"}}
	got := ComputeWidths(headers, cells)
	if got[0] != 3 {
		t.Errorf("PID 列宽期望 3, 实得 %d", got[0])
	}
	if got[1] != 13 { // /sbin/launchd=13 > 中文进程名=10
		t.Errorf("命令列宽期望 13, 实得 %d", got[1])
	}
}

func TestFormatCells(t *testing.T) {
	p := proc.Process{PID: 522, User: "postgres", State: proc.StateRun, NI: 0,
		CPU: 2.4, Mem: 3.0, Port: 5432, Res: 380 * 1024, CPUTime: 1102300, Cmd: "postgres: walwriter"}
	cells := FormatCells(p)
	if cells[0] != "522" || cells[1] != "postgres" {
		t.Errorf("PID/用户 格式不符: %v", cells[0:2])
	}
	if !strings.Contains(cells[2], "运行") || !strings.Contains(cells[2], "R") {
		t.Errorf("状态列期望 中文+代码, 实得 %q", cells[2])
	}
	// M3 保真: CPU 列为 百分比+8 格文字仪表(原型 cpubar)
	if cells[4] != "2.4 ░░░░░░░░" || cells[5] != "3.0" {
		t.Errorf("CPU(含仪表)/内存 格式不符: %q / %q", cells[4], cells[5])
	}
	if cells[6] != ":5432" {
		t.Errorf("端口期望 :5432, 实得 %q", cells[6])
	}
	if cells[7] != "380.0M" {
		t.Errorf("常驻内存期望 380.0M, 实得 %q", cells[7])
	}
	if cells[8] != "306:11" { // 1102300s = 306h11m
		t.Errorf("CPU 时间期望 306:11, 实得 %q", cells[8])
	}
}

func TestFormatCellsPortPlaceholder(t *testing.T) {
	p := proc.Process{PID: 88, Port: 0, State: proc.StateSleep, Res: 24 * 1024, CPUTime: 9821, Cmd: "logd"}
	cells := FormatCells(p)
	if cells[6] != "-" {
		t.Errorf("无端口期望占位符 '-', 实得 %q", cells[6])
	}
}

// 窗口总宽受限时, 列宽应收缩(命令列吸收差额), 保证行不超宽。
func TestShrinkWidths(t *testing.T) {
	widths := []int{5, 8, 45}
	got := ShrinkWidths(widths, 30) // 总宽 5+8+45+2*2=62 → 收缩到 30
	total := 0
	for _, w := range got {
		total += w
	}
	// 分隔符 2 * (列数-1)
	if total+2*(len(got)-1) != 30 {
		t.Errorf("收缩后总宽期望 30, 实得 %d (宽度 %v)", total+2*(len(got)-1), got)
	}
	// 命令列(末列)吸收收缩
	if got[2] >= 45 {
		t.Errorf("命令列应收缩, 实得 %d", got[2])
	}
	// 前列不动
	if got[0] != 5 || got[1] != 8 {
		t.Errorf("前列不应收缩: %v", got)
	}
	// 宽度充裕时不收缩
	if got2 := ShrinkWidths(widths, 200); got2[2] != 45 {
		t.Errorf("宽度充裕时不应收缩, 实得 %v", got2)
	}
}

// M3 保真: CPU 仪表分档变色 — >40 hot 黄, >70 crit 红(原型 cpubar class)。
func TestCpuCellBarLevels(t *testing.T) {
	lipgloss.SetColorProfile(termenv.ANSI256)
	cases := []struct {
		cpu      float64
		colorSeq string // SGR 参数前缀
	}{
		{2.4, "38;5;82"},   // 正常绿
		{45, "38;5;220"},   // hot 黄
		{85.5, "38;5;196"}, // crit 红
	}
	for _, c := range cases {
		got := FormatCell(proc.Process{CPU: c.cpu}, 4)
		if !strings.Contains(got, c.colorSeq) {
			t.Errorf("cpu %.1f 应含色阶 %s: %q", c.cpu, c.colorSeq, got)
		}
		filled := strings.Count(got, "█")
		want := min(8, int(c.cpu/100*8+0.5))
		if filled != want {
			t.Errorf("cpu %.1f 实心格期望 %d, 实得 %d", c.cpu, want, filled)
		}
	}
	lipgloss.SetColorProfile(termenv.Ascii)
}
