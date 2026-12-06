# 01: 项目骨架 + macOS 真实进程数据源 + 实时刷新

**What to build:** 在终端运行本程序, 即刻看到本机真实进程列表(PID/用户/状态/CPU%/内存/命令), 数据每 2 秒刷新, CPU 占用随实际采样变动; 按 q 退出。确立 Go 模块骨架与内部包分层(ui 样式包 / proc 数据源接口 / store), 数据源接口按可行性报告定型, 使 Linux 实现可后补。

**Blocked by:** None (can start immediately).

**Status:** ready-for-agent

- [ ] `go run` 启动后渲染本机真实进程表, 至少含 PID/用户/状态/CPU/内存/命令六列
- [ ] 列表每 2s 自动刷新, CPU% 为两次采样差分而非静态值
- [ ] 终端窗口尺寸变化时表格自适应且不panic
- [ ] q 或 Ctrl+C 干净退出
- [ ] 进程数据源隐藏在接口之后, mock 实现可用于测试
