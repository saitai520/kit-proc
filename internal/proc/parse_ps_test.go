package proc

import (
	"errors"
	"strings"
	"testing"
)

// psFixture 真实 macOS `ps -axo pid=,user=,state=,ni=,pcpu=,pmem=,rss=,time=,ppid=,command=`
// 输出截图(采样自本机, 长命令行截断脱敏), 固化到测试文件做黄金测试。
// 覆盖: 多字符状态(Ss/Rs/SN/Ss+/R)、负 NI、命令含空格、僵尸、异常行。
const psFixture = `    1 root             Ss    0   0.1  0.1  19056  86:11.75     0 /sbin/launchd
  416 _windowserver    Rs    0   6.4  0.6 104784 564:00.16     1 /System/Library/PrivateFrameworks/SkyLight.framework/WindowServer -daemon
 1000 explore          SN   17   0.0  0.1  10128   0:26.29     1 mdbulkimport -s mdworker-bundle -c MDSImporterBundleFinder
94873 root             R     0   0.0  0.0   1712   0:00.00 94872 ps -axo pid=,user=,state=,ni=,pcpu=,pmem=,rss=,time=,ppid=,command=
86439 explore          Ss+   0   0.0  0.0   2176   0:00.05 86433 /bin/zsh -i
  601 explore          U?   -5   3.1  0.6   82000 145:12.00     1 mds_stores 与 中文 参数
 7331 root             Z     0   0.0  0.0     0   0:00.00     1 (zsh)
 7777
   good-but-next-line
  500 root             Ss    0   0.0  0.0   1232   0:16.30     1 /usr/sbin/syslogd`

func TestParsePsOutput(t *testing.T) {
	got, err := ParsePsOutput(strings.NewReader(psFixture))
	if err != nil {
		t.Fatalf("ParsePsOutput: %v", err)
	}
	if len(got) != 8 {
		t.Fatalf("期望 8 条有效进程(跳过 2 条异常行), 得 %d 条", len(got))
	}

	cases := []struct {
		pid     int
		ppid    int
		user    string
		state   State
		ni      int
		cpu     float64
		mem     float64
		resKB   uint64
		cpuSec  float64
		cmd     string
	}{
		{1, 0, "root", StateSleep, 0, 0.1, 0.1, 19056, 86*60 + 11.75, "/sbin/launchd"},
		{416, 1, "_windowserver", StateRun, 0, 6.4, 0.6, 104784, 564*60 + 0.16, "/System/Library/PrivateFrameworks/SkyLight.framework/WindowServer -daemon"},
		{1000, 1, "explore", StateSleep, 17, 0.0, 0.1, 10128, 26.29, "mdbulkimport -s mdworker-bundle -c MDSImporterBundleFinder"},
		{94873, 94872, "root", StateRun, 0, 0.0, 0.0, 1712, 0, "ps -axo pid=,user=,state=,ni=,pcpu=,pmem=,rss=,time=,ppid=,command="},
		{86439, 86433, "explore", StateSleep, 0, 0.0, 0.0, 2176, 0.05, "/bin/zsh -i"},
		{601, 1, "explore", StateWait, -5, 3.1, 0.6, 82000, 145*60 + 12, "mds_stores 与 中文 参数"},
		{7331, 1, "root", StateDead, 0, 0.0, 0.0, 0, 0, "(zsh)"},
	}
	for _, c := range cases {
		var p *Process
		for i := range got {
			if got[i].PID == c.pid {
				p = &got[i]
				break
			}
		}
		if p == nil {
			t.Fatalf("PID %d 未解析到", c.pid)
		}
		if p.PPID != c.ppid || p.User != c.user || p.State != c.state || p.NI != c.ni ||
			p.CPU != c.cpu || p.Mem != c.mem || p.Res != c.resKB*1024 || p.CPUTime != c.cpuSec || p.Cmd != c.cmd {
			t.Errorf("PID %d 解析错误:\n got %+v\nwant %+v (cmd=%q)", c.pid, *p, c, c.cmd)
		}
		if p.Port != 0 {
			t.Errorf("PID %d: 本票不查端口, Port 应为 0", c.pid)
		}
	}
}

func TestPSSourceListRunsPs(t *testing.T) {
	// 真实本机 ps: 应能列出数十条进程且无错误。
	s := NewPSSource()
	procs, err := s.List()
	if err != nil {
		t.Fatalf("PSSource.List: %v", err)
	}
	if len(procs) < 10 {
		t.Fatalf("本机进程应不少于 10 条, 得 %d", len(procs))
	}
	for _, p := range procs {
		if p.PID <= 0 || p.Cmd == "" || p.User == "" {
			t.Fatalf("解析出残缺进程: %+v", p)
		}
	}
}

func TestPSSourceListError(t *testing.T) {
	// ps 不存在/执行失败: 返回 error 而非 panic。
	s := PSSource{bin: "/nonexistent/ps-xyz"}
	_, err := s.List()
	if err == nil {
		t.Fatal("期望返回 error, 得 nil")
	}
	if !errors.Is(err, errPsFailed) {
		t.Fatalf("期望 errPsFailed, 得 %v", err)
	}
}
