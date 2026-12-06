package proc

import (
	"reflect"
	"testing"
)

// --- Task 10: 接缝 4 fixture 黄金测试 (`lsof -nP -iTCP -sTCP:LISTEN +c0` 端口解析纯函数) ---

// TestParseLsofPortsGolden 端口解析黄金测试: 仅计 LISTEN 行, 同 pid 多端口按输出序聚合。
func TestParseLsofPortsGolden(t *testing.T) {
	out := readFixture(t, "lsof-ports-fixture.txt")
	got := ParseLsofPorts(out)
	want := map[int][]int{
		1:   {22},
		601: {3000, 9229},
		520: {5432},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("端口映射不匹配:\n got: %v\nwant: %v", got, want)
	}
}

// TestParseLsofPortsEmpty 空输出(无监听)应得空 map 而非 nil 歧义。
func TestParseLsofPortsEmpty(t *testing.T) {
	got := ParseLsofPorts("")
	if got == nil || len(got) != 0 {
		t.Errorf("空输出应得空 map, 实得 %v", got)
	}
}

// TestParseLsofPortsIgnoresNonListen 非 LISTEN 行(ESTABLISHED 等)不得计入。
func TestParseLsofPortsIgnoresNonListen(t *testing.T) {
	out := "COMMAND PID USER   FD   TYPE DEVICE SIZE/OFF NODE NAME\n" +
		"node    601 explore 13u IPv4 0x1     0t0     TCP 127.0.0.1:3000->127.0.0.1:52134 (ESTABLISHED)\n" +
		"node    601 explore  4u IPv6 0x2     0t0     TCP *:3000 (LISTEN)\n"
	got := ParseLsofPorts(out)
	if !reflect.DeepEqual(got, map[int][]int{601: {3000}}) {
		t.Errorf("非 LISTEN 行应被忽略, 实得 %v", got)
	}
}

// TestMockSourcePorts 模拟源端口映射与 mockProcs 的 Port 字段一致。
func TestMockSourcePorts(t *testing.T) {
	ports, err := NewMockSource().Ports()
	if err != nil {
		t.Fatalf("mock Ports 不应报错: %v", err)
	}
	if !reflect.DeepEqual(ports, map[int][]int{
		512: {80}, 513: {80}, 520: {5432}, 521: {5432}, 522: {5432},
		530: {6379}, 541: {3306}, 601: {3000}, 615: {5173}, 622: {8100},
		802: {53}, 901: {22}, 1044: {18080},
	}) {
		t.Errorf("mock 端口映射不符: %v", ports)
	}
}
