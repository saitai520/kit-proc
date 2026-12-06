package proc

import (
	"errors"
	"math"
	"testing"
	"time"
)

// macOS 真实命令输出的黄金 fixture(采集于 Darwin 27.x):
// sysctl vm.loadavg / kern.boottime / vm.swapusage / hw.memsize + vm_stat + top -l 1 -n 0
const fixtureLoadavg = "{ 2.17 2.19 1.95 }\n"

const fixtureBoottime = "{ sec = 1795704280, usec = 654693 } Thu Nov 26 22:44:40 2026\n"

const fixtureSwapusage = "total = 1024.00M  used = 225.38M  free = 798.62M  (encrypted)\n"

const fixtureVMStat = `Mach Virtual Memory Statistics: (page size of 16384 bytes)
Pages free:                                    32587.
Pages active:                                 260090.
Pages inactive:                               258029.
Pages speculative:                              1081.
Pages throttled:                                   0.
Pages wired down:                             177029.
Pages purgeable:                               10238.
"Translation faults":                     1632156862.
Pages copy-on-write:                        44606346.
Pages zero filled:                        1147458280.
Pages reactivated:                         102591564.
Pages stored in compressor:                   588561.
Pages occupied by compressor:                 286292.
`

const fixtureTopCPU = `Processes: 512 total, 3 running, 509 sleeping, 2143 threads
CPU usage: 3.70% user, 9.87% sys, 86.41% idle
`

func approx(a, b float64) bool { return math.Abs(a-b) < 0.01 }

func TestParseLoadavg(t *testing.T) {
	l1, l5, l15, err := ParseLoadavg(fixtureLoadavg)
	if err != nil {
		t.Fatalf("不应报错: %v", err)
	}
	if !approx(l1, 2.17) || !approx(l5, 2.19) || !approx(l15, 1.95) {
		t.Errorf("loadavg 解析不符: %v/%v/%v", l1, l5, l15)
	}
	if _, _, _, err := ParseLoadavg("garbage"); err == nil {
		t.Error("非数字输入应报错")
	}
}

func TestParseBoottime(t *testing.T) {
	boot, err := ParseBoottime(fixtureBoottime)
	if err != nil {
		t.Fatalf("不应报错: %v", err)
	}
	now := time.Unix(1795704280+3*3600+12*60, 0)
	up := UptimeSince(boot, now)
	if up != 3*time.Hour+12*time.Minute {
		t.Errorf("uptime 应为 3h12m, 实得 %v", up)
	}
	if _, err := ParseBoottime("no sec here"); err == nil {
		t.Error("缺 sec 字段应报错")
	}
}

func TestParseSwapUsage(t *testing.T) {
	pct, err := ParseSwapUsage(fixtureSwapusage)
	if err != nil {
		t.Fatalf("不应报错: %v", err)
	}
	// 225.38/1024 = 22.01%
	if !approx(pct, 22.01) {
		t.Errorf("swap 占用应约 22.01%%, 实得 %.2f", pct)
	}
	if _, err := ParseSwapUsage("total = 0.00M  used = 0.00M"); !errors.Is(err, ErrNoSwap) {
		t.Errorf("total 为 0 应报 ErrNoSwap, 实得 %v", err)
	}
}

func TestParseMemStat(t *testing.T) {
	// hw.memsize = 17179869184 (16G), pageSize 16384
	// used = active+wired+compressor = 260090+177029+286292 = 723411 页
	pct, err := ParseMemStat(fixtureVMStat, 17179869184)
	if err != nil {
		t.Fatalf("不应报错: %v", err)
	}
	if !approx(pct, 68.99) {
		t.Errorf("内存占用应约 68.99%%, 实得 %.2f", pct)
	}
	if _, err := ParseMemStat("no pages here", 17179869184); err == nil {
		t.Error("缺 active/wired/compressor 行应报错")
	}
}

func TestParseTopCPU(t *testing.T) {
	pct, err := ParseTopCPU(fixtureTopCPU)
	if err != nil {
		t.Fatalf("不应报错: %v", err)
	}
	if !approx(pct, 13.57) {
		t.Errorf("CPU 占用应约 13.57%%(user+sys), 实得 %.2f", pct)
	}
	if _, err := ParseTopCPU("no cpu line"); err == nil {
		t.Error("缺 CPU usage 行应报错")
	}
}

func TestMockSourceSystemStatsDeterministic(t *testing.T) {
	s := NewMockSource()
	a, err := s.SystemStats()
	if err != nil {
		t.Fatalf("Mock 不应报错: %v", err)
	}
	b, _ := s.SystemStats()
	if a != b {
		t.Errorf("Mock 统计应确定性: %v vs %v", a, b)
	}
	if a.CPU != 42.1 || a.Mem != 61.3 || a.Swap != 12.4 {
		t.Errorf("Mock 统计值不符裁定示例: %v", a)
	}
	if a.Load1 != 1.20 || a.Load5 != 1.00 || a.Load15 != 0.80 {
		t.Errorf("Mock 负载不符: %v", a)
	}
	if a.Uptime != 3*time.Hour+12*time.Minute {
		t.Errorf("Mock uptime 应为 3h12m, 实得 %v", a.Uptime)
	}
}
