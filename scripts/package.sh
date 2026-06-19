#!/usr/bin/env bash
# 打包日期修复器（macOS .app + zip / Windows NSIS 安装包）
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

APP_NAME="exif-changer"
APP_DISPLAY_NAME="日期修复器"
BIN_DIR="bin"

usage() {
  cat <<'EOF'
用法: scripts/package.sh [选项]

在当前平台打包发布产物：
  macOS   → bin/日期修复器.app（可选 zip）
  Windows → bin/exif-changer-<arch>-installer.exe（需 NSIS）

选项:
  -u, --universal   macOS 通用二进制（arm64 + amd64）
  -z, --zip         macOS 额外生成 bin/日期修复器.zip（默认开启）
      --no-zip      macOS 不生成 zip
  -f, --format FMT  Windows 打包格式：nsis（默认）或 msix
  -h, --help        显示此帮助

示例:
  ./scripts/package.sh
  ./scripts/package.sh --universal
  ./scripts/package.sh --format msix
EOF
}

run_task() {
  if command -v wails3 >/dev/null 2>&1; then
    wails3 task "$@"
  elif command -v task >/dev/null 2>&1; then
    task "$@"
  else
    echo "错误: 未找到 wails3 或 task，请先安装 Wails 3 CLI" >&2
    echo "  go install github.com/wailsapp/wails/v3/cmd/wails3@latest" >&2
    exit 1
  fi
}

detect_os() {
  case "$(uname -s)" in
    Darwin) echo "darwin" ;;
    MINGW*|MSYS*|CYGWIN*|Windows*) echo "windows" ;;
    *)
      echo "错误: 打包仅支持 macOS 与 Windows，当前系统: $(uname -s)" >&2
      exit 1
      ;;
  esac
}

UNIVERSAL=false
CREATE_ZIP=true
FORMAT="nsis"

while [[ $# -gt 0 ]]; do
  case "$1" in
    -u|--universal) UNIVERSAL=true; shift ;;
    -z|--zip) CREATE_ZIP=true; shift ;;
    --no-zip) CREATE_ZIP=false; shift ;;
    -f|--format)
      FORMAT="${2:-}"
      if [[ "$FORMAT" != "nsis" && "$FORMAT" != "msix" ]]; then
        echo "错误: --format 仅支持 nsis 或 msix" >&2
        exit 1
      fi
      shift 2
      ;;
    -h|--help) usage; exit 0 ;;
    *)
      echo "未知选项: $1" >&2
      usage >&2
      exit 1
      ;;
  esac
done

OS="$(detect_os)"

echo "==> 开始打包 ($OS)"

if [[ "$OS" == "darwin" ]]; then
  if $UNIVERSAL; then
    if $CREATE_ZIP; then
      run_task darwin:package:universal:zip
    else
      run_task darwin:package:universal
    fi
  elif $CREATE_ZIP; then
    run_task darwin:package:zip
  else
    run_task darwin:package
  fi

  echo
  echo "==> 打包完成"
  echo "    应用: $BIN_DIR/$APP_DISPLAY_NAME.app"
  if $CREATE_ZIP && [[ -f "$BIN_DIR/$APP_DISPLAY_NAME.zip" ]]; then
    echo "    压缩包: $BIN_DIR/$APP_DISPLAY_NAME.zip"
  fi
else
  if [[ "$FORMAT" == "msix" ]]; then
    run_task windows:package FORMAT=msix
    ARCH="$(uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/; s/arm64/arm64/')"
    OUT="$BIN_DIR/$APP_NAME-$ARCH.msix"
  else
    if ! command -v makensis >/dev/null 2>&1; then
      echo "错误: Windows NSIS 打包需要 makensis，请安装 NSIS 并加入 PATH" >&2
      echo "  https://nsis.sourceforge.io/Download" >&2
      exit 1
    fi
    run_task windows:package
    ARCH="$(uname -m | sed 's/x86_64/amd64/; s/aarch64/arm64/; s/arm64/arm64/')"
    OUT="$BIN_DIR/$APP_NAME-$ARCH-installer.exe"
  fi

  echo
  echo "==> 打包完成"
  if [[ -f "$OUT" ]]; then
    echo "    安装包: $OUT"
  else
    echo "    请查看 $BIN_DIR/ 目录下的安装包"
  fi
fi
