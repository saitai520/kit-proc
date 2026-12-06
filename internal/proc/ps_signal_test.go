package proc

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"
)

// spawnSleep 启动一个 sleep 子进程, 返回其 pid 与清理函数。
func spawnSleep(t *testing.T) (int, func()) {
	t.Helper()
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Fatalf("启动子进程失败: %v", err)
	}
	done := make(chan struct{})
	go func() { cmd.Wait(); close(done) }()
	cleanup := func() {
		cmd.Process.Kill()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
	}
	t.Cleanup(cleanup)
	return cmd.Process.Pid, cleanup
}

// findSelf 在真实源输出里找到测试自身进程。
func findSelf(t *testing.T, s *PSSource) Process {
	t.Helper()
	procs, err := s.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	pid := os.Getpid()
	for _, p := range procs {
		if p.PID == pid {
			return p
		}
	}
	t.Fatalf("List 未包含自身进程 %d", pid)
	return Process{}
}

// SIGSTOP→SIGCONT 行为闭环: 子进程状态 stop→sleep, 随后 SIGTERM 退出。
func TestPSSourceSignalStopContTerm(t *testing.T) {
	s := NewPSSource()
	pid, _ := spawnSleep(t)

	if err := s.Signal(pid, SigStop); err != nil {
		t.Fatalf("SIGSTOP: %v", err)
	}
	procs, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if p := findByPID(t, procs, pid); p.State != StateStop {
		t.Errorf("SIGSTOP 后期望 stop, 实得 %s", p.State)
	}

	if err := s.Signal(pid, SigCont); err != nil {
		t.Fatalf("SIGCONT: %v", err)
	}
	procs, _ = s.List()
	if p := findByPID(t, procs, pid); p.State != StateSleep {
		t.Errorf("SIGCONT 后期望 sleep, 实得 %s", p.State)
	}

	if err := s.Signal(pid, SigTerm); err != nil {
		t.Fatalf("SIGTERM: %v", err)
	}
}

// 不存在的 PID: ESRCH 包装为可读错误。
func TestPSSourceSignalESRCH(t *testing.T) {
	s := NewPSSource()
	err := s.Signal(999999, SigTerm)
	if err == nil {
		t.Fatal("不存在的 PID 应返回错误")
	}
	if !errors.Is(err, syscall.ESRCH) {
		t.Errorf("应包装 ESRCH, 实得 %v", err)
	}
}

// 未知信号名拒绝发送。
func TestPSSourceSignalUnknownSig(t *testing.T) {
	s := NewPSSource()
	pid, _ := spawnSleep(t)
	if err := s.Signal(pid, Signal("SIGUSR1")); err == nil {
		t.Error("未知信号应返回错误")
	}
}

// 对自身 renice 到合法正值, 再经 List 验证 NI 生效; 非特权降优先级(-20)应 EPERM。
func TestPSSourceReniceSelf(t *testing.T) {
	s := NewPSSource()
	self := os.Getpid()
	if err := s.Renice(self, 5); err != nil {
		t.Fatalf("Renice(self, 5): %v", err)
	}
	t.Cleanup(func() { s.Renice(self, 0) })
	if p := findSelf(t, s); p.NI != 5 {
		t.Errorf("Renice 后期望 NI=5, 实得 %d", p.NI)
	}

	if os.Getuid() != 0 {
		if err := s.Renice(self, -20); err == nil {
			t.Error("非 root 降低优先级应失败")
		} else if !errors.Is(err, syscall.EPERM) && !errors.Is(err, syscall.EACCES) {
			// darwin setpriority 无特权降级返回 EACCES, linux 返回 EPERM
			t.Errorf("应包装 EPERM/EACCES, 实得 %v", err)
		}
	}
}

// 不存在的 PID renice 返回错误。
func TestPSSourceReniceESRCH(t *testing.T) {
	if err := NewPSSource().Renice(999999, 5); err == nil {
		t.Error("不存在的 PID 应返回错误")
	}
}
