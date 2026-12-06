// kit-proc 终端进程查看器入口。
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"kit-proc/internal/proc"
	"kit-proc/internal/ui"
)

func main() {
	// 真实系统采样数据源在 Task 7 接入, 本期固定 MockSource。
	m := ui.New(proc.NewMockSource())
	if _, err := tea.NewProgram(m).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "运行失败:", err)
		os.Exit(1)
	}
}
