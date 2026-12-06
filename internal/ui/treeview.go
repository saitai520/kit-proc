// treeview.go 树视图: 纯函数 BuildTree 构建可见行序列 + Model 渲染分支。
package ui

import (
	"fmt"
	"slices"
	"strings"

	"kit-proc/internal/proc"
)

// TreeRow 树视图的一个可见行: 进程 + 树前缀(├─/└─ 与缩进) + 深度。
type TreeRow struct {
	Proc   proc.Process
	Prefix string // 根为 ""; 其余如 "├─ " / "   └─ "
	Depth  int
}

// BuildTree 纯函数: 输入(过滤后)进程集合, 输出 DFS 展开的可见行序列, 不修改输入。
// 规则: ppid 指向集合内进程则挂靠为其子; 父缺失或自身在环中则上浮为根;
// 子按 PID 升序, 根保持输入(过滤后)顺序。seen 集合严格防死循环。
func BuildTree(procs []proc.Process) []TreeRow {
	idx := make(map[int]int, len(procs))
	for i, p := range procs {
		idx[p.PID] = i
	}
	// 环检测: 沿 ppid 上溯, 路径中出现重复节点 → 从重复点起的整段均为环成员, 上浮为根
	inCycle := map[int]bool{}
	for _, p := range procs {
		path := []int{p.PID}
		pos := map[int]int{p.PID: 0}
		cur := p
		for {
			j, ok := idx[cur.PPID]
			if !ok {
				break
			}
			next := procs[j].PID
			if start, looped := pos[next]; looped {
				for _, member := range path[start:] {
					inCycle[member] = true
				}
				break
			}
			pos[next] = len(path)
			path = append(path, next)
			cur = procs[j]
		}
	}
	// 挂靠: 环成员与父缺失者上浮为根
	children := map[int][]int{}
	var roots []int
	for i, p := range procs {
		if _, ok := idx[p.PPID]; ok && !inCycle[p.PID] {
			children[p.PPID] = append(children[p.PPID], i)
		} else {
			roots = append(roots, i)
		}
	}
	for _, kids := range children {
		slices.SortStableFunc(kids, func(a, b int) int { return procs[a].PID - procs[b].PID })
	}
	rows := make([]TreeRow, 0, len(procs))
	// base: 祖先延续缩进; prefix: 本行完整前缀
	var walk func(i int, base, prefix string, depth int)
	walk = func(i int, base, prefix string, depth int) {
		rows = append(rows, TreeRow{Proc: procs[i], Prefix: prefix, Depth: depth})
		kids := children[procs[i].PID]
		for j, ci := range kids {
			conn, cont := "├─ ", "│  "
			if j == len(kids)-1 {
				conn, cont = "└─ ", "   "
			}
			walk(ci, base+cont, base+conn, depth+1)
		}
	}
	for _, r := range roots {
		walk(r, "", "", 0)
	}
	return rows
}

// treeRows 当前过滤集合对应的树可见行。
func (m Model) treeRows() []TreeRow { return BuildTree(m.filtered) }

// renderTree 树视图: 搜索行 + 统计条 + 树行(视窗裁剪, 光标行高亮) + 页脚两行。
func (m Model) renderTree() string {
	rows := m.treeRows()
	statsLines := 0
	if m.statsOK {
		statsLines = 1
	}
	var b strings.Builder
	b.WriteString(m.searchLine())
	b.WriteString("\n")
	if sl := m.statsLine(); sl != "" {
		b.WriteString(sl)
		b.WriteString("\n")
	}
	if len(rows) == 0 {
		b.WriteString("无匹配进程 · 按 x 清除全部过滤")
		b.WriteString("\n")
		b.WriteString(m.footerLines())
		return b.String()
	}
	maxRows := m.height - 2 - statsLines
	if maxRows < 1 {
		maxRows = 1
	}
	start := 0
	if len(rows) > maxRows {
		if m.cursor >= maxRows {
			start = m.cursor - maxRows + 1
		}
		rows = rows[start : start+maxRows]
	}
	for i, r := range rows {
		meta := fmt.Sprintf("%d · %s · %.1f%% · %s",
			r.Proc.PID, r.Proc.User, r.Proc.CPU, stateText(r.Proc.State))
		if ps := m.portList(r.Proc.PID, r.Proc.Port); len(ps) > 0 { // Ticket 12: 元信息尾部接全部监听端口, 与列表/详情共用 FormatPorts
			meta += " · " + FormatPorts(ps)
		}
		line := r.Prefix + r.Proc.Cmd + " · " + meta
		if m.width > 0 {
			line = Truncate(line, m.width)
		}
		// Ticket 13: 元信息尾部内联标记标识(截断后追加保证始终可见), 与列表同文案同 accent 色
		if m.marked[r.Proc.PID] {
			line += accentStyle.Render(" [已标记]")
		}
		style := rowStyle
		if start+i == m.cursor {
			style = cursorStyle
		}
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(style.Render(line))
	}
	b.WriteString("\n")
	b.WriteString(m.footerLines())
	return b.String()
}
