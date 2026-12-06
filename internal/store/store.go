// Package store UI 选择记忆持久化: 单个 JSON 状态文件的读写。
// 仅负责字节进出, 逐项校验与应用归 ui 层; 存储不可用由调用方静默降级。
package store

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// UIState 持久化的六类 UI 状态(PID 为选中进程, -1 = 无选中)。
type UIState struct {
	View    int    // 0=列表 1=树
	SortCol int    // 列序同 ui 表头
	SortAsc bool   // true 升序
	Query   string // 搜索词
	User    string // 用户过滤, 空 = 全部
	State   string // 状态过滤(五枚举), 空 = 全部
	PID     int    // 选中进程, -1 = 无
}

// Path 状态文件路径: os.UserConfigDir()/kit-proc/ui-state.json;
// 环境变量 KIT_PROC_STATE_FILE 可重定向(测试隔离用)。
func Path() (string, error) {
	if p := os.Getenv("KIT_PROC_STATE_FILE"); p != "" {
		return p, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "kit-proc", "ui-state.json"), nil
}

// Save 原子性不作要求的小文件直写; 父目录不存在则创建。
func Save(path string, state UIState) error {
	b, err := json.Marshal(state)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

// Load 读取状态文件; 缺失或损坏 JSON 均返回错误(调用方整体回退默认)。
func Load(path string) (UIState, error) {
	var s UIState
	b, err := os.ReadFile(path)
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return s, err
	}
	return s, nil
}
