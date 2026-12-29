#!/usr/bin/env bash
# scripts/build-windows.sh — 从 WSL（或任意 Linux）交叉编译 Windows 可执行文件与
# NSIS 安装包：build/windows-amd64/Todo.exe 与 todo-setup-<version>-amd64.exe。
#
# 用 mygo.json 与 `go tool mygo`（go.mod 里的 tool 依赖，版本已锁定）构建。mygo 在
# Windows 之外需要 PATH 里有 makensis 才会打安装包；没有的话脚本从 Debian 软件源
# 下载 NSIS 的两个 .deb（固定 URL，sha256 校验），用 ar/tar 解到 .tools/nsis/
# （已加入 .gitignore，不要提交），再导出 NSISDIR 与 PATH。系统已装 nsis
# （Arch：`pacman -S nsis`）时直接用，不下载。
#
# 用法：
#   scripts/build-windows.sh                       # Todo.exe + 安装包
#   scripts/build-windows.sh -skip-installer       # 额外参数原样传给 mygo build
#
# 需要：curl、sha256sum（coreutils）、ar（binutils）、tar、xz —— 仅在没有
# makensis 且 .tools/nsis/ 尚未解好时才用到。
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."

PLATFORM="windows/amd64"
OUT_DIR="build/windows-amd64"
NSIS_VERSION="3.13-1"
NSIS_ROOT=".tools/nsis"
NSIS_POOL="https://deb.debian.org/debian/pool/main/n/nsis"
# Debian sid main 的 Packages 索引里的 SHA-256（2026-12-29 核对）。
NSIS_DEBS=(
	"nsis_${NSIS_VERSION}_amd64.deb=12a93aea3d2ee7f54c6c6449cc0b72ed7fbf7de8f53b639974a0a983175c5f06"
	"nsis-common_${NSIS_VERSION}_all.deb=5d66cf54a09214dd7874a038a94af42894066d1fb136d662619528b0c7ed1c8c"
)

log() { printf '  %s\n' "$*" >&2; }
die() { printf 'scripts/build-windows.sh: %s\n' "$*" >&2; exit 1; }
need() { command -v "$1" >/dev/null 2>&1 || die "缺少 $1 —— $2"; }

# nsis_work 是下载与解包的临时目录，退出时清掉。
nsis_work=""
cleanup() { if [[ -n "$nsis_work" ]]; then rm -rf "$nsis_work"; fi; }
trap cleanup EXIT

# ensure_nsis 让 mygo 找到 makensis：系统装的，或 .tools/nsis/ 里解好的。
ensure_nsis() {
	if command -v makensis >/dev/null 2>&1; then
		log "makensis: 用系统安装的 $(command -v makensis)"
		return
	fi
	if [[ ! -x "$NSIS_ROOT/usr/bin/makensis" ]]; then
		need curl "下载 NSIS 需要 curl"
		need sha256sum "校验 NSIS 需要 sha256sum（coreutils）"
		need ar "解包 .deb 需要 ar（binutils）"
		need tar "解包 .deb 需要 tar"
		need xz "解包 data.tar.xz 需要 xz"
		local work
		work="$(mktemp -d)"
		nsis_work="$work"
		log "PATH 里没有 makensis：下载 NSIS $NSIS_VERSION 到 $NSIS_ROOT/"
		mkdir -p "$work/debs" "$work/nsis"
		local deb name sum
		for deb in "${NSIS_DEBS[@]}"; do
			name="${deb%%=*}"
			sum="${deb#*=}"
			log "下载 $NSIS_POOL/$name"
			curl -fsSL --retry 3 -o "$work/debs/$name" "$NSIS_POOL/$name"
			printf '%s  %s\n' "$sum" "$work/debs/$name" | sha256sum -c - >/dev/null ||
				die "$name 的 sha256 不符（期望 $sum）"
			# .deb 是 ar 归档：data.tar.xz 里就是要解的 usr/ 与 etc/。
			(cd "$work/debs" && ar x "$name" && tar -xf data.tar.xz -C "$work/nsis")
		done
		rm -rf "$NSIS_ROOT"
		mkdir -p "$(dirname "$NSIS_ROOT")"
		mv "$work/nsis" "$NSIS_ROOT"
	fi
	# Debian 的 makensis 把 /usr/share/nsis 编进了默认路径；NSISDIR 指向解出来的那份。
	export NSISDIR="$PWD/$NSIS_ROOT/usr/share/nsis"
	export PATH="$PWD/$NSIS_ROOT/usr/bin:$PATH"
	log "makensis: 用 $NSIS_ROOT（$("$NSIS_ROOT/usr/bin/makensis" -VERSION)）"
}

ensure_nsis

log "go tool mygo build -platform $PLATFORM $*"
start=$(date +%s)
go tool mygo build -platform "$PLATFORM" "$@"
elapsed=$(( $(date +%s) - start ))

exe=("$OUT_DIR"/*.exe)
if [[ ! -e "${exe[0]}" ]]; then
	die "没有在 $OUT_DIR/ 找到产物"
fi
log "耗时 ${elapsed}s，产物："
for file in "${exe[@]}"; do
	bytes="$(stat -c %s "$file")"
	awk -v path="$file" -v bytes="$bytes" 'BEGIN { printf "  %-45s %10d 字节 (%.1f MB)\n", path, bytes, bytes / 1000000 }'
done
