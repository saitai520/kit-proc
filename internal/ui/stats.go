// stats.go 顶栏系统资源统计条: 仪表分档变色纯渲染, 与 Model 解耦可独立断言。
package ui

import (
	"fmt"
	"strings"
	"time"

	"kit-proc/internal/proc"
)

// gaugeCells 仪表格数; gaugeFull/gaugeEmpty 实心/空心字符。
const (
	gaugeCells = 8
	gaugeFull  = "█"
	gaugeEmpty = "░"
)

// gaugeBar 8 格块字符仪表: 按占用率取实心格数, 四舍五入并钳制到 0..8。
func gaugeBar(pct float64) string {
	filled := int(pct/100*gaugeCells + 0.5)
	if filled < 0 {
		filled = 0
	}
	if filled > gaugeCells {
		filled = gaugeCells
	}
	return strings.Repeat(gaugeFull, filled) + strings.Repeat(gaugeEmpty, gaugeCells-filled)
}

// levelOf 占用率分档: 0 正常 / 1 偏高(>50) / 2 危险(>80)。
func levelOf(pct float64) int {
	switch {
	case pct > 80:
		return 2
	case pct > 50:
		return 1
	default:
		return 0
	}
}

// FormatUptime 运行时长 "H:MM"(小时:分钟), 负值钳为 0:00。
func FormatUptime(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	return fmt.Sprintf("%d:%02d", int(d.Hours()), int(d.Minutes())%60)
}

// RenderStats 渲染统计条一行:
// CPU [███░░░░░] 42.1%  MEM [...] 61.3%  SWAP [...] 12.4%  LOAD 1.20/1.00/0.80  UP 3:12
func RenderStats(s proc.SystemStats) string {
	gauge := func(label string, pct float64) string {
		st := levelStyles[levelOf(pct)]
		return fmt.Sprintf("%s [%s] %.1f%%", label, st.Render(gaugeBar(pct)), pct)
	}
	swapSeg := gauge("SWAP", s.Swap)
	if s.Swap < 0 { // SwapNone: 无交换分区, 仅此段降级
		swapSeg = "SWAP --"
	}
	parts := []string{
		gauge("CPU", s.CPU),
		gauge("MEM", s.Mem),
		swapSeg,
		fmt.Sprintf("LOAD %.2f/%.2f/%.2f", s.Load1, s.Load5, s.Load15),
		"UP " + FormatUptime(s.Uptime),
	}
	return strings.Join(parts, "  ")
}
