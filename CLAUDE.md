# kit-proc

用户进程管理桌面 GUI（Wails v2 + Vue3, `feat/wails-gui` 分支）。原型单文件 `index.html` 原封保留, 勿改动。

## 代码结构

- `main.go` / `app.go`: Wails 入口 + 后端绑定 (List/Ports/Stats/Signal/Renice/Detail, camelCase DTO)
- `internal/proc/`: 进程数据源 (Mock/PSSource), 前端数据契约的唯一来源, 带黄金测试
- `frontend/`: Vite + Vue3; 数据层走 window.go, 纯浏览器 dev 回退 `src/mock.js`; UI 记忆在 localStorage (`kit-proc-ui`)
- 开发: `wails dev` (KIT_PROC_MOCK=1 走 mock); 打包: `wails build` → `build/bin/kit-proc.app`

## Agent skills

### Issue tracker

本仓库的 issue 以本地 markdown 文件跟踪, 位于 `.scratch/<feature-slug>/`。See `docs/agents/issue-tracker.md`.

### Domain docs

single-context: 根目录 `GLOSSARY.md` + `docs/adr/`。See `docs/agents/domain.md`.
