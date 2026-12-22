#!/bin/bash

# ========================================
# 统一版本号计算
#
# 规则：
#   - HEAD 精确命中 git tag（如 v1.0.1）→ 输出 tag 去掉 v 前缀：1.0.1
#   - 否则在最近 tag 的 patch 位 +1，追加开发后缀，保证版本单调递增：
#       <major>.<minor>.<patch+1>-dev.<距tag提交数>.g<短hash>
#     例如 v1.0.1 之后第 5 个提交 → 1.0.2-dev.5.gabcdef12
#     排序关系：1.0.1 < 1.0.2-dev.5 < 1.0.2（RPM/DEB/semver 均成立）
#   - 仓库无任何 tag 时回退：1.0.1-dev.<总提交数>.g<hash>
#
# 仅使用字母、数字、点、短横线，RPM/DEB 版本字段均可接受。
# ========================================

strip_v() { echo "${1#v}"; }

# HEAD 精确命中 tag：正式发布版本
if tag=$(git describe --tags --exact-match 2>/dev/null); then
    strip_v "$tag"
    exit 0
fi

hash=$(git rev-parse --short=8 HEAD 2>/dev/null || echo "unknown")

if base=$(git describe --tags --abbrev=0 2>/dev/null); then
    base_v=$(strip_v "$base")
    n=$(git rev-list --count "${base}..HEAD" 2>/dev/null || echo 0)
else
    base_v="1.0.0"
    n=$(git rev-list --count HEAD 2>/dev/null || echo 0)
fi

# 规整为 major.minor.patch（兼容 v1.0 / v1 这类不完整的 tag）
case "$base_v" in
    *.*.*) ;;
    *.*)   base_v="${base_v}.0" ;;
    *)     base_v="${base_v}.0.0" ;;
esac

major=${base_v%%.*}
rest=${base_v#*.}
minor=${rest%%.*}
patch=${rest#*.}

echo "${major}.${minor}.$((patch + 1))-dev.${n}.g${hash}"
