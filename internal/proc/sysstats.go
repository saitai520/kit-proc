// sysstats.go 系统资源统计采集 (macOS): sysctl + vm_stat + top。
// 命令输出的解析均为纯函数, 以 fixture 黄金测试固化。
package proc

import (
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// sysctl 采集路径裁定:
//   CPU:  top -l 1 -n 0 的 "CPU usage: X% user, Y% sys"(一次采样即时值)
//   负载: sysctl -n vm.loadavg
//   时长: sysctl -n kern.boottime → now-boot
//   Swap: sysctl -n vm.swapusage (used/total)
//   内存: vm_stat 页计数(active+wired+compressor) / hw.memsize

func (s PSSource) SystemStats() (SystemStats, error) {
	loadOut, err := output("sysctl", "-n", "vm.loadavg")
	if err != nil {
		return SystemStats{}, err
	}
	l1, l5, l15, err := ParseLoadavg(loadOut)
	if err != nil {
		return SystemStats{}, err
	}
	bootOut, err := output("sysctl", "-n", "kern.boottime")
	if err != nil {
		return SystemStats{}, err
	}
	boot, err := ParseBoottime(bootOut)
	if err != nil {
		return SystemStats{}, err
	}
	swapOut, err := output("sysctl", "-n", "vm.swapusage")
	if err != nil {
		return SystemStats{}, err
	}
	swap, err := ParseSwapUsage(swapOut)
	if err != nil {
		if !errors.Is(err, ErrNoSwap) { // 无交换分区仅 SWAP 段降级, 其余段照常
			return SystemStats{}, err
		}
		swap = SwapNone
	}
	memsizeOut, err := output("sysctl", "-n", "hw.memsize")
	if err != nil {
		return SystemStats{}, err
	}
	memsize, err := strconv.ParseUint(strings.TrimSpace(memsizeOut), 10, 64)
	if err != nil {
		return SystemStats{}, fmt.Errorf("hw.memsize 解析失败: %w", err)
	}
	vmOut, err := output("vm_stat")
	if err != nil {
		return SystemStats{}, err
	}
	mem, err := ParseMemStat(vmOut, memsize)
	if err != nil {
		return SystemStats{}, err
	}
	topOut, err := output("top", "-l", "1", "-n", "0")
	if err != nil {
		return SystemStats{}, err
	}
	cpu, err := ParseTopCPU(topOut)
	if err != nil {
		return SystemStats{}, err
	}
	return SystemStats{
		CPU: cpu, Mem: mem, Swap: swap,
		Load1: l1, Load5: l5, Load15: l15,
		Uptime: UptimeSince(boot, time.Now()),
	}, nil
}

// output 运行命令并返回标准输出(trimmed)。
func output(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return "", fmt.Errorf("%s 采集失败: %v", name, err)
	}
	return string(out), nil
}

var loadavgRe = regexp.MustCompile(`{ *([0-9.]+) +([0-9.]+) +([0-9.]+) *}`)

// ParseLoadavg 解析 `sysctl -n vm.loadavg` 输出 "{ 2.17 2.19 1.95 }"。
func ParseLoadavg(s string) (l1, l5, l15 float64, err error) {
	m := loadavgRe.FindStringSubmatch(s)
	if m == nil {
		return 0, 0, 0, fmt.Errorf("vm.loadavg 解析失败: %q", s)
	}
	var vals []float64
	for _, f := range m[1:] {
		v, e := strconv.ParseFloat(f, 64)
		if e != nil {
			return 0, 0, 0, fmt.Errorf("vm.loadavg 非数字: %q", s)
		}
		vals = append(vals, v)
	}
	return vals[0], vals[1], vals[2], nil
}

var boottimeRe = regexp.MustCompile(`sec = (\d+)`)

// ParseBoottime 解析 `sysctl -n kern.boottime` 输出中的 epoch 秒。
func ParseBoottime(s string) (int64, error) {
	m := boottimeRe.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("kern.boottime 解析失败: %q", s)
	}
	return strconv.ParseInt(m[1], 10, 64)
}

// UptimeSince 由 boot epoch 秒计算运行时长。
func UptimeSince(bootSec int64, now time.Time) time.Duration {
	return now.Sub(time.Unix(bootSec, 0))
}

var swapUsageRe = regexp.MustCompile(`total = ([0-9.]+)M +used = ([0-9.]+)M`)

// ErrNoSwap 无交换分区(vm.swapusage total=0); 统计条仅 SWAP 段降级, 其余段照常。
var ErrNoSwap = errors.New("无交换分区")

// ParseSwapUsage 解析 `sysctl -n vm.swapusage` 输出为占用百分比;
// total 为 0 返回 ErrNoSwap(调用方按无交换降级, 不视为采集失败)。
func ParseSwapUsage(s string) (float64, error) {
	m := swapUsageRe.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("vm.swapusage 解析失败: %q", s)
	}
	total, err1 := strconv.ParseFloat(m[1], 64)
	used, err2 := strconv.ParseFloat(m[2], 64)
	if err1 != nil || err2 != nil {
		return 0, fmt.Errorf("vm.swapusage 非数字: %q", s)
	}
	if total <= 0 {
		return 0, fmt.Errorf("%w: total=0: %q", ErrNoSwap, s)
	}
	return used / total * 100, nil
}

var vmStatPageRe = regexp.MustCompile(`Pages (\w+)[^:]*:\s+(\d+)\.`)

// ParseMemStat 解析 `vm_stat` 输出为内存占用百分比:
// (active + wired + compressor)/总字节。任一关键页计数缺失即报错。
func ParseMemStat(s string, totalBytes uint64) (float64, error) {
	if totalBytes == 0 {
		return 0, fmt.Errorf("hw.memsize 为 0")
	}
	pages := map[string]uint64{}
	for _, m := range vmStatPageRe.FindAllStringSubmatch(s, -1) {
		v, err := strconv.ParseUint(m[2], 10, 64)
		if err != nil {
			continue
		}
		pages[m[1]] = v
	}
	var used uint64
	for _, key := range []string{"active", "wired", "occupied"} { // occupied = occupied by compressor
		v, ok := pages[key]
		if !ok {
			return 0, fmt.Errorf("vm_stat 缺关键页计数 %s", key)
		}
		used += v
	}
	// 页大小从首行 "page size of N bytes" 取, 缺省 16384(Apple Silicon)
	size := int64(16384)
	if m := regexp.MustCompile(`page size of (\d+) bytes`).FindStringSubmatch(s); m != nil {
		if v, err := strconv.ParseInt(m[1], 10, 64); err == nil {
			size = v
		}
	}
	return float64(used) * float64(size) / float64(totalBytes) * 100, nil
}

var topCPURe = regexp.MustCompile(`CPU usage: ([0-9.]+)% user, ([0-9.]+)% sys`)

// ParseTopCPU 解析 `top -l 1 -n 0` 的 CPU 占用: user+sys 百分比。
func ParseTopCPU(s string) (float64, error) {
	m := topCPURe.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("CPU usage 解析失败: %q", s)
	}
	user, err1 := strconv.ParseFloat(m[1], 64)
	sys, err2 := strconv.ParseFloat(m[2], 64)
	if err1 != nil || err2 != nil {
		return 0, fmt.Errorf("CPU usage 非数字: %q", s)
	}
	return user + sys, nil
}
