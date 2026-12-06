// ports.go Task 10: 监听端口采集 (`lsof -nP -iTCP -sTCP:LISTEN +c0`)。
// 输出解析为纯函数 ParseLsofPorts, 便于 fixture 黄金测试; 采集层薄封装。
package proc

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// Ports 全量监听端口快照: pid → 监听端口列表(按 lsof 输出序)。
// 慢源, 由 UI 降频(10s)异步调用, 失败时 UI 静默保留上次结果。
func (s PSSource) Ports() (map[int][]int, error) {
	out, err := exec.Command("lsof", "-nP", "-iTCP", "-sTCP:LISTEN", "+c0").Output()
	if err != nil {
		// shortcut: 未透传 exec.ExitError 细节, 失败场景 UI 只需静默降级
		return nil, fmt.Errorf("lsof 端口采集失败: %v", err)
	}
	return ParseLsofPorts(string(out)), nil
}

// ParseLsofPorts 解析 lsof LISTEN 输出为 pid → 端口列表。
// 仅计入末列 "(LISTEN)" 行; 表头/异常行跳过, 不 panic。
func ParseLsofPorts(out string) map[int][]int {
	ports := map[int][]int{}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		// 数据行形如: COMMAND PID USER FD TYPE DEVICE SIZE/OFF NODE ADDR (LISTEN)
		if len(f) < 9 || f[len(f)-1] != "(LISTEN)" || f[3] == "FD" {
			continue
		}
		pid, err := strconv.Atoi(f[1])
		if err != nil {
			continue
		}
		addr := f[len(f)-2]
		i := strings.LastIndexByte(addr, ':')
		if i < 0 {
			continue
		}
		port, err := strconv.Atoi(addr[i+1:])
		if err != nil {
			continue
		}
		ports[pid] = append(ports[pid], port)
	}
	return ports
}
