# 04: 信号操作与 renice

**What to build:** 对选中进程 k 弹出确认对话框(可选 SIGTERM/SIGKILL/SIGHUP, SIGKILL 标记为危险), 确认后真实发送信号; SIGSTOP/SIGCONT 快捷键直接生效; renice 弹窗输入 -20..19 整数, 非法输入行内报错; 权限不足(EPERM)等失败以页脚消息明确呈现, 不静默。

**Blocked by:** 03.

**Status:** ready-for-agent

- [ ] 三种信号可发送且生效(进程状态随之变化或退出)
- [ ] SIGKILL 与 SIGTERM 视觉上可区分(危险标记)
- [ ] renice 校验非法输入并复用原值, 合法值生效
- [ ] EPERM 等系统错误以可读消息呈现
- [ ] 模态打开时键盘操作被限制在对话框内
