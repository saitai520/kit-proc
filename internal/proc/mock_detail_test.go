package proc

import (
	"errors"
	"strings"
	"testing"
)

// --- Task 9: MockSource.Detail 确定性文本 + 错误注入 ---

func TestMockDetailDeterministicPerKind(t *testing.T) {
	s := NewMockSource()
	for _, tc := range []struct {
		kind DetailKind
		want string
	}{
		{DetailThreads, "线程"},
		{DetailFds, "FD"},
		{DetailConns, "连接"},
	} {
		got, err := s.Detail(401, tc.kind)
		if err != nil {
			t.Fatalf("Detail(pid=401, %s) 意外错误: %v", tc.kind, err)
		}
		if !strings.Contains(got, tc.want) {
			t.Errorf("Detail(pid=401, %s) 应含 %q: %q", tc.kind, tc.want, got)
		}
		// 确定性: 两次调用结果一致
		again, _ := s.Detail(401, tc.kind)
		if got != again {
			t.Errorf("Detail 应确定性, 两次结果不一致: %q vs %q", got, again)
		}
	}
}

func TestMockDetailErrorInjection(t *testing.T) {
	s := NewMockSource()
	sentinel := errors.New("operation not permitted")
	s.SetError(401, sentinel)
	if _, err := s.Detail(401, DetailThreads); !errors.Is(err, sentinel) {
		t.Fatalf("注入错误后 Detail 应原样返回, 实得 %v", err)
	}
	s.SetError(401, nil)
	if _, err := s.Detail(401, DetailThreads); err != nil {
		t.Fatalf("清除错误后 Detail 应成功, 实得 %v", err)
	}
}

func TestMockDetailUnknownPidAndKind(t *testing.T) {
	s := NewMockSource()
	if _, err := s.Detail(99999, DetailFds); err == nil {
		t.Fatal("未知 pid 应返回错误")
	}
	if _, err := s.Detail(401, DetailKind("bogus")); err == nil {
		t.Fatal("未知类别应返回错误")
	}
}
