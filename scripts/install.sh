#!/usr/bin/env bash
# kit-proc 一键构建并安装到 /Applications; 重复执行即覆盖更新。
# 用法: scripts/install.sh          构建并安装
#       SKIP_BUILD=1 scripts/install.sh   跳过构建, 直接安装 bin/ 里现有的包
set -euo pipefail
cd "$(dirname "$0")/.."

export PATH="$HOME/go/bin:$PATH"
APP_NAME="kit-proc"
DEST="/Applications/$APP_NAME.app"

if [ "${SKIP_BUILD:-0}" != "1" ]; then
  echo "==> 构建并打包"
  wails3 task package
fi

if [ ! -d "bin/$APP_NAME.app" ]; then
  echo "错误: bin/$APP_NAME.app 不存在, 先去掉 SKIP_BUILD 跑一次" >&2
  exit 1
fi

echo "==> 停止运行中的实例"
pkill -x "$APP_NAME" 2>/dev/null || true

echo "==> 安装到 $DEST"
rm -rf "$DEST"
# ditto 保留权限/元数据, 不破坏 ad-hoc 签名
ditto "bin/$APP_NAME.app" "$DEST"

echo "==> 注册到 LaunchServices"
/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister -f "$DEST" >/dev/null 2>&1 || true
touch "$DEST"

echo "==> 完成: $DEST"
open "$DEST"

rm -rf bin/$APP_NAME.app
