// App 为 Wails 暴露给前端的绑定层, 用 DTO 隔离 internal/proc 类型。
package main

import (
	"fmt"
	"os"

	"kit-proc/internal/proc"
)

// ProcDTO proc.Process 的前端视图, 字段与原型一致。
type ProcDTO struct {
	PID     int     `json:"pid"`
	PPID    int     `json:"ppid"`
	User    string  `json:"user"`
	State   string  `json:"state"`
	NI      int     `json:"ni"`
	CPU     float64 `json:"cpu"`
	Mem     float64 `json:"mem"`
	Port    int     `json:"port"`
	Res     uint64  `json:"res"`
	CPUTime float64 `json:"cpuTime"`
	Cmd     string  `json:"cmd"`
	Start   string  `json:"start"` // "01-02 15:04"
	Threads int     `json:"threads"`
}

// StatsDTO 顶栏资源统计。
type StatsDTO struct {
	CPU       float64 `json:"cpu"`
	Mem       float64 `json:"mem"`
	Swap      float64 `json:"swap"` // proc.SwapNone(-1) 表示无交换分区
	Load1     float64 `json:"load1"`
	Load5     float64 `json:"load5"`
	Load15    float64 `json:"load15"`
	UptimeSec float64 `json:"uptimeSec"`
}

// App 绑定到前端的进程管理服务。
type App struct {
	src proc.Source
}

// NewApp 按环境变量选数据源: KIT_PROC_MOCK=1 用模拟源, 否则真实 ps 源。
func NewApp() *App {
	var src proc.Source = proc.NewPSSource()
	if os.Getenv("KIT_PROC_MOCK") == "1" {
		src = proc.NewMockSource()
	}
	return &App{src: src}
}

func (a *App) List() ([]ProcDTO, error) {
	ps, err := a.src.List()
	if err != nil {
		return nil, err
	}
	out := make([]ProcDTO, len(ps))
	for i, p := range ps {
		out[i] = ProcDTO{
			PID: p.PID, PPID: p.PPID, User: p.User, State: string(p.State),
			NI: p.NI, CPU: p.CPU, Mem: p.Mem, Port: p.Port, Res: p.Res,
			CPUTime: p.CPUTime, Cmd: p.Cmd,
			Start:   p.Start.Format("01-02 15:04"), Threads: p.Threads,
		}
	}
	return out, nil
}

func (a *App) Ports() (map[int][]int, error) { return a.src.Ports() }

func (a *App) Stats() (StatsDTO, error) {
	s, err := a.src.SystemStats()
	if err != nil {
		return StatsDTO{}, err
	}
	return StatsDTO{
		CPU: s.CPU, Mem: s.Mem, Swap: s.Swap,
		Load1: s.Load1, Load5: s.Load5, Load15: s.Load15,
		UptimeSec: s.Uptime.Seconds(),
	}, nil
}

// Signal 逐个发送信号, 多个失败聚合为一个错误。
func (a *App) Signal(pids []int, sig string) error {
	var failed []int
	for _, pid := range pids {
		if err := a.src.Signal(pid, proc.Signal(sig)); err != nil {
			failed = append(failed, pid)
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("信号 %s 发送失败, pid: %v", sig, failed)
	}
	return nil
}

func (a *App) Renice(pid, nice int) error { return a.src.Renice(pid, nice) }

func (a *App) Detail(pid int, kind string) (string, error) {
	return a.src.Detail(pid, proc.DetailKind(kind))
}
