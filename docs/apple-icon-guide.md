# 苹果 App 图标规格与更换手册

> 以 kit-proc 仓库实测为准 (macOS 26 / Wails v3)。覆盖: 尺寸规格、本仓库的图标管线、更换步骤、缓存与坑。

## 一、尺寸规格

### macOS

图标源始终是 **1024×1024** 正方形 PNG, 系统自动派生全部尺寸 (icns 内含 16/32/64/128/256/512/1024 及其 @2x):

| 项目 | Big Sur 网格 (macOS 11–15) | macOS 26 (Liquid Glass) |
|---|---|---|
| 画布 | 1024×1024 | 1024×1024 |
| 图标主体 | 824×824, 圆角半径 ≈185, 四周留 100px 透明边距 | Icon Composer 分层源 (.icon), 系统合成 |
| 视觉比例 | 主体占画布 80% | 底板占满, 内容层留系统指定内边距 |

**macOS 26 关键行为**: 没有 Assets.car 的 app, 系统把 icns **垫上一层浅色底板并整体再缩小一档**合成显示。实测: 92% 填充仍漏底板缝, 最终采用**全出血** (1024 满幅, 边距归零, rx≈120 仅作无蒙版路径兜底), 圆角由系统 squircle 蒙版统一裁切——与微信等满幅图标一致。

圆角不要自己切——系统对所有图标统一套 squircle 蒙版, 透明角会被底板色填上。

### iOS (本项目暂未启用, 备查)

- iPhone: 180×180 (60pt@3x), App Store 1024×1024
- 不留透明边距, **满幅直角** (系统自己加圆角)——与 macOS 规格完全相反, 跨平台共用图标源时必须分开处理

### 透明度

macOS 图标**允许**透明 (边距区); iOS 不允许。

## 二、本仓库的图标管线

```
build/appicon.png                    1024×1024 位图源 (唯一真源)
build/appicon.icon/                  Icon Composer 工程目录 (icon.json + 矢量层)
  └─ Assets/wails_icon_vector.svg    矢量源, 与 png 保持同一设计
        │
        ▼  wails3 generate icons (在 build/ 目录下执行)
build/darwin/icons.icns              macOS 图标包 (无 actool 时的最终产物)
build/windows/icon.ico               Windows (必须生成, 目录须存在)
build/darwin/Assets.car              macOS 26 分层图标 (需 Xcode 26+ actool)
        │
        ▼  wails3 task package
bin/kit-proc.app/Contents/Resources/icons.icns
```

**参考规格**: 设计与 app 视觉 token 对齐——底色 `#0b0f14` (bg-0)、绿 `#4ade80` (accent)、琥珀 `#fbbf24` (warn)、槽位 `#1a2330` (line-soft)。

## 三、更换图标的完整步骤

1. **改设计**: 1024×1024 全出血 (无边距, rx≈120 兜底圆角), macOS 允许透明角但满幅无此需要
   - 工具提示: ImageMagick 的 SVG 渲染器不支持 `stroke`/`linecap`, 图形一律用 `rect`+`rx` 实心填充; 复杂图形用 Chrome 截图渲染 SVG 更保真
2. **替换源文件** (两处都要, 保持一致):
   ```bash
   cp new-icon.png build/appicon.png
   cp new-icon.svg build/appicon.icon/Assets/wails_icon_vector.svg
   ```
3. **重新生成** (注意: 必须在 `build/` 目录下执行, 路径都是相对它的):
   ```bash
   cd build && wails3 generate icons \
     -input appicon.png \
     -macfilename darwin/icons.icns \
     -windowsfilename windows/icon.ico \
     -iconcomposerinput appicon.icon -macassetdir darwin
   ```
4. **重打包**: `wails3 task package`
5. **刷新缓存** (macOS 图标缓存极顽固):
   ```bash
   killall Dock Finder
   rm -rf ~/Library/Caches/com.apple.iconservices.store
   /System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister -f bin/kit-proc.app
   ```
   或直接 `./scripts/install.sh` (已含构建、重装、注册、启动)。
6. **验证**: 从成品反向提取对比
   ```bash
   iconutil -c iconset bin/kit-proc.app/Contents/Resources/icons.icns -o /tmp/check.iconset
   ```

## 四、坑与前提 (本项目实证)

1. **`-windowsfilename` 必须带, 且 `build/windows/` 目录必须存在**: 去掉该参数 CLI 反而报错 (内部默认路径硬读); 目录被删会 `open ...: no such file or directory`。
2. **Assets.car 需要 Xcode 26+ 的 `/usr/bin/actool`**: 只有 Xcode CLT 时 wails3 **静默跳过** Assets.car 生成。此时若目录里留着旧的 Assets.car, macOS 26 下它会**压过新 icns** 显示旧图标——必须删掉过期 car, 并从 Info.plist 移除 `CFBundleIconName` 键。装了完整 Xcode 26 后想用分层图标, 再把 .icon 源做对重跑即可。
3. **图标"不生效"未必是图标问题**: macOS 按 **路径 + bundle id** 缓存图标。bundle id 变过、或 Info.plist 四键 (`CFBundleExecutable`/`CFBundleIdentifier`/`CFBundleName`/图标引用) 与实际不符时, 表现都是"图标没换/显示禁止符号"。先查 `codesign -dv` 与 `plutil -p .../Info.plist`, 再怪缓存。
4. **签名与图标联动的顺序**: 改图标 → 重打包 (package 任务内含重签名) → 清缓存。直接改已签名 bundle 内的文件会破坏 seal, 表现为禁止符号占位图。
5. **Finder 显示旧的但 icns 是新的**: 退掉运行中的实例等几秒再开; Launchpad 缓存滞后属正常。

## 五、一图速查

| 症状 | 根因 | 处理 |
|---|---|---|
| 禁止符号占位图标 | CFBundleExecutable 与二进制不符 / 签名 seal 破坏 | 对齐 plist 四键 → 重新 package |
| 图标还是旧的 | icns 没进包 / Assets.car 过期 / 图标缓存 | cmp 包内 icns → 删过期 car → 清缓存 |
| 图标显示发灰、偏小 | macOS 26 底板合成 + 旧网格边距过大 | 画布内容提到 ~92% 填充 |
| generate icons 报 open icon.ico | build/windows 目录缺失 / 参数不全 | 补目录, 带全三参 |
