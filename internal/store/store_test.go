package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "ui-state.json")
	in := UIState{View: 1, SortCol: 3, SortAsc: true, Query: "go", User: "root", State: "run", PID: 42}
	if err := Save(p, in); err != nil {
		t.Fatalf("Save: %v", err)
	}
	out, err := Load(p)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if out != in {
		t.Errorf("回环不等: got %+v want %+v", out, in)
	}
}

func TestSaveCreatesMissingDir(t *testing.T) {
	p := filepath.Join(t.TempDir(), "kit-proc", "ui-state.json")
	if err := Save(p, UIState{PID: -1}); err != nil {
		t.Fatalf("目录不存在时应自动创建: %v", err)
	}
}

func TestLoadMissingFileErrors(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "nope.json")); err == nil {
		t.Error("缺文件应报错(调用方静默回退默认)")
	}
}

func TestLoadCorruptJSONErrors(t *testing.T) {
	p := filepath.Join(t.TempDir(), "ui-state.json")
	if err := os.WriteFile(p, []byte("{broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(p); err == nil {
		t.Error("损坏 JSON 应报错")
	}
}

func TestPathUnderUserConfigDir(t *testing.T) {
	p, err := Path()
	if err != nil {
		t.Skipf("UserConfigDir 不可用: %v", err)
	}
	if !strings.HasSuffix(p, filepath.Join("kit-proc", "ui-state.json")) {
		t.Errorf("路径不合约定: %s", p)
	}
}
