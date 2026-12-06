# Wails v3 使用手册

> 基于 kit-proc 仓库 v2.17.1 → v3.0.0 的真实迁移整理。功能对照 + 本项目实证的踩坑与解法。
> 环境: macOS 26 (darwin/arm64), Go 1.27, CLI `~/go/bin/wails3` (不在 PATH, 自行 export)。

## 一、一句话总结

v3 把 v2 的"单一窗口 + 全局注入运行时"重构成"**应用对象 + 服务绑定 + 生成式前端 SDK + 任务化构建**"。概念上更像一个正经的桌面框架: 应用生命周期、多窗口、事件、权限、server 模式都是一等公民。

## 二、v2 → v3 核心对照

| 维度 | v2 | v3 |
|---|---|---|
| 入口 | `wails.Run(&options.App{...})` | `application.New(application.Options{...})` → `app.Window.NewWithOptions(...)` → `app.Run()` |
| 后端绑定 | `Bind: []interface{}{app}` | `Services: []application.Service{application.NewService(&app{})}` |
| 前端调用 | 运行时注入 `window.go.main.App.Xxx()` (无类型) | **生成绑定** `frontend/bindings/`, 强类型 JS/TS, `Call.ByID` |
| 前端运行时 | 全局注入 `window.runtime` | npm 包 `@wailsio/runtime` + vite 插件 `wails("./bindings")` |
| 事件 | `EventsEmit/On` 字符串无类型 | Go 侧 `app.Event.Emit`, `application.RegisterEvent[T]` 泛型注册生成类型化前端 API |
| 窗口 | 单窗口为主, `options.App` 里配 | 多窗口一等公民, `app.Window.NewWithOptions` 随时开 |
| 构建体系 | `wails.json` + `wails build/dev` | **Taskfile.yml** (go-task) + `build/config.yml`; `wails3 build` 出裸二进制, `wails3 task package` 才出 .app |
| 无 GUI 运行 | 无 | **server 模式**: `-tags server` 纯 HTTP 服务 UI, 浏览器直连绑定 (websocket) |
| 平台 | 桌面三平台 | 桌面 + **iOS/Android** (模板含对应脚手架) |
| 图标 | 一个 appicon.png | appicon.png (各平台位图) + **appicon.icon** (Icon Composer 源, macOS 26 生成 Assets.car) |
| 开发模式 | `wails dev` 起固定端口资产服务 | `wails3 dev -config build/config.yml` 编排: 构建 → 前端 devserver → 运行, 每轮自动重新生成绑定 |

### 前端调用示例 (v3)

```js
// 绑定由 `wails3 generate bindings` 生成, 导入即用
import * as bindings from '../bindings/kit-proc'
await bindings.App.List()   // 强类型, 参数/返回值与 Go 方法签名对应
```

### server 模式 (v3 新能力, v2 做不到)

```bash
wails3 task build:server DEV=true   # 产出 bin/<app>-server
./bin/kit-proc-server               # localhost:8080, 浏览器打开即得完整 UI + 真实绑定
```
无 GUI 依赖, 绑定经 websocket 往返。**这是浏览器里调试绑定的唯一正确路径**——裸 vite devserver 端口到不了 v3 桥接 (调用 404)。

## 三、解决的 v2 遗留问题

1. **绑定无类型**: v2 前端全靠 `window.go` 魔法全局, 字段名拼错运行时才炸 (本项目曾把 `cpuTime` 写成 `time` 导致 NaN 列)。v3 生成 TS 类型 + models, 改 Go 结构体后绑定即过期可见。
2. **无 GUI 无法调试**: v2 想用浏览器/自动化测试界面只能靠 hack。v3 server 模式让 Chrome DevTools MCP / E2E 直接驱动真实后端。
3. **构建黑盒**: v2 的 `wails build` 内部逻辑难定制; v3 全部摊平成 Taskfile 任务, 可拆可改可加步骤。
4. **单窗口假设**: v2 多窗口要绕; v3 窗口是运行时对象。
5. **开发循环割裂**: v2 改 Go 接口后前端绑定需手动同步意识; v3 每次 dev 自动 `generate bindings`。

## 四、踩坑实录 (本项目实证, 按杀伤力排序)

1. **模板静态 plist 四处残留** (致命, 折腾最久): `build/darwin/Info.plist` 里的 `CFBundleExecutable`/`CFBundleIdentifier`/`CFBundleName` 是模板硬编码 (`w3ref`/`com.example.w3ref`/`My Product`), `config.yml` 改了**不会**自动生效 (只在 `wails3 task common:update:build-assets` 时回写)。后果链: 可执行名不符 → macOS 判定 app 损坏 → Finder 显示禁止符号占位图标; 错误 bundle id 与图标缓存撞键 → 新 icns "不生效"。**迁移后必查 plist 四键**。
2. **图标尺寸**: macOS 26 给无 Assets.car 的旧式 icns 垫浅色底板并再缩一档, Big Sur 老网格的 100px 边距会显得空, 图标要画**近满幅** (~92% 填充)。
3. **`generate:icons` 双坑**: `-windowsfilename` 必须带 (不带反而报错, CLI 内部默认路径硬读), 且 `build/windows/` 目录必须存在。
4. **actool 依赖**: Assets.car 生成需要 Xcode 26+ 的 `/usr/bin/actool`, 只有 CLT 时 CLI **静默跳过**——留下的旧 Assets.car 会在 macOS 26 下压过新 icns, 必须删除过期 car + plist 里的 `CFBundleIconName`。
5. **`wails3 build` ≠ 打包**: 它只出裸二进制到 `bin/`; .app 要 `wails3 task package`。产物在 `bin/` (不是 v2 的 `build/bin/`)。
6. **模板脚手架干扰 go build**: `build/ios`、`build/android` 里的 Go 文件会让 `go build ./...` 报错; 不做移动端就删掉对应目录与 Taskfile includes。
7. **CLI 与库版本对齐**: `go get ...@latest` 会拉到比 CLI 新的库 (曾出现 3.1.0 库 + 3.0.0 CLI), 绑定生成器行为可能不一致, 显式 pin 同版本。
8. **前端 package.json**: v3 dev 流程要求 `build:dev` script 存在, 缺了 dev 起不来。
9. **Taskfile 变量**: `APP_NAME` 别照抄模板 (本项目曾遗留 `w3ref` 导致产物叫 w3ref-server)。
10. **dev 子进程残留**: `wails3 dev` 被杀后 vite 子进程可能存活占住端口, 下次启动报 port in use, `lsof -ti :9245 | xargs kill`。
11. **Taskfile.yml 需 `export PATH="$HOME/go/bin:$PATH"`**: task 内部调 `wails3` 子命令, PATH 不含会 exit 127。

## 五、迁移清单 (从 v2 项目出发)

1. `go get github.com/wailsapp/wails/v3@<版本与 CLI 一致>` + `go mod tidy`
2. 重写入口: `application.New` + Services + AssetFileServerFS(embed) + `app.Window.NewWithOptions`
3. `wails3 generate bindings` 生成前端绑定, 前端改 import 生成的模块, 删掉一切 `window.go` 引用
4. 前端接 `@wailsio/runtime` + vite 插件, package.json 补 `build:dev`
5. 用 `wails3 init -t <模板> -d /tmp/ref` 生成参考工程, 拷 `Taskfile.yml` + `build/`, 逐项改 APP_NAME / config.yml / plist 四键 / 裁掉不要的平台
6. `wails3 task package` 出 .app, `wails3 task build:server` 留一条浏览器调试路径
7. 真机验证图标: 重启 Dock/Finder + 清 `~/Library/Caches/com.apple.iconservices.store` 后再看

## 六、本项目常用命令

```bash
KIT_PROC_MOCK=1 wails3 dev        # mock 源开发
wails3 dev                        # 真实数据源
wails3 task package               # 打包 .app
./scripts/install.sh              # 装到 /Applications
wails3 task build:server DEV=true && ./bin/kit-proc-server   # 浏览器调试
```
