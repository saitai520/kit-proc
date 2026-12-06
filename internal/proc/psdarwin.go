package proc

import (
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
)

// PSSource 基于 `ps` 命令采集的真实进程数据源 (macOS/Linux 通用)。
// 子进程执行薄封装, 输出解析为纯函数 ParsePsOutput 便于 fixture 黄金测试。
type PSSource struct {
	bin string // ps 可执行路径, 默认 "ps"; 测试可注入
}

// errPsFailed ps 采集命令失败(不存在/权限等)。
var errPsFailed = errors.New("ps 采集失败")

func NewPSSource() *PSSource { return &PSSource{bin: "ps"} }

// psArgs 十列采集: PID/用户/状态/NI/CPU%/内存%/RSS/CPU时间/PPID/命令, `=` 抑制表头。
var psArgs = []string{"-axo", "pid=,user=,state=,ni=,pcpu=,pmem=,rss=,time=,ppid=,command="}

func (s PSSource) List() ([]Process, error) {
	out, err := exec.Command(s.bin, psArgs...).Output()
	if err != nil {
		// shortcut: 未透传 exec.ExitError 细节, ps 失败场景 UI 只需展示一句话
		return nil, fmt.Errorf("%w: %v", errPsFailed, err)
	}
	return ParsePsOutput(strings.NewReader(string(out)))
}

// ParsePsOutput 解析 ps 行式输出为进程列表。
// 异常行(空行/列数不足)直接跳过, 不 panic; 命令列可含空格, 取第 9 列后的原样余串。
func ParsePsOutput(r io.Reader) ([]Process, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	var out []Process
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		p, ok := parsePsLine(line)
		if ok {
			out = append(out, p)
		}
	}
	return out, nil
}

// parsePsLine 单行解析。前 9 列为无空格字段, 之后整段视为命令列。
func parsePsLine(line string) (Process, bool) {
	fields := make([]string, 0, 10)
	rest := ""
	for i := 0; i < 9; i++ {
		line = strings.TrimLeft(line, " ")
		j := strings.IndexByte(line, ' ')
		if j < 0 {
			if i < 8 { // 已取完 9 列之外无命令列
				return Process{}, false
			}
			fields = append(fields, line)
			line = ""
			break
		}
		fields = append(fields, line[:j])
		line = line[j+1:]
	}
	rest = strings.TrimSpace(line)
	if len(fields) < 9 {
		return Process{}, false
	}

	pid, err := strconv.Atoi(fields[0])
	if err != nil {
		return Process{}, false
	}
	ppid, _ := strconv.Atoi(fields[8])
	ni, _ := strconv.Atoi(fields[3])
	cpu, _ := strconv.ParseFloat(fields[4], 64)
	mem, _ := strconv.ParseFloat(fields[5], 64)
	rssKB, _ := strconv.ParseFloat(fields[6], 64)
	cpuSec := parsePsTime(fields[7])
	return Process{
		PID:     pid,
		PPID:    ppid,
		User:    fields[1],
		State:   mapPsState(fields[2]),
		NI:      ni,
		CPU:     cpu,
		Mem:     mem,
		Res:     uint64(rssKB) * 1024, // ps rss 单位 KB, Process.Res 单位字节
		CPUTime: cpuSec,
		Cmd:     rest,
	}, true
}

// mapPsState ps 状态串(首字符)映射五枚举, 如 Ss+/Rs/SN。
// R/A 运行, S/I 睡眠, U/D/W/E 等待, T 停止, Z 僵尸, 未知归睡眠。
func mapPsState(s string) State {
	switch {
	case strings.HasPrefix(s, "R"), strings.HasPrefix(s, "A"):
		return StateRun
	case strings.HasPrefix(s, "U"), strings.HasPrefix(s, "D"),
		strings.HasPrefix(s, "W"), strings.HasPrefix(s, "E"):
		return StateWait
	case strings.HasPrefix(s, "T"):
		return StateStop
	case strings.HasPrefix(s, "Z"):
		return StateDead
	default: // S/I 及未知
		return StateSleep
	}
}

// parsePsTime ps time 列 "MM:SS.ss" 或 "HH:MM:SS.ss" → 秒。
func parsePsTime(t string) float64 {
	parts := strings.Split(t, ":")
	if len(parts) > 3 {
		return 0
	}
	sec := 0.0
	for _, p := range parts {
		v, err := strconv.ParseFloat(p, 64)
		if err != nil {
			return 0
		}
		sec = sec*60 + v
	}
	return sec
}
