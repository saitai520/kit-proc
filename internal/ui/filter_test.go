package ui

import (
	"reflect"
	"testing"

	"kit-proc/internal/proc"
)

var filterFixture = []proc.Process{
	{PID: 100, User: "root", State: proc.StateSleep, CPU: 0.5, Mem: 1.0, Port: 80, Cmd: "nginx: worker"},
	{PID: 2, User: "alice", State: proc.StateRun, CPU: 9.9, Mem: 2.0, Cmd: "bash"},
	{PID: 300, User: "bob", State: proc.StateRun, CPU: 1.2, Mem: 3.0, Port: 8080, Cmd: "/usr/bin/python3"},
	{PID: 4, User: "alice", State: proc.StateDead, CPU: 0.0, Mem: 0.0, Cmd: "cron"},
}

func pids(ps []proc.Process) []int {
	out := make([]int, len(ps))
	for i, p := range ps {
		out[i] = p.PID
	}
	return out
}

func TestFilterSortQueryMatchesPIDUserCmd(t *testing.T) {
	cases := []struct {
		query string
		want  []int
	}{
		{"100", []int{100}},         // PID 子串
		{"300", []int{300}},         // PID 不同于其他字段
		{"ali", []int{4, 2}},        // 用户子串
		{"ALI", []int{4, 2}},        // 大小写不敏感
		{"pyth", []int{300}},        // 命令子串
		{"NGIN", []int{100}},        // 命令大小写不敏感
		{"", []int{300, 100, 4, 2}}, // 空查询不过滤, SortCol=0+零值方向=PID 降序
	}
	for _, c := range cases {
		got := FilterSort(filterFixture, ViewOptions{Query: c.query, SortCol: 0})
		if !reflect.DeepEqual(pids(got), c.want) {
			t.Errorf("query=%q 期望 %v, 实得 %v", c.query, c.want, pids(got))
		}
	}
}

func TestFilterSortQueryMatchesPort(t *testing.T) {
	cases := []struct {
		query string
		want  []int
	}{
		{"5432", []int{}},           // 无此端口: 不误匹配
		{":80", []int{300, 100}},    // 带冒号端口前缀; 8080 含 ":80" 子串
		{"80", []int{300, 100}},     // 裸端口号子串(8080 同命中)
		{"808", []int{300}},         // 端口子串 8080
		{"0", []int{300, 100}}, // Port=0 的进程不得因数字 0 经端口误匹配(仅 PID 命中)
	}
	for _, c := range cases {
		got := FilterSort(filterFixture, ViewOptions{Query: c.query, SortCol: 0})
		if !reflect.DeepEqual(pids(got), c.want) {
			t.Errorf("query=%q 期望 %v, 实得 %v", c.query, c.want, pids(got))
		}
	}
}

func TestFilterSortUserAndStateStack(t *testing.T) {
	got := FilterSort(filterFixture, ViewOptions{User: "alice", SortCol: 0})
	if !reflect.DeepEqual(pids(got), []int{4, 2}) {
		t.Errorf("用户过滤期望 [4 2], 实得 %v", pids(got))
	}
	got = FilterSort(filterFixture, ViewOptions{User: "alice", State: proc.StateRun, SortCol: 0})
	if !reflect.DeepEqual(pids(got), []int{2}) {
		t.Errorf("用户+状态叠加期望 [2], 实得 %v", pids(got))
	}
}

func TestFilterSortColumnDirectionFlips(t *testing.T) {
	asc := FilterSort(filterFixture, ViewOptions{SortCol: 4, SortAsc: true})
	if !reflect.DeepEqual(pids(asc), []int{4, 100, 300, 2}) {
		t.Errorf("CPU 升序期望 [4 100 300 2], 实得 %v", pids(asc))
	}
	desc := FilterSort(filterFixture, ViewOptions{SortCol: 4, SortAsc: false})
	if !reflect.DeepEqual(pids(desc), []int{2, 300, 100, 4}) {
		t.Errorf("CPU 降序期望 [2 300 100 4], 实得 %v", pids(desc))
	}
	pidDesc := FilterSort(filterFixture, ViewOptions{SortCol: 0, SortAsc: false})
	if !reflect.DeepEqual(pids(pidDesc), []int{300, 100, 4, 2}) {
		t.Errorf("PID 降序期望 [300 100 4 2], 实得 %v", pids(pidDesc))
	}
	cmdAsc := FilterSort(filterFixture, ViewOptions{SortCol: 9, SortAsc: true})
	// "/"(0x2F) 先于字母: python3 → bash → cron → nginx
	if !reflect.DeepEqual(pids(cmdAsc), []int{300, 2, 4, 100}) {
		t.Errorf("命令升序期望 [300 2 4 100], 实得 %v", pids(cmdAsc))
	}
}

func TestFilterSortPortEmptyAlwaysLast(t *testing.T) {
	asc := FilterSort(filterFixture, ViewOptions{SortCol: 6, SortAsc: true})
	if !reflect.DeepEqual(pids(asc), []int{100, 300, 2, 4}) {
		t.Errorf("端口升序空值应排末尾, 实得 %v", pids(asc))
	}
	desc := FilterSort(filterFixture, ViewOptions{SortCol: 6, SortAsc: false})
	if !reflect.DeepEqual(pids(desc), []int{300, 100, 2, 4}) {
		t.Errorf("端口降序空值仍应排末尾, 实得 %v", pids(desc))
	}
}

func TestFilterSortCombinedDoesNotMutateInput(t *testing.T) {
	in := append([]proc.Process(nil), filterFixture...)
	got := FilterSort(filterFixture, ViewOptions{Query: "alice", User: "alice", State: proc.StateRun, SortCol: 5, SortAsc: false})
	if len(got) != 1 || got[0].PID != 2 {
		t.Errorf("组合过滤期望仅 PID 2, 实得 %v", pids(got))
	}
	if !reflect.DeepEqual(filterFixture, in) {
		t.Errorf("FilterSort 不得修改输入切片")
	}
}
