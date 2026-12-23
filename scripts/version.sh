#!/bin/bash

# ========================================
# 统一版本号计算
#
# 版本号唯一来源：仓库根目录的 VERSION.txt（人工维护，发版时修改，如 1.0.2.243）。
# 同版本的多次构建/推送共享同一版本号，不同构建靠包文件名里的 .g<hash> 区分。
#
# VERSION.txt 缺失时回退到 git 推导（四段式 major.minor.patch.build）：
#   - HEAD 精确命中 tag → 第四段为距上一个 tag 的提交数
#   - 否则 patch+1，第四段为距最近 tag 的提交数
# ========================================

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

if [ -f "$ROOT/VERSION.txt" ]; then
    tr -d ' \t\r\n' < "$ROOT/VERSION.txt"
    exit 0
fi

strip_v() { echo "${1#v}"; }

# 规整为三段 major.minor.patch（兼容 v1.0 / v1 这类不完整的 tag）
normalize3() {
    case "$1" in
        *.*.*) echo "$1" ;;
        *.*)   echo "${1}.0" ;;
        *)     echo "${1}.0.0" ;;
    esac
}

# HEAD 精确命中 tag：正式发布版本，第四段取距上一个 tag 的提交数，
# 保证发布版大于此前的所有开发构建
if tag=$(git describe --tags --exact-match 2>/dev/null); then
    base_v=$(normalize3 "$(strip_v "$tag")")
    if prev=$(git describe --tags --abbrev=0 "${tag}^" 2>/dev/null); then
        n=$(git rev-list --count "${prev}..HEAD" 2>/dev/null || echo 0)
    else
        n=$(git rev-list --count HEAD 2>/dev/null || echo 0)
    fi
    echo "${base_v}.${n}"
    exit 0
fi

if base=$(git describe --tags --abbrev=0 2>/dev/null); then
    base_v=$(normalize3 "$(strip_v "$base")")
    n=$(git rev-list --count "${base}..HEAD" 2>/dev/null || echo 0)
else
    base_v="1.0.0"
    n=$(git rev-list --count HEAD 2>/dev/null || echo 0)
fi

major=${base_v%%.*}
rest=${base_v#*.}
minor=${rest%%.*}
patch=${rest#*.}

echo "${major}.${minor}.$((patch + 1)).${n}"
