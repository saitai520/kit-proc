package ui

import (
	"os"
	"testing"
)

// TestMain 将 New() 的状态文件重定向到临时目录, 隔离既有测试与真实用户配置。
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "kit-proc-ui-test")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	os.Setenv("KIT_PROC_STATE_FILE", dir+"/ui-state.json")
	os.Exit(m.Run())
}
