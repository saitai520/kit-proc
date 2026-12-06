// kit-proc 终端进程查看器入口。
package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"kit-proc/internal/proc"
	"kit-proc/internal/ui"
)

func main() {
	mock := flag.Bool("mock", false, "使用模拟数据源(测试/演示用)")
	flag.Parse()

	var source proc.Source = proc.NewPSSource()
	if *mock {
		source = proc.NewMockSource()
	}
	m := ui.New(source)
	if _, err := tea.NewProgram(m).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "运行失败:", err)
		os.Exit(1)
	}
}
