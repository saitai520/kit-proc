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

// Source 进程数据源接口。真实系统采样实现留待后续 ticket (Task 7)。
type Source interface {
	List() ([]Process, error)
}
