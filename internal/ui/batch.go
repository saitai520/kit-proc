// batch.go 批量标记集合与群发目标计算。
// Space 切换标记, 标记集合按 pid 全局持有(过滤/视图切换不丢失);
// K/P/R/N 优先作用于标记集合, 无标记回退当前选中; 终止成功后自动清标记。
package ui

import (
	"fmt"
	"kit-proc/internal/proc"
)

// terminatingSig 终止类信号(原型 kill-confirm 仅 KILL/TERM 清 marked/selPid):
// 发送成功后清除该进程的标记并关闭详情面板。
func terminatingSig(sig proc.Signal) bool {
	return sig == proc.SigTerm || sig == proc.SigKill
}

// resolveTargets 群发目标计算(纯函数): 标记集合优先, 仅保留仍存在于 procs 中的 pid
// (按 procs 顺序输出), 无标记时回退 fallback; 标记全部消失不回退, 返回空。
func resolveTargets(marked map[int]bool, procs []proc.Process, fallback proc.Process, hasFallback bool) []int {
	if len(marked) > 0 {
		var out []int
		for _, p := range procs {
			if marked[p.PID] {
				out = append(out, p.PID)
			}
		}
		return out
	}
	if hasFallback {
		return []int{fallback.PID}
	}
	return nil
}

// markCount 已标记进程数。
func (m Model) markCount() int { return len(m.marked) }

// targets 当前群发目标: 标记集合 ∩ 存活列表, 无标记回退选中。
func (m Model) targets() []int {
	return resolveTargets(m.marked, m.procs, m.selected(), len(m.filtered) > 0)
}

// batch 当前是否批量操作(有标记)。
func (m Model) batch() bool { return len(m.marked) > 0 }

// renicePrefill renice 弹窗预填值: 首个目标(标记优先, 回退选中)的当前 NI。
func (m Model) renicePrefill() int {
	ts := m.targets()
	if len(ts) == 0 {
		return 0
	}
	for _, p := range m.procs {
		if p.PID == ts[0] {
			return p.NI
		}
	}
	return 0
}

// targetLabel 弹窗/消息的目标表述: 批量 "N 个进程", 单个 "PID X"。
func (m Model) targetLabel(n int) string {
	if m.batch() {
		return fmt.Sprintf("%d 个进程", n)
	}
	return fmt.Sprintf("PID %d", n)
}
