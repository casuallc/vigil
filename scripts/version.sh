#!/bin/bash

# ========================================
# 统一版本号计算（四段式：major.minor.patch.build）
#
# 规则：
#   - HEAD 精确命中 git tag（如 v1.0.2）→ 第四段为距上一个 tag 的提交数，
#     例如 v1.0.1 之后第 243 个提交上打 v1.0.2 → 1.0.2.243
#   - 否则在最近 tag 的 patch 位 +1，第四段为距该 tag 的提交数：
#       <major>.<minor>.<patch+1>.<距tag提交数>
#     例如 v1.0.2 之后第 5 个提交 → 1.0.3.5
#     排序关系：1.0.2.243（发布）< 1.0.3.5（后续开发构建），单调递增
#   - 仓库无任何 tag 时回退：1.0.1.<总提交数>
#
# 纯数字与点，RPM/DEB 版本字段均可接受。
# 打包文件名需要区分同版本不同提交时，由调用方追加 .g<hash> 后缀。
# ========================================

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
