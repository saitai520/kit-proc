#!/usr/bin/env bash
# kit-proc 从 /Applications 卸载并注销 LaunchServices。
# 用法: scripts/uninstall.sh [-y]   -y 跳过确认
set -euo pipefail

APP_NAME="kit-proc"
DEST="/Applications/$APP_NAME.app"

if [ ! -d "$DEST" ]; then
  echo "未安装: $DEST 不存在"
  exit 0
fi

if [ "${1:-}" != "-y" ]; then
  read -rp "卸载 $DEST? [y/N] " a
  [ "$a" = "y" ] || { echo "已取消"; exit 0; }
fi

echo "==> 停止运行中的实例"
pkill -x "$APP_NAME" 2>/dev/null || true

echo "==> 删除 $DEST"
/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister -u "$DEST" >/dev/null 2>&1 || true
rm -rf "$DEST"

echo "==> 已卸载"
