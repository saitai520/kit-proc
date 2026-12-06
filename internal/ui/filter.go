package ui

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"kit-proc/internal/proc"
)

// ViewOptions 一组视图过滤/排序选项。零值 = 无过滤 + PID 升序(实际默认排序由 Model 设为 CPU 降序)。
type ViewOptions struct {
	Query   string     // 主搜索子串, 匹配 PID/用户/命令 (端口匹配属 Task 10)
	User    string     // 精确匹配, 空 = 全部用户
	State   proc.State // 精确匹配, 空 = 全部状态
	SortCol int        // 0..9, 列序同 FormatCell
	SortAsc bool       // true 升序; 端口空值不受方向影响恒排末尾
}

// FilterSort 过滤+排序合一纯函数, 不修改输入切片; 排序稳定。
func FilterSort(procs []proc.Process, o ViewOptions) []proc.Process {
	q := strings.ToLower(o.Query)
	out := make([]proc.Process, 0, len(procs))
	for _, p := range procs {
		if o.User != "" && p.User != o.User {
			continue
		}
		if o.State != "" && p.State != o.State {
			continue
		}
		if q != "" &&
			!strings.Contains(strconv.Itoa(p.PID), q) &&
			!strings.Contains(strings.ToLower(p.User), q) &&
			!strings.Contains(strings.ToLower(p.Cmd), q) &&
			// Task 10: 端口子串匹配(":5432"/"5432" 均命中); 无端口(0)不参与
			(p.Port == 0 || !strings.Contains(":"+strconv.Itoa(p.Port), q)) {
			continue
		}
		out = append(out, p)
	}
	slices.SortStableFunc(out, func(a, b proc.Process) int {
		if o.SortCol == 6 { // 端口: 空值恒排末尾, 与方向无关
			switch {
			case a.Port == 0 && b.Port == 0:
				return 0
			case a.Port == 0:
				return 1
			case b.Port == 0:
				return -1
			}
		}
		c := compareCell(a, b, o.SortCol)
		if !o.SortAsc {
			c = -c
		}
		return c
	})
	return out
}

func compareCell(a, b proc.Process, col int) int {
	switch col {
	case 0:
		return cmp.Compare(a.PID, b.PID)
	case 1:
		return cmp.Compare(a.User, b.User)
	case 2:
		return cmp.Compare(string(a.State), string(b.State))
	case 3:
		return cmp.Compare(a.NI, b.NI)
	case 4:
		return cmp.Compare(a.CPU, b.CPU)
	case 5:
		return cmp.Compare(a.Mem, b.Mem)
	case 6:
		return cmp.Compare(a.Port, b.Port)
	case 7:
		return cmp.Compare(a.Res, b.Res)
	case 8:
		return cmp.Compare(a.CPUTime, b.CPUTime)
	default:
		return cmp.Compare(a.Cmd, b.Cmd)
	}
}
