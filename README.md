# kit-proc

用户进程管理桌面 GUI（macOS）。Go (Wails v3) 后端 + Vue3 前端, 支持进程列表/树视图、详情五分页（概览/线程/文件描述符/网络/日志）、信号控制与优先级调整。

![界面预览](imgs/image.png)

## 环境要求

- Go 1.26+、Node/npm、Wails CLI v3（`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`, 安装在 `~/go/bin`）
- 仅支持 macOS（数据源为 ps/lsof/sysctl/log show）

## 安装 / 更新 / 卸载

```bash
./scripts/install.sh              # 构建 + 安装到 /Applications + 启动
SKIP_BUILD=1 ./scripts/install.sh # 跳过构建, 直接安装 bin/ 里现成的包
./scripts/uninstall.sh            # 卸载（-y 跳过确认）
```

重复执行 `install.sh` 即覆盖更新（bundle id 不变, 设置不丢）; 安装完成后 `bin/` 下的产物会被自动清理。

## 使用

- 搜索框支持 PID / 用户 / 命令 / 端口; 点表头排序, 点行选中
- 状态 chip / 用户下拉过滤; `1`/`2` 切换列表与树视图; 头部按钮切换明暗主题（默认跟随系统, 记忆在本地）
- 详情面板：选中行后点开, 五个分页均为实时查询
- 操作：详情面板按钮或键盘 `K` 终止 / `P` 暂停 / `R` 恢复 / `N` 调整优先级（详见应用内 `?` 帮助）
- 非 root 下部分进程的文件描述符/信号可能因权限不足失败, 错误会以 toast 提示; 降 nice（提优先级）同样需要 root

## 开发调试

```bash
wails3 dev                 # 真实数据源开发（热更新, 窗口模式）
KIT_PROC_MOCK=1 wails3 dev # 36 个模拟进程, 无需权限
wails3 task build:server   # server 模式: 纯 HTTP 服务 UI（浏览器打开 localhost:8080, 可用 Chrome 调试绑定）
go build -tags mcp -o bin/kit-proc-mcp . && KIT_PROC_MOCK=1 WAILS_MCP_PORT=9099 ./bin/kit-proc-mcp
./scripts/e2e-mcp.sh       # E2E: 经 wails3 运行时 MCP 驱动真实 webview（需先跑上面两条）
```

纯浏览器打开 vite 端口（9245）时后端桥接不可达, 前端自动回退内置 mock 数据。

## 代码结构

- `main.go` / `app.go`: Wails v3 入口与六个绑定（List/Ports/Stats/Signal/Renice/Detail）
- `internal/proc/`: 进程数据源（Mock/PSSource）, 唯一数据契约来源, 带黄金测试
- `frontend/`: Vite + Vue3; 生成绑定在 `frontend/bindings/`（勿手改）, UI 记忆存 localStorage
- `index.html`: 最初的单文件原型, 原封保留, 勿改动
- `scripts/`: 安装/卸载脚本
