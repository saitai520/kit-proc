package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"kit-proc/internal/proc"
)

func statsFixture() proc.SystemStats {
	return proc.SystemStats{
		CPU: 42.1, Mem: 61.3, Swap: 12.4,
		Load1: 1.20, Load5: 1.00, Load15: 0.80,
		Uptime: 3*time.Hour + 12*time.Minute,
	}
}

func TestGaugeBarCells(t *testing.T) {
	cases := []struct {
		pct    float64
		filled int
	}{
		{0, 0}, {12.4, 1}, {42.1, 3}, {61.3, 5}, {100, 8}, {150, 8},
	}
	for _, c := range cases {
		bar := gaugeBar(c.pct)
		got := strings.Count(bar, gaugeFull)
		if got != c.filled {
			t.Errorf("%.1f%% 应 %d 格实心, 实得 %d (%q)", c.pct, c.filled, got, bar)
		}
		if len([]rune(bar)) != gaugeCells {
			t.Errorf("%.1f%% 仪表应 %d 格, 实得 %q", c.pct, gaugeCells, bar)
		}
	}
}

func TestLevelOfThresholds(t *testing.T) {
	cases := []struct {
		pct float64
		lvl int
	}{
		{0, 0}, {50, 0}, {50.1, 1}, {61.3, 1}, {80, 1}, {80.1, 2}, {99, 2},
	}
	for _, c := range cases {
		if got := levelOf(c.pct); got != c.lvl {
			t.Errorf("%.1f%% 分档应 %d, 实得 %d", c.pct, c.lvl, got)
		}
	}
}

func TestFormatUptime(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{3*time.Hour + 12*time.Minute, "3:12"},
		{47 * time.Minute, "0:47"},
		{0, "0:00"},
	}
	for _, c := range cases {
		if got := FormatUptime(c.d); got != c.want {
			t.Errorf("FormatUptime(%v) 应 %q, 实得 %q", c.d, c.want, got)
		}
	}
}

func TestRenderStatsLayout(t *testing.T) {
	out := RenderStats(statsFixture())
	for _, want := range []string{
		"CPU [███░░░░░] 42.1%",
		"MEM [█████░░░] 61.3%",
		"SWAP [█░░░░░░░] 12.4%",
		"LOAD 1.20/1.00/0.80",
		"UP 3:12",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("统计条缺 %q, 实得 %q", want, out)
		}
	}
}

// 无交换分区(Swap<0 哨兵): 仅 SWAP 段降级为 "--", 其余段照常。
func TestRenderStatsNoSwapDegradesSwapOnly(t *testing.T) {
	sf := statsFixture()
	sf.Swap = -1
	out := RenderStats(sf)
	if !strings.Contains(out, "SWAP --") {
		t.Errorf("无交换应渲染 SWAP --, 实得 %q", out)
	}
	if !strings.Contains(out, "CPU [███░░░░░] 42.1%") || !strings.Contains(out, "MEM [█████░░░] 61.3%") {
		t.Errorf("其余段不应受无交换影响, 实得 %q", out)
	}
	if strings.Contains(out, "░") && strings.Contains(out, "SWAP [") {
		t.Errorf("SWAP 段不应再有仪表: %q", out)
	}
}

// 色彩降级验收: 四档 profile 下统计条渲染可读;
// Ascii 档不得含 ANSI 转义, 其余三档必须着色。
func TestRenderStatsColorProfiles(t *testing.T) {
	saved := lipgloss.ColorProfile()
	defer lipgloss.SetColorProfile(saved)

	for _, tc := range []struct {
		p      termenv.Profile
		colors bool
	}{
		{termenv.TrueColor, true},
		{termenv.ANSI256, true},
		{termenv.ANSI, true},
		{termenv.Ascii, false},
	} {
		lipgloss.SetColorProfile(tc.p)
		out := RenderStats(statsFixture())
		hasEsc := strings.Contains(out, "\x1b[")
		if tc.colors && !hasEsc {
			t.Errorf("%v 档应含 ANSI 着色", tc.p)
		}
		if !tc.colors && hasEsc {
			t.Errorf("Ascii 档不应含 ANSI 转义: %q", out)
		}
	}
}
