package proc

import (
	"os"
	"testing"
)

// --- Task 9: 接缝 4 fixture 黄金测试 (lsof / ps -M 输出解析纯函数) ---

func readFixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatalf("读 fixture 失败: %v", err)
	}
	return string(b)
}

// TestParseLsofGolden lsof 输出解析黄金测试: fd 与网络连接分离且格式确定。
func TestParseLsofGolden(t *testing.T) {
	out := readFixture(t, "lsof-fixture.txt")
	fds, conns := ParseLsofOutput(out)

	wantFds := "" +
		"cwd  DIR   /Users/explore\n" +
		"txt  REG   /usr/local/bin/node\n" +
		"0u   CHR   /dev/ttys004\n" +
		"17w  PIPE  0xe70bc5e96c2b4a49"
	if fds != wantFds {
		t.Errorf("fd 黄金不匹配:\n got: %q\nwant: %q", fds, wantFds)
	}

	wantConns := "" +
		"4u   IPv6  *:3000 (LISTEN)\n" +
		"13u  IPv4  127.0.0.1:3000->127.0.0.1:52134 (ESTABLISHED)"
	if conns != wantConns {
		t.Errorf("连接黄金不匹配:\n got: %q\nwant: %q", conns, wantConns)
	}
}

// TestParseLsofEmpty 空输出(无 fd 进程)应得空串而非表头残留。
func TestParseLsofEmpty(t *testing.T) {
	fds, conns := ParseLsofOutput("")
	if fds != "" || conns != "" {
		t.Errorf("空输出应得空串, 实得 fds=%q conns=%q", fds, conns)
	}
}

// TestParsePsThreadsGolden ps -M 线程输出黄金测试: 保留行序, 去空行。
func TestParsePsThreadsGolden(t *testing.T) {
	out := readFixture(t, "ps-m-fixture.txt")
	want := "" +
		"USER     PID  PPID  %CPU PRI NI   VSZ   RSS WCHAN  TTY  STIME  PIDS UTIME\n" +
		"explore  601   401  12.6  31  5  4021  5000 -      s004  08:30   120   45\n" +
		"explore  601   401   0.0  31  5  4021  5000 -      s004  08:30    88   12\n" +
		"explore  601   401   0.0  31  5  4021  5000 -      s004  08:30     3    1"
	if got := ParsePsThreads(out); got != want {
		t.Errorf("线程黄金不匹配:\n got: %q\nwant: %q", got, want)
	}
}
