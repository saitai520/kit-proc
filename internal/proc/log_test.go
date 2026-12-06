package proc

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// --- Ticket 16: 详情"日志"分页 (log show / journalctl 输出解析 + Mock 样例) ---

// TestParseLogGolden log show --style compact 输出黄金测试:
// 去除表头行, 保留带时间戳的数据行原样。
func TestParseLogGolden(t *testing.T) {
	out := readFixture(t, "log-show-fixture.txt")
	want := "" +
		"2026-12-06 08:00:01.123 If myserver[601:abc123] listening on *:3000\n" +
		"2026-12-06 08:00:02.456 Ef myserver[601:abc123] db connect failed: timeout\n" +
		"2026-12-06 08:00:03.789 Ff myserver[601:abc123] worker exited unexpectedly"
	if got := ParseLogOutput(out); got != want {
		t.Errorf("日志黄金不匹配:\n got: %q\nwant: %q", got, want)
	}
}

// TestParseLogEmpty 空结果(仅表头)应得空串, UI 层呈现"暂无数据"。
func TestParseLogEmpty(t *testing.T) {
	if got := ParseLogOutput("Timestamp               Ty Process[PID:TID]\n"); got != "" {
		t.Errorf("仅表头应得空串, 实得 %q", got)
	}
	if got := ParseLogOutput(""); got != "" {
		t.Errorf("空输出应得空串, 实得 %q", got)
	}
}

// TestParseLogCapsAt50 输出上限 50 行: 超过取尾部最近 50 行。
func TestParseLogCapsAt50(t *testing.T) {
	var b strings.Builder
	for i := 1; i <= 60; i++ {
		fmt.Fprintf(&b, "2026-12-06 08:%02d:00.000 If p[1:t] line %d\n", i, i)
	}
	got := strings.Split(ParseLogOutput(b.String()), "\n")
	if len(got) != 50 {
		t.Fatalf("应保留 50 行, 实得 %d", len(got))
	}
	if !strings.Contains(got[0], "line 11") || !strings.Contains(got[49], "line 60") {
		t.Errorf("应取尾部 50 行(line 11..60), 实得首尾: %q .. %q", got[0], got[49])
	}
}

// TestMockDetailLog Mock 日志样例: 7 行带时间戳与级别(info/warn/err 混合), 确定性。
func TestMockDetailLog(t *testing.T) {
	s := NewMockSource()
	got, err := s.Detail(601, DetailLog)
	if err != nil {
		t.Fatalf("Mock Detail Log 意外错误: %v", err)
	}
	lines := strings.Split(got, "\n")
	if len(lines) != 7 {
		t.Fatalf("日志样例应为 7 行, 实得 %d: %q", len(lines), got)
	}
	for i, l := range lines {
		if !strings.HasPrefix(l, "2026-") || !strings.Contains(l, "[") {
			t.Errorf("第 %d 行缺时间戳/级别标记: %q", i+1, l)
		}
	}
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, "[info]") || !strings.Contains(joined, "[warn]") || !strings.Contains(joined, "[err]") {
		t.Errorf("样例应混合 info/warn/err 级别: %q", joined)
	}
	again, _ := s.Detail(601, DetailLog)
	if got != again {
		t.Errorf("Mock 日志应确定性, 两次不一致")
	}
}

// TestMockDetailLogError 错误注入: SetError 后 Detail(Log) 原样返回错误。
func TestMockDetailLogError(t *testing.T) {
	s := NewMockSource()
	sentinel := errors.New("operation not permitted")
	s.SetError(601, sentinel)
	if _, err := s.Detail(601, DetailLog); !errors.Is(err, sentinel) {
		t.Fatalf("注入错误后 Detail(Log) 应原样返回, 实得 %v", err)
	}
	if _, err := s.Detail(99999, DetailLog); err == nil {
		t.Fatal("未知 pid 应返回错误")
	}
}
