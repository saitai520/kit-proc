package proc

import (
	"errors"
	"slices"
	"testing"
)

// --- Ticket 04: Signal/Renice 接口扩展 + 错误注入 ---

func TestMockSourceImplementsSignalAndRenice(t *testing.T) {
	var _ Source = (*MockSource)(nil)
}

// SIGTERM/SIGKILL 将进程置 dead 且 CPU 清零。
func TestMockSignalTermAndKillSetDead(t *testing.T) {
	for _, sig := range []Signal{SigTerm, SigKill} {
		src := NewMockSource()
		if err := src.Signal(401, sig); err != nil {
			t.Fatalf("Signal(401, %s) 返回错误: %v", sig, err)
		}
		procs, _ := src.List()
		p := findByPID(t, procs, 401)
		if p.State != StateDead {
			t.Errorf("%s 后期望 dead, 实得 %s", sig, p.State)
		}
		if p.CPU != 0 {
			t.Errorf("%s 后 CPU 应清零, 实得 %f", sig, p.CPU)
		}
	}
}

// SIGHUP 不改变状态(原型 applySignal 只对 SIGKILL/SIGTERM 置 dead)。
// 旧断言(SIGHUP 置 dead)作废: 原型语义裁定 SIGHUP 不属于终止类信号。
func TestMockSignalHupKeepsState(t *testing.T) {
	src := NewMockSource()
	before, _ := src.List()
	p0 := findByPID(t, before, 601)
	if err := src.Signal(601, SigHup); err != nil {
		t.Fatalf("SIGHUP 返回错误: %v", err)
	}
	procs, _ := src.List()
	if p := findByPID(t, procs, 601); p.State != p0.State {
		t.Errorf("SIGHUP 不得改变状态, 期望 %s 实得 %s", p0.State, p.State)
	}
}

// SIGSTOP 置 stop; SIGCONT 仅 stop→sleep(原型: 其余态不变, 不直接置 run)。
func TestMockSignalStopAndContToggleState(t *testing.T) {
	src := NewMockSource()
	if err := src.Signal(88, SigStop); err != nil {
		t.Fatalf("SIGSTOP 返回错误: %v", err)
	}
	procs, _ := src.List()
	if p := findByPID(t, procs, 88); p.State != StateStop {
		t.Errorf("SIGSTOP 后期望 stop, 实得 %s", p.State)
	}
	if err := src.Signal(88, SigCont); err != nil {
		t.Fatalf("SIGCONT 返回错误: %v", err)
	}
	procs, _ = src.List()
	if p := findByPID(t, procs, 88); p.State != StateSleep {
		t.Errorf("SIGCONT 后期望 sleep, 实得 %s", p.State)
	}
	// 非 stop 态 SIGCONT 不变(sleep 保持 sleep)
	if err := src.Signal(88, SigCont); err != nil {
		t.Fatalf("SIGCONT 返回错误: %v", err)
	}
	procs, _ = src.List()
	if p := findByPID(t, procs, 88); p.State != StateSleep {
		t.Errorf("sleep 态 SIGCONT 应保持 sleep, 实得 %s", p.State)
	}
}

// 未知信号与不存在的 PID 返回错误且不改状态。
func TestMockSignalRejectsUnknownSigAndPID(t *testing.T) {
	src := NewMockSource()
	if err := src.Signal(88, Signal("SIGUSR1")); err == nil {
		t.Error("未知信号应返回错误")
	}
	if err := src.Signal(99999, SigTerm); err == nil {
		t.Error("不存在的 PID 应返回错误")
	}
	procs, _ := src.List()
	if p := findByPID(t, procs, 88); p.State != StateSleep {
		t.Errorf("失败操作不应改状态, 实得 %s", p.State)
	}
}

// Renice 修改 NI, 作用持续到后续 List。
func TestMockReniceUpdatesNI(t *testing.T) {
	src := NewMockSource()
	if err := src.Renice(601, 15); err != nil {
		t.Fatalf("Renice 返回错误: %v", err)
	}
	procs, _ := src.List()
	if p := findByPID(t, procs, 601); p.NI != 15 {
		t.Errorf("Renice 后期望 NI=15, 实得 %d", p.NI)
	}
}

func TestMockReniceMissingPID(t *testing.T) {
	if err := NewMockSource().Renice(99999, 5); err == nil {
		t.Error("不存在的 PID 应返回错误")
	}
}

// SetError 注入的 PID 操作错误被原样返回(EPERM 场景), 清除后恢复。
func TestMockSetErrorInjectsFailure(t *testing.T) {
	src := NewMockSource()
	eperm := errors.New("EPERM: operation not permitted")
	src.SetError(401, eperm)
	if err := src.Signal(401, SigTerm); !errors.Is(err, eperm) {
		t.Errorf("Signal 应返回注入错误, 实得 %v", err)
	}
	if err := src.Renice(401, 5); !errors.Is(err, eperm) {
		t.Errorf("Renice 应返回注入错误, 实得 %v", err)
	}
	// 其他 PID 不受影响
	if err := src.Signal(88, SigTerm); err != nil {
		t.Errorf("未注入的 PID 不应失败: %v", err)
	}
	// 错误注入期间进程未被改动
	procs, _ := src.List()
	if p := findByPID(t, procs, 401); p.State != StateRun {
		t.Errorf("注入错误时进程不应被改动, 实得 %s", p.State)
	}
	// 清除后恢复
	src.SetError(401, nil)
	if err := src.Signal(401, SigTerm); err != nil {
		t.Errorf("清除后 Signal 应成功: %v", err)
	}
}

// 信号操作只影响目标进程。
func TestMockSignalAffectsOnlyTarget(t *testing.T) {
	src := NewMockSource()
	if err := src.Signal(401, SigTerm); err != nil {
		t.Fatal(err)
	}
	procs, _ := src.List()
	if p := findByPID(t, procs, 88); p.State != StateSleep {
		t.Errorf("无关进程状态不应变化, 实得 %s", p.State)
	}
	if slices.ContainsFunc(procs, func(p Process) bool { return p.PID == 401 && p.CPU != 0 }) {
		t.Error("目标进程 CPU 应清零")
	}
}
