package proc

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// PSSource 基于 `ps` 命令采集的真实进程数据源 (macOS/Linux 通用)。
// 子进程执行薄封装, 输出解析为纯函数 ParsePsOutput 便于 fixture 黄金测试。
type PSSource struct {
	bin string // ps 可执行路径, 默认 "ps"; 测试可注入
}

// errPsFailed ps 采集命令失败(不存在/权限等)。
var errPsFailed = errors.New("ps 采集失败")

func NewPSSource() *PSSource { return &PSSource{bin: "ps"} }

// psArgs 采集列: PID/用户/状态/NI/CPU%/内存%/RSS/CPU时间/PPID/lstart/命令, `=` 抑制表头。
var psArgs = []string{"-axo", "pid=,user=,state=,ni=,pcpu=,pmem=,rss=,time=,ppid=,lstart=,command="}

func (s PSSource) List() ([]Process, error) {
	// LC_ALL=C 固化 lstart 输出为英文 ANSIC 形态(本地化 locale 会译出中文月份)
	cmd := exec.Command(s.bin, psArgs...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.Output()
	if err != nil {
		// shortcut: 未透传 exec.ExitError 细节, ps 失败场景 UI 只需展示一句话
		return nil, fmt.Errorf("%w: %v", errPsFailed, err)
	}
	return ParsePsOutput(strings.NewReader(string(out)))
}

// signalValues 原型支持的五种信号名 → syscall 信号值。
var signalValues = map[Signal]syscall.Signal{
	SigTerm: syscall.SIGTERM,
	SigKill: syscall.SIGKILL,
	SigHup:  syscall.SIGHUP,
	SigStop: syscall.SIGSTOP,
	SigCont: syscall.SIGCONT,
}

// Signal 向进程发送信号(真实系统调用 syscall.Kill)。
func (s PSSource) Signal(pid int, sig Signal) error {
	val, ok := signalValues[sig]
	if !ok {
		return fmt.Errorf("不支持的信号: %s", sig)
	}
	if err := syscall.Kill(pid, val); err != nil {
		return wrapPidErr("发送信号", pid, err)
	}
	return nil
}

// Renice 调整进程 nice 值(syscall.Setpriority, PRIO_PROCESS)。
// EPERM 等错误原样上抛, 由 UI 既有错误通道呈现。
func (s PSSource) Renice(pid int, nice int) error {
	if err := syscall.Setpriority(syscall.PRIO_PROCESS, pid, nice); err != nil {
		return wrapPidErr("调整优先级", pid, err)
	}
	return nil
}

// wrapPidErr PID 操作失败统一包装: ESRCH 译为"进程不存在", 其余原样透传。
func wrapPidErr(op string, pid int, err error) error {
	if errors.Is(err, syscall.ESRCH) {
		return fmt.Errorf("进程 %d 不存在: %w", pid, err)
	}
	return fmt.Errorf("%s 失败(pid=%d): %w", op, pid, err)
}

// --- Task 9: 深分页详情采集 (线程 = ps -M, fd/网络 = lsof -nP -p) ---

// detailTimeout 慢源(lsof)采集上限; 超时错误沿 Detail 返回由分页文案呈现。
const detailTimeout = 5 * time.Second

// Detail 采集深分页详情: 线程走 `ps -M -p`, fd/网络走 `lsof -nP -p` 一次采集分列。
func (s PSSource) Detail(pid int, kind DetailKind) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), detailTimeout)
	defer cancel()
	pidArg := strconv.Itoa(pid)
	switch kind {
	case DetailThreads:
		out, err := exec.CommandContext(ctx, s.bin, "-M", "-p", pidArg).Output()
		if err != nil {
			return "", fmt.Errorf("线程采集失败(pid=%s): %v", pidArg, err)
		}
		return ParsePsThreads(string(out)), nil
	case DetailFds, DetailConns:
		out, err := exec.CommandContext(ctx, "lsof", "-nP", "-p", pidArg).Output()
		if err != nil {
			return "", fmt.Errorf("采集失败(pid=%s, 可能权限不足或进程已退出): %v", pidArg, err)
		}
		fds, conns := ParseLsofOutput(string(out))
		if kind == DetailFds {
			return fds, nil
		}
		return conns, nil
	case DetailLog:
		// macOS: 统一日志; Linux: systemd journal(不可用给可读文案)
		if runtime.GOOS == "darwin" {
			out, err := exec.CommandContext(ctx, "log", "show", "--style", "compact",
				"--last", "2m", "--predicate", fmt.Sprintf("processID == %d", pid)).Output()
			if err != nil {
				return "", logErr("日志查询失败", ctx, err)
			}
			return ParseLogOutput(string(out)), nil
		}
		if _, err := exec.LookPath("journalctl"); err != nil {
			return "", errors.New("本系统无 journalctl, 无法读取进程日志")
		}
		out, err := exec.CommandContext(ctx, "journalctl", fmt.Sprintf("_PID=%d", pid),
			"-n", "50", "--no-pager", "-q").Output()
		if err != nil {
			return "", logErr("日志查询失败", ctx, err)
		}
		return ParseLogOutput(string(out)), nil
	default:
		return "", fmt.Errorf("未知详情类别 %q", kind)
	}
}

// logErr 日志查询失败统一文案: 超时单列, 其余附原因。
func logErr(op string, ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return fmt.Errorf("%s: 查询超时(5s)", op)
	}
	return fmt.Errorf("%s: %v", op, err)
}

// logMaxLines 日志分页输出上限: 最多保留最近 50 行。
const logMaxLines = 50

// ParseLogOutput 解析日志原始输出为文本行:
// 去除 log show --style compact 的表头行, 逐行保留原样(时间戳/级别已含);
// 超过 logMaxLines 行取尾部(最近日志)。
func ParseLogOutput(out string) string {
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	var kept []string
	for i, line := range lines {
		// 首行表头 "Timestamp  Ty  Process[PID:TID]"; 数据行以日期开头不会撞上
		if i == 0 && strings.HasPrefix(line, "Timestamp") {
			continue
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		kept = append(kept, line)
	}
	if len(kept) > logMaxLines {
		kept = kept[len(kept)-logMaxLines:]
	}
	return strings.Join(kept, "\n")
}

// lsofConnTypes 视为网络连接的 TYPE 列值(macOS 为 IPv4/IPv6, Linux 为 TCP/UDP)。
var lsofConnTypes = map[string]bool{"IPv4": true, "IPv6": true, "TCP": true, "UDP": true}

// ParseLsofOutput 解析 `lsof -nP -p PID` 输出为 (fd 行, 网络连接行) 两段预格式化文本。
// 表头与异常行跳过; NAME 是可选尾列(可含空格如状态后缀), 8 列且末列非数字时视为 NAME,
// 否则回退 DEVICE 列。
func ParseLsofOutput(out string) (fds, conns string) {
	var fdB, connB strings.Builder
	for i, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		// 首行表头 FD 列字面值为 "FD", 数据行(FD 形如 0u/txt/cwd)不会撞上
		if len(f) < 5 || (i == 0 && f[3] == "FD") {
			continue
		}
		name := ""
		switch {
		case len(f) >= 9:
			name = strings.Join(f[8:], " ")
		case len(f) == 8 && !isDigits(f[7]):
			name = f[7]
		default:
			name = f[5] // DEVICE 列兜底(如 PIPE 的 0x 句柄)
		}
		if lsofConnTypes[f[4]] {
			fmt.Fprintf(&connB, "%-4s %-5s %s\n", f[3], f[4], name)
		} else {
			fmt.Fprintf(&fdB, "%-4s %-5s %s\n", f[3], f[4], name)
		}
	}
	return strings.TrimRight(fdB.String(), "\n"), strings.TrimRight(connB.String(), "\n")
}

// isDigits 判定纯十进制数字串(lsof NODE 列形态)。
func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// ParsePsThreads 解析 `ps -M -p PID` 线程输出: 逐行保留对齐, 去除空行。
func ParsePsThreads(out string) string {
	var b strings.Builder
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		b.WriteString(line)
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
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

// parsePsLine 单行解析。前 9 列为无空格字段, 第 10 列 lstart 形如
// "Mon Dec  6 09:41:00 2026"(恰为 time.ANSIC 24 字符), 其后整段为命令列。
func parsePsLine(line string) (Process, bool) {
	fields := make([]string, 0, 10)
	for i := 0; i < 9; i++ {
		line = strings.TrimLeft(line, " ")
		j := strings.IndexByte(line, ' ')
		if j < 0 {
			if i < 8 { // 已取完 9 列之外无后续列
				return Process{}, false
			}
			fields = append(fields, line)
			line = ""
			break
		}
		fields = append(fields, line[:j])
		line = line[j+1:]
	}
	if len(fields) < 9 {
		return Process{}, false
	}

	// lstart 固定 24 字符(ANSIC), 解析失败(异常输出)退化为整段命令列
	line = strings.TrimLeft(line, " ")
	start := time.Time{}
	rest := strings.TrimSpace(line)
	if len(line) >= len(time.ANSIC) {
		if t, err := time.ParseInLocation(time.ANSIC, line[:len(time.ANSIC)], time.Local); err == nil {
			start = t // ps lstart 为本地墙钟时间
			rest = strings.TrimSpace(line[len(time.ANSIC):])
		}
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
		Start:   start,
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
