package ui

import (
	"strconv"
	"strings"
)

// FormatPorts 多端口共享格式化: ":3000,:3001" 逗号连接, 无端口 "-"。
// 列表端口列/详情"监听端口"/树视图元信息三方共用, 保证渲染一致。
func FormatPorts(ports []int) string {
	if len(ports) == 0 {
		return "-"
	}
	parts := make([]string, len(ports))
	for i, p := range ports {
		parts[i] = ":" + strconv.Itoa(p)
	}
	return strings.Join(parts, ",")
}

// portList 进程的端口集合: 端口快照优先; 未回填退化为首端口(与旧行为兼容)。
func (m Model) portList(pid int, first int) []int {
	if ps := m.ports[pid]; len(ps) > 0 {
		return ps
	}
	if first > 0 {
		return []int{first}
	}
	return nil
}
