package proc

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

// MockSource 固定 36 条模拟进程, 数据形态与 index.html 原型 BASE 数组一致
// (数值不必逐值相同), 沿用原型的 PPID/PORT 映射。
// 支持信号/renice 操作与按 PID 注入操作错误(EPERM 场景)。
// mu 保护 procs/errs: Ports/Detail 在 tea.Cmd goroutine 执行,
// Signal/Renice/reload 在 Update goroutine, mock 模式下真实并发。
type MockSource struct {
	mu    sync.Mutex
	procs []Process
	errs  map[int]error
}

func NewMockSource() *MockSource { return &MockSource{} }

// SetError 注入指定 PID 的操作错误, Signal/Renice 原样返回; 传 nil 清除。
func (s *MockSource) SetError(pid int, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.errs == nil {
		s.errs = map[int]error{}
	}
	s.errs[pid] = err
}

// init 首次访问时从静态数据初始化可变副本(启动时间/线程数确定性填充)。
// 调用方须已持有 mu。
func (s *MockSource) init() {
	if s.procs != nil {
		return
	}
	base := time.Date(2026, 12, 6, 8, 0, 0, 0, time.Local)
	s.procs = make([]Process, len(mockProcs))
	for i, p := range mockProcs {
		if p.Start.IsZero() {
			p.Start = base.Add(time.Duration(i) * time.Minute)
		}
		if p.Threads == 0 {
			p.Threads = 1 + i%8
		}
		s.procs[i] = p
	}
}

// lookup 返回 pid 在可变副本中的下标, 不存在返回 -1。调用方须已持有 mu。
func (s *MockSource) lookup(pid int) int {
	s.init()
	for i := range s.procs {
		if s.procs[i].PID == pid {
			return i
		}
	}
	return -1
}

func (s *MockSource) List() ([]Process, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.init()
	return slices.Clone(s.procs), nil
}

func (s *MockSource) Signal(pid int, sig Signal) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.errs[pid]; err != nil {
		return err
	}
	i := s.lookup(pid)
	if i < 0 {
		return fmt.Errorf("无此进程 PID %d", pid)
	}
	switch sig {
	case SigTerm, SigKill:
		// 终止类信号: 进程退出置 dead, CPU 清零
		s.procs[i].State = StateDead
		s.procs[i].CPU = 0
	case SigHup:
		// 原型 applySignal: SIGHUP 不改变状态(非终止类)
	case SigStop:
		s.procs[i].State = StateStop
	case SigCont:
		// 原型: SIGCONT 仅 stop→sleep, 其余态不变
		if s.procs[i].State == StateStop {
			s.procs[i].State = StateSleep
		}
	default:
		return fmt.Errorf("不支持的信号 %s", sig)
	}
	return nil
}

func (s *MockSource) Renice(pid int, nice int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.errs[pid]; err != nil {
		return err
	}
	i := s.lookup(pid)
	if i < 0 {
		return fmt.Errorf("无此进程 PID %d", pid)
	}
	s.procs[i].NI = nice
	return nil
}

// SystemStats 返回确定性的资源统计(裁定示例值), 供 UI 测试与演示。
func (s *MockSource) SystemStats() (SystemStats, error) {
	return SystemStats{
		CPU: 42.1, Mem: 61.3, Swap: 12.4,
		Load1: 1.20, Load5: 1.00, Load15: 0.80,
		Uptime: 3*time.Hour + 12*time.Minute,
	}, nil
}

// Detail 返回确定性详情文本; 错误复用 SetError 按 pid 注入, 未知 pid/类别返回错误。
func (s *MockSource) Detail(pid int, kind DetailKind) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.errs[pid]; err != nil {
		return "", err
	}
	i := s.lookup(pid)
	if i < 0 {
		return "", fmt.Errorf("无此进程 PID %d", pid)
	}
	p := s.procs[i]
	switch kind {
	case DetailThreads:
		return fmt.Sprintf("线程: %d\nTID     状态\n%d:1    sleep\n%d:2    run\n%d:3    run", p.Threads, p.PID, p.PID, p.PID), nil
	case DetailFds:
		return fmt.Sprintf("FD   TYPE  NAME\n0u   CHR   /dev/ttys%03d\n4r   REG   /etc/hosts", p.PID%1000), nil
	case DetailConns:
		if p.Port == 0 {
			return "无网络连接", nil
		}
		return fmt.Sprintf("连接: 1\nFD   TYPE  NAME\n4u   TCP   *:%d (LISTEN)", p.Port), nil
	case DetailLog:
		return mockLogLines(p), nil
	default:
		return "", fmt.Errorf("未知详情类别 %q", kind)
	}
}

// mockLogLines Mock 日志样例: 7 行带时间戳与级别(info/warn/err 混合),
// 形态贴近 log show --style compact / 原型的日志呈现。
func mockLogLines(p Process) string {
	return strings.Join([]string{
		fmt.Sprintf("2026-12-06 08:00:01.123 If %s[%d:t1] [info] server started on *:%d", baseName(p.Cmd), p.PID, p.Port),
		fmt.Sprintf("2026-12-06 08:00:02.456 If %s[%d:t1] [info] config loaded from /etc/app.yml", baseName(p.Cmd), p.PID),
		fmt.Sprintf("2026-12-06 08:00:03.789 If %s[%d:t2] [info] 3 workers ready", baseName(p.Cmd), p.PID),
		fmt.Sprintf("2026-12-06 08:00:05.012 Wf %s[%d:t2] [warn] slow query took 1.2s", baseName(p.Cmd), p.PID),
		fmt.Sprintf("2026-12-06 08:00:06.234 Wf %s[%d:t3] [warn] retrying upstream (2/5)", baseName(p.Cmd), p.PID),
		fmt.Sprintf("2026-12-06 08:00:07.345 Ef %s[%d:t3] [err] upstream timeout after 5s", baseName(p.Cmd), p.PID),
		fmt.Sprintf("2026-12-06 08:00:08.456 Ef %s[%d:t1] [err] request handler panicked: bad request", baseName(p.Cmd), p.PID),
	}, "\n")
}

// baseName 命令列取可执行名(路径取尾段), 日志行进程名形态。
func baseName(cmd string) string {
	if i := strings.LastIndexByte(cmd, '/'); i >= 0 {
		return cmd[i+1:]
	}
	return cmd
}

// Ports 模拟端口快照: 由静态数据的 Port 字段派生(pid → [port])。
func (s *MockSource) Ports() (map[int][]int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.init()
	ports := map[int][]int{}
	for _, p := range s.procs {
		if p.Port != 0 {
			ports[p.PID] = []int{p.Port}
		}
	}
	return ports, nil
}

var mockProcs = []Process{
	{PID: 1, PPID: 0, User: "root", State: StateRun, NI: -20, CPU: 0.0, Mem: 0.1, Res: 15200, CPUTime: 65432, Cmd: "/sbin/launchd"},
	{PID: 88, PPID: 1, User: "root", State: StateSleep, NI: 0, CPU: 0.0, Mem: 0.2, Res: 24300, CPUTime: 9821, Cmd: "/usr/libexec/logd"},
	{PID: 141, PPID: 1, User: "root", State: StateSleep, NI: 0, CPU: 0.1, Mem: 0.3, Res: 38100, CPUTime: 21340, Cmd: "/usr/libexec/configd"},
	{PID: 203, PPID: 1, User: "explore", State: StateSleep, NI: 0, CPU: 0.0, Mem: 0.4, Res: 51200, CPUTime: 1876, Cmd: "/usr/sbin/cfprefsd"},
	{PID: 268, PPID: 1, User: "root", State: StateSleep, NI: -10, CPU: 0.0, Mem: 0.2, Res: 28700, CPUTime: 4210, Cmd: "/usr/libexec/SecurityAgent"},
	{PID: 312, PPID: 1, User: "root", State: StateSleep, NI: 0, CPU: 0.2, Mem: 0.5, Res: 68400, CPUTime: 54320, Cmd: "/usr/libexec/opendirectoryd"},
	{PID: 401, PPID: 1, User: "explore", State: StateRun, NI: 0, CPU: 1.8, Mem: 1.2, Res: 158000, CPUTime: 945300, Cmd: "/Applications/iTerm.app/Contents/MacOS/iTerm2"},
	{PID: 455, PPID: 401, User: "explore", State: StateSleep, NI: 0, CPU: 0.3, Mem: 2.1, Res: 271000, CPUTime: 1204830, Cmd: "/Applications/Chrome.app/Contents/MacOS/Chrome"},
	{PID: 461, PPID: 455, User: "explore", State: StateSleep, NI: 0, CPU: 0.9, Mem: 1.8, Res: 232000, CPUTime: 890210, Cmd: "/Applications/Chrome.app Helper (Renderer)"},
	{PID: 470, PPID: 455, User: "explore", State: StateSleep, NI: 0, CPU: 0.4, Mem: 1.1, Res: 148000, CPUTime: 320400, Cmd: "/Applications/Chrome.app Helper (GPU)"},
	{PID: 512, PPID: 1, User: "www-data", State: StateSleep, NI: 0, CPU: 0.6, Mem: 0.8, Port: 80, Res: 104000, CPUTime: 453200, Cmd: "nginx: worker process"},
	{PID: 513, PPID: 1, User: "www-data", State: StateSleep, NI: 0, CPU: 0.5, Mem: 0.8, Port: 80, Res: 101000, CPUTime: 441800, Cmd: "nginx: worker process"},
	{PID: 520, PPID: 1, User: "postgres", State: StateSleep, NI: 0, CPU: 0.7, Mem: 3.2, Port: 5432, Res: 412000, CPUTime: 1204500, Cmd: "postgres: checkpointer"},
	{PID: 521, PPID: 1, User: "postgres", State: StateSleep, NI: 0, CPU: 0.2, Mem: 2.9, Port: 5432, Res: 376000, CPUTime: 986200, Cmd: "postgres: background writer"},
	{PID: 522, PPID: 1, User: "postgres", State: StateRun, NI: 0, CPU: 2.4, Mem: 3.0, Port: 5432, Res: 389000, CPUTime: 1102300, Cmd: "postgres: walwriter"},
	{PID: 530, PPID: 1, User: "redis", State: StateSleep, NI: 0, CPU: 1.1, Mem: 1.5, Port: 6379, Res: 196000, CPUTime: 2041800, Cmd: "redis-server *:6379"},
	{PID: 541, PPID: 1, User: "mysql", State: StateSleep, NI: 0, CPU: 0.9, Mem: 4.8, Port: 3306, Res: 618000, CPUTime: 1820400, Cmd: "mysqld --defaults-file=/etc/my.cnf"},
	{PID: 601, PPID: 401, User: "explore", State: StateRun, NI: 5, CPU: 12.6, Mem: 2.4, Port: 3000, Res: 310000, CPUTime: 452100, Cmd: "/usr/local/bin/node dev-server.js"},
	{PID: 615, PPID: 601, User: "explore", State: StateRun, NI: 10, CPU: 8.3, Mem: 1.9, Port: 5173, Res: 246000, CPUTime: 384500, Cmd: "vite build --watch"},
	{PID: 622, PPID: 601, User: "explore", State: StateSleep, NI: 0, CPU: 0.8, Mem: 1.4, Port: 8100, Res: 182000, CPUTime: 921400, Cmd: "/usr/local/bin/python3 worker.py"},
	{PID: 630, PPID: 1, User: "explore", State: StateWait, NI: 0, CPU: 3.1, Mem: 0.6, Res: 82000, CPUTime: 145200, Cmd: "mds_stores"},
	{PID: 644, PPID: 1, User: "root", State: StateSleep, NI: 0, CPU: 0.1, Mem: 0.3, Res: 44200, CPUTime: 28410, Cmd: "/usr/libexec/diskarbitrationd"},
	{PID: 701, PPID: 1, User: "explore", State: StateRun, NI: 0, CPU: 4.2, Mem: 3.8, Res: 492000, CPUTime: 1892300, Cmd: "/Applications/Cursor.app/Contents/MacOS/Cursor"},
	{PID: 715, PPID: 701, User: "explore", State: StateSleep, NI: 0, CPU: 1.2, Mem: 2.2, Res: 284000, CPUTime: 640200, Cmd: "Cursor Helper (PluginHost)"},
	{PID: 720, PPID: 701, User: "explore", State: StateSleep, NI: 0, CPU: 2.1, Mem: 3.1, Res: 402000, CPUTime: 1240800, Cmd: "Cursor Helper (Renderer)"},
	{PID: 733, PPID: 915, User: "explore", State: StateDead, NI: 0, CPU: 0.0, Mem: 0.0, Res: 0, CPUTime: 15230, Cmd: "go build -o kit-proc ./cmd/kit-proc"},
	{PID: 741, PPID: 401, User: "explore", State: StateStop, NI: 19, CPU: 0.0, Mem: 0.5, Res: 68000, CPUTime: 8210, Cmd: "tail -f /var/log/system.log"},
	{PID: 802, PPID: 1, User: "systemd+", State: StateSleep, NI: 0, CPU: 0.2, Mem: 0.4, Port: 53, Res: 52100, CPUTime: 38240, Cmd: "/lib/systemd/systemd-resolved"},
	{PID: 810, PPID: 1, User: "systemd+", State: StateSleep, NI: 0, CPU: 0.1, Mem: 0.3, Res: 41200, CPUTime: 19280, Cmd: "/lib/systemd/systemd-timesyncd"},
	{PID: 901, PPID: 1, User: "root", State: StateSleep, NI: -5, CPU: 0.4, Mem: 0.9, Port: 22, Res: 118000, CPUTime: 421300, Cmd: "/usr/sbin/sshd -D"},
	{PID: 915, PPID: 901, User: "explore", State: StateSleep, NI: 0, CPU: 0.1, Mem: 0.2, Res: 30100, CPUTime: 12480, Cmd: "sshd: explore@pts/2"},
	{PID: 1002, PPID: 915, User: "explore", State: StateRun, NI: 0, CPU: 6.8, Mem: 1.7, Res: 221000, CPUTime: 782400, Cmd: "/usr/local/bin/go run ./main.go"},
	{PID: 1044, PPID: 1049, User: "explore", State: StateSleep, NI: 0, CPU: 0.5, Mem: 1.0, Port: 18080, Res: 132000, CPUTime: 231400, Cmd: "docker-proxy -container-id a91f"},
	{PID: 1049, PPID: 1, User: "root", State: StateRun, NI: 0, CPU: 1.9, Mem: 1.3, Res: 168000, CPUTime: 640200, Cmd: "docker-containerd --config /etc/containerd"},
	{PID: 1101, PPID: 1, User: "root", State: StateDead, NI: 0, CPU: 0.0, Mem: 0.0, Res: 0, CPUTime: 320, Cmd: "cron"},
	{PID: 1108, PPID: 1, User: "root", State: StateSleep, NI: 0, CPU: 0.0, Mem: 0.1, Res: 18400, CPUTime: 4210, Cmd: "/usr/sbin/cron -f"},
}
