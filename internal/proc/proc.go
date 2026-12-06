// Package proc 定义进程数据源接口与进程模型。
package proc

import "time"

// State 进程状态枚举, 与原型一致: run/sleep/wait/stop/dead
type State string

const (
	StateRun   State = "run"
	StateSleep State = "sleep"
	StateWait  State = "wait"
	StateStop  State = "stop"
	StateDead  State = "dead"
)

// Process 十列表格所需的一条进程记录。Res 单位字节, CPUTime 单位秒。
// Port 为监听端口, 0 表示无。
type Process struct {
	PID     int
	PPID    int
	User    string
	State   State
	NI      int
	CPU     float64
	Mem     float64
	Port    int
	Res     uint64
	CPUTime float64
	Cmd     string
	Start   time.Time // 启动时间
	Threads int       // 线程数
}

// Signal 可发送的信号名。
type Signal string

const (
	SigTerm Signal = "SIGTERM"
	SigKill Signal = "SIGKILL"
	SigHup  Signal = "SIGHUP"
	SigStop Signal = "SIGSTOP"
	SigCont Signal = "SIGCONT"
)

// Source 进程数据源接口。
type Source interface {
	List() ([]Process, error)
	// Signal 向进程发送信号; 权限不足(EPERM)等失败返回错误。
	Signal(pid int, sig Signal) error
	// Renice 调整进程 nice 值(调用方负责校验 -20..19)。
	Renice(pid int, nice int) error
	// Detail 查询深分页详情(线程/文件描述符/网络), 返回预格式化文本;
	// 慢源(lsof 等)由实现方自行限时, 失败(权限/超时/无此进程)返回错误。
	Detail(pid int, kind DetailKind) (string, error)
	// Ports 全量监听端口快照(pid → 监听端口列表); 慢源(lsof), 由调用方降频异步调用,
	// 失败(权限/超时)返回错误, 调用方静默保留上次结果。
	Ports() (map[int][]int, error)
	// SystemStats 采集系统资源统计(CPU/内存/Swap 占用率 + 负载均值 + 运行时长)。
	SystemStats() (SystemStats, error)
}

// SwapNone 无交换分区哨兵值(SystemStats.Swap 专用)。
const SwapNone = -1

// SystemStats 顶栏资源统计条的一次采样。百分比均为 0-100;
// Swap < 0(SwapNone)表示无交换分区, UI 仅降级 SWAP 段。
type SystemStats struct {
	CPU    float64
	Mem    float64
	Swap   float64
	Load1  float64
	Load5  float64
	Load15 float64
	Uptime time.Duration
}

// DetailKind 深分页详情类别。
type DetailKind string

const (
	DetailThreads DetailKind = "threads"
	DetailFds     DetailKind = "fds"
	DetailConns   DetailKind = "conns"
	DetailLog     DetailKind = "log"
)
