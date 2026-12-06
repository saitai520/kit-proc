# 16: 详情"日志"分页真实实现(原型第 5 分页, 收回舍弃决定)

原型行为: 详情面板第 5 个分页"日志", 显示该进程最近日志(时间戳 + [级别] + 内容)。原裁定"技术不可行"有误: macOS 有统一日志(log show --predicate processID==X), Linux 有 journalctl(_PID=)。本票真实实现。

**Blocked by:** None.

**Status:** ready-for-agent

- [ ] DetailKind 增加 Log; MockSource 返回确定性样例并可注入错误
- [ ] PSSource: macOS 用 `log show --style compact --last 2m --predicate "processID == <pid>"`(context 超时, 慢查询与其它深分页同路径懒加载+缓存); Linux 路径 journalctl `_PID=<pid> -n 50 --no-pager`(运行时探测可用性, 不可用给可读文案)
- [ ] 日志行解析为纯函数 + 真实输出 fixture 黄金测试(脱敏)
- [ ] 失败(无权限/无日志/超时)分页内可读文案, 非空白
- [ ] 原型第 5 分页顺序到位(概览/线程/fd/网络/日志), 键位提示同步
- [ ] 行为级测试: tab 到日志触发懒加载、缓存命中不重查、失败文案、fixture 解析
