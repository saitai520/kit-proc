package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"kit-proc/internal/proc"
	"kit-proc/internal/store"
)

// treeStub 父子两进程, 供选中恢复/树视图测试。
type treeStub struct{ noopActions }

func (treeStub) List() ([]proc.Process, error) {
	return []proc.Process{
		{PID: 100, PPID: 1, User: "root", State: proc.StateRun, CPU: 2, Cmd: "parent"},
		{PID: 200, PPID: 100, User: "explore", State: proc.StateSleep, CPU: 1, Cmd: "child"},
	}, nil
}

// fastSave 缩短保存 debounce, 测试结束后还原。
func fastSave(t *testing.T) {
	t.Helper()
	old := saveDelay
	saveDelay = time.Millisecond
	t.Cleanup(func() { saveDelay = old })
}

// tickSave 处理一次保存命令(驱动 debounce 到期写入), 返回新模型。
func tickSave(t *testing.T, m tea.Model, cmd tea.Cmd) tea.Model {
	t.Helper()
	if cmd == nil {
		t.Fatal("状态变更应返回保存命令")
	}
	msg := cmd()
	if _, ok := msg.(saveTickMsg); !ok {
		t.Fatalf("期望 saveTickMsg, 得到 %T", msg)
	}
	next, _ := m.Update(msg)
	return next
}

func TestUpdatePersistsSortChange(t *testing.T) {
	fastSave(t)
	path := filepath.Join(t.TempDir(), "ui-state.json")
	m := newWithStore(procStub{}, path)
	m2, cmd := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	tickSave(t, m2, cmd)
	st, err := store.Load(path)
	if err != nil {
		t.Fatalf("排序变更后应已写入: %v", err)
	}
	if st.SortCol != 5 {
		t.Errorf("SortCol = %d, 期望 5", st.SortCol)
	}
}

func TestCursorMovePersistsSelection(t *testing.T) {
	fastSave(t)
	path := filepath.Join(t.TempDir(), "ui-state.json")
	m := newWithStore(treeStub{}, path)
	m2, cmd := m.Update(tea.KeyMsg{Type: tea.KeyDown})
	tickSave(t, m2, cmd)
	st, err := store.Load(path)
	if err != nil {
		t.Fatalf("选中变更后应已写入: %v", err)
	}
	if st.PID != 200 {
		t.Errorf("PID = %d, 期望选中 200", st.PID)
	}
}

func TestSearchKeystrokesDebouncePersist(t *testing.T) {
	fastSave(t)
	path := filepath.Join(t.TempDir(), "ui-state.json")
	m := newWithStore(procStub{}, path)
	m1, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m2, cmd2 := m1.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'g'}})
	// debounce 未到期前不落盘
	if _, err := store.Load(path); err == nil {
		t.Error("debounce 未到期不应已写入")
	}
	m3 := tickSave(t, m2, cmd2)
	if got := m3.(Model).opts.Query; got != "g" {
		t.Errorf("Query = %q, 期望 g", got)
	}
	st, err := store.Load(path)
	if err != nil {
		t.Fatalf("debounce 到期后应写入: %v", err)
	}
	if st.Query != "g" {
		t.Errorf("Query = %q, 期望 g", st.Query)
	}
}

func TestRestorePresentationState(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ui-state.json")
	in := store.UIState{View: 1, SortCol: 1, SortAsc: true, Query: "child", User: "explore", State: "sleep", PID: 200}
	if err := store.Save(path, in); err != nil {
		t.Fatal(err)
	}
	m := newWithStore(treeStub{}, path)
	if m.view != 1 {
		t.Errorf("view = %d, 期望树视图 1", m.view)
	}
	if m.cursor < 0 || m.cursor >= len(m.filtered) || m.filtered[m.cursor].PID != 200 {
		t.Errorf("选中未恢复到 pid 200, cursor=%d", m.cursor)
	}
	out := m.View()
	if !strings.Contains(out, "child▏") == false && !strings.Contains(out, "child") {
		t.Errorf("搜索词未回填: %q", out[:min(200, len(out))])
	}
	if !strings.Contains(out, "200 · explore") {
		t.Errorf("树视图未呈现选中进程: %q", out)
	}
}

func TestRestoreListArrowPresentation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ui-state.json")
	if err := store.Save(path, store.UIState{SortCol: 1, SortAsc: true, PID: -1}); err != nil {
		t.Fatal(err)
	}
	m := newWithStore(procStub{}, path)
	out := m.View()
	if !strings.Contains(out, "用户↑") {
		t.Errorf("排序箭头未恢复(用户升序): %q", out)
	}
}

func TestInvalidValuesFallBackSilently(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ui-state.json")
	if err := store.Save(path, store.UIState{View: 9, SortCol: 99, State: "bogus", PID: -7}); err != nil {
		t.Fatal(err)
	}
	m := newWithStore(procStub{}, path)
	if m.view != 0 {
		t.Errorf("非法视图应回退列表, got %d", m.view)
	}
	if m.opts.SortCol != 4 {
		t.Errorf("非法排序列应回退默认 CPU, got %d", m.opts.SortCol)
	}
	if m.opts.State != "" {
		t.Errorf("非法状态应回退全部, got %q", m.opts.State)
	}
	if !strings.Contains(m.View(), "CPU↓") {
		t.Error("回退后应呈现默认 CPU 降序箭头")
	}
}

func TestCorruptFileFallsBackAndStillWorks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ui-state.json")
	if err := os.WriteFile(path, []byte("{broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := newWithStore(procStub{}, path)
	if m.view != 0 || m.opts.SortCol != 4 {
		t.Errorf("损坏文件应整体回退默认: view=%d sort=%d", m.view, m.opts.SortCol)
	}
	if out := m.View(); !strings.Contains(out, "iTerm2") {
		t.Error("损坏文件不应影响正常渲染")
	}
}

func TestClearFilterClearsPersistedMemory(t *testing.T) {
	fastSave(t)
	path := filepath.Join(t.TempDir(), "ui-state.json")
	in := store.UIState{Query: "go", User: "root", State: "run", PID: -1}
	if err := store.Save(path, in); err != nil {
		t.Fatal(err)
	}
	m := newWithStore(procStub{}, path)
	m2, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	tickSave(t, m2, cmd)
	st, err := store.Load(path)
	if err != nil {
		t.Fatalf("x 清除后应同步写盘: %v", err)
	}
	if st.Query != "" || st.User != "" || st.State != "" {
		t.Errorf("清除过滤后记忆应清空, got %+v", st)
	}
}

func TestStorageUnavailableDegradesSilently(t *testing.T) {
	fastSave(t)
	// 以一个普通文件当作父目录 → 写入必失败
	dir := t.TempDir()
	blocker := filepath.Join(dir, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(blocker, "ui-state.json")
	m := newWithStore(procStub{}, path)
	m2, cmd := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m3 := tickSave(t, m2, cmd) // 不应 panic
	if out := m3.(Model).View(); !strings.Contains(out, "iTerm2") {
		t.Error("存储不可用不应影响正常渲染")
	}
}
