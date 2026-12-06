package proc

import (
	"sync"
	"testing"
)

// 编译期断言: MockSource 实现了 Source 接口
var _ Source = (*MockSource)(nil)

func TestMockSourceListReturns36Processes(t *testing.T) {
	src := NewMockSource()
	procs, err := src.List()
	if err != nil {
		t.Fatalf("List() 返回错误: %v", err)
	}
	if len(procs) != 36 {
		t.Fatalf("期望 36 条进程, 实得 %d", len(procs))
	}
}

func TestMockSourceFieldsPopulated(t *testing.T) {
	src := NewMockSource()
	procs, _ := src.List()

	// PID=1 launchd: root, run, NI -20, cmd /sbin/launchd
	p1 := findByPID(t, procs, 1)
	if p1.User != "root" || p1.State != StateRun {
		t.Errorf("PID 1 期望 root/run, 实得 %s/%s", p1.User, p1.State)
	}
	if p1.NI != -20 {
		t.Errorf("PID 1 期望 NI=-20, 实得 %d", p1.NI)
	}
	if p1.Cmd != "/sbin/launchd" {
		t.Errorf("PID 1 命令不符: %s", p1.Cmd)
	}
	if p1.PPID != 0 {
		t.Errorf("PID 1 为根进程, 期望 PPID=0, 实得 %d", p1.PPID)
	}

	// 端口映射: 601 -> 3000
	p601 := findByPID(t, procs, 601)
	if p601.Port != 3000 {
		t.Errorf("PID 601 期望 Port=3000, 实得 %d", p601.Port)
	}

	// ppid 映射: 733 -> 915
	p733 := findByPID(t, procs, 733)
	if p733.PPID != 915 {
		t.Errorf("PID 733 期望 PPID=915, 实得 %d", p733.PPID)
	}

	// 无端口进程 Port 为 0
	p88 := findByPID(t, procs, 88)
	if p88.Port != 0 {
		t.Errorf("PID 88 期望无端口(0), 实得 %d", p88.Port)
	}

	// Res 为字节量, CPUTime 为秒, 应非零
	if p601.Res == 0 || p601.CPUTime == 0 {
		t.Errorf("PID 601 Res/CPUTime 应有值: %d/%f", p601.Res, p601.CPUTime)
	}
}

func TestMockSourceStartAndThreadsPopulated(t *testing.T) {
	procs, _ := NewMockSource().List()
	for _, p := range procs {
		if p.Start.IsZero() {
			t.Errorf("PID %d Start 未填充", p.PID)
		}
		if p.Threads < 1 {
			t.Errorf("PID %d Threads 应>=1, 实得 %d", p.PID, p.Threads)
		}
	}
}

func TestMockSourceStatesCoverAllFive(t *testing.T) {
	src := NewMockSource()
	procs, _ := src.List()
	seen := map[State]bool{}
	for _, p := range procs {
		switch p.State {
		case StateRun, StateSleep, StateWait, StateStop, StateDead:
			seen[p.State] = true
		default:
			t.Errorf("未知状态 %q (PID %d)", p.State, p.PID)
		}
	}
	for _, s := range []State{StateRun, StateSleep, StateWait, StateStop, StateDead} {
		if !seen[s] {
			t.Errorf("五状态未全覆盖, 缺 %s", s)
		}
	}
}

func findByPID(t *testing.T, procs []Process, pid int) Process {
	t.Helper()
	for _, p := range procs {
		if p.PID == pid {
			return p
		}
	}
	t.Fatalf("找不到 PID %d", pid)
	return Process{}
}

// Important-2 回归: Ports/Detail 在 tea.Cmd goroutine 执行而 Signal/Renice/
// reload 在 Update goroutine, mock 模式下真实并发 — 所有方法须可安全并发
// (go test -race 下验证)。
func TestMockSourceConcurrentAccess(t *testing.T) {
	src := NewMockSource()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = src.List()
			_, _ = src.Ports()
			_, _ = src.Detail(1, DetailThreads)
			_ = src.Signal(88, SigStop)
			_ = src.Renice(88, 5)
			src.SetError(88, nil)
		}()
	}
	wg.Wait()
}
