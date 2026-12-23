#!/usr/bin/env bash
set -euo pipefail

# Nexus 配置
NEXUS_URL="https://nexus.apusic.com/service/rest/v1/components?repository=file-server"
NEXUS_USER="devops_test"
NEXUS_PASS="Cloud_dev123"
NEXUS_DIR="//admq/bbx"

# Git Bash / MSYS2 下会把以单个 / 开头的参数自动转成 Windows 路径
# （例如 /admq/bbx -> C:/Program Files/Git/admq/bbx），导致 Nexus 收到的 directory 不对。
# 使用 // 开头可让 MSYS2 保留为 /admq/bbx 传给 curl。
export MSYS2_NO_PATHCONV=1

# 切换到项目根目录
cd "$(dirname "$0")"

# 获取版本号（优先环境变量，否则与 build_all.sh 一致由 scripts/version.sh 计算）
VERSION="${VERSION:-$(bash scripts/version.sh)}"

# 包文件名带提交哈希后缀（与 package.sh 一致）
GIT_COMMIT=$(git rev-parse --short=8 HEAD 2>/dev/null || echo "unknown")
PKG_VERSION="${VERSION}.g${GIT_COMMIT}"

# 包按版本区分目录推送：/admq/bbx/<版本>/；VERSION 文件仍放在 /admq/bbx/ 根目录
NEXUS_VERSION_DIR="${NEXUS_DIR}/${VERSION}"

echo "🚀 推送包到 Nexus: ${NEXUS_VERSION_DIR} (版本: ${VERSION}, 提交: ${GIT_COMMIT})"

# 定义要推送的包文件
PKG_FILES=(
    "release/bbx-${PKG_VERSION}-linux-amd64.tar.gz"
    "release/bbx-${PKG_VERSION}-linux-arm64.tar.gz"
    "release/bbx-${PKG_VERSION}-linux-loong64.tar.gz"
    "release/bbx-${PKG_VERSION}-linux-loong64-abi1.tar.gz"
    "release/bbx-${PKG_VERSION}.x86_64.rpm"
    "release/bbx-${PKG_VERSION}.aarch64.rpm"
    "release/bbx-${PKG_VERSION}.loongarch64.rpm"
    "release/bbx-${PKG_VERSION}.loongarch64-abi1.rpm"
    "release/bbx-${PKG_VERSION}.amd64.deb"
    "release/bbx-${PKG_VERSION}.arm64.deb"
    "release/bbx-${PKG_VERSION}.loong64.deb"
    "release/bbx-${PKG_VERSION}.loong64-abi1.deb"
)

uploaded=0
skipped=0

# 遍历并上传
for pkg in "${PKG_FILES[@]}"; do
    if [ ! -f "$pkg" ]; then
        echo "⚠️  跳过不存在: $pkg"
        ((skipped++)) || true
        continue
    fi

    filename=$(basename "$pkg")
    echo -n "📤 上传: $filename ... "

    http_code=$(curl -s -o /dev/null -w "%{http_code}" \
        -F "raw.asset1=@${pkg}" \
        -u "${NEXUS_USER}:${NEXUS_PASS}" \
        -F "raw.directory=${NEXUS_VERSION_DIR}" \
        -F "raw.asset1.filename=${filename}" \
        "$NEXUS_URL")

    if [ "$http_code" = "200" ] || [ "$http_code" = "204" ] || [ "$http_code" = "201" ]; then
        echo "✅ 成功"
        ((uploaded++)) || true
    else
        echo "❌ 失败 (HTTP ${http_code})"
    fi
done

# 在版本子目录推送 PKG_VERSION 文件（内容为完整包版本，含 commit hash），
# 供下游构建（如 admq-manager/build.sh）拼出带 hash 的包文件名
pkg_version_file=$(mktemp)
echo "${PKG_VERSION}" > "${pkg_version_file}"
echo -n "📤 上传: ${VERSION}/PKG_VERSION (内容: ${PKG_VERSION}) ... "
http_code=$(curl -s -o /dev/null -w "%{http_code}" \
    -F "raw.asset1=@${pkg_version_file}" \
    -u "${NEXUS_USER}:${NEXUS_PASS}" \
    -F "raw.directory=${NEXUS_VERSION_DIR}" \
    -F "raw.asset1.filename=PKG_VERSION" \
    "$NEXUS_URL")
rm -f "${pkg_version_file}"
if [ "$http_code" = "200" ] || [ "$http_code" = "204" ] || [ "$http_code" = "201" ]; then
    echo "✅ 成功"
else
    echo "❌ 失败 (HTTP ${http_code})"
fi

# 推送 VERSION 文件记录本次推送的版本号，供下游构建（如 admq-manager/build.sh）
# 直接读取最新版本，避免走 Nexus search API（依赖通配符与匿名读权限）。
# VERSION 文件固定放在 /admq/bbx/ 根目录（不进入版本子目录）。
version_file=$(mktemp)
echo "${VERSION}" > "${version_file}"
echo -n "📤 上传: VERSION (内容: ${VERSION}) ... "
http_code=$(curl -s -o /dev/null -w "%{http_code}" \
    -F "raw.asset1=@${version_file}" \
    -u "${NEXUS_USER}:${NEXUS_PASS}" \
    -F "raw.directory=${NEXUS_DIR}" \
    -F "raw.asset1.filename=VERSION" \
    "$NEXUS_URL")
rm -f "${version_file}"
if [ "$http_code" = "200" ] || [ "$http_code" = "204" ] || [ "$http_code" = "201" ]; then
    echo "✅ 成功"
else
    echo "❌ 失败 (HTTP ${http_code})"
fi

echo ""
echo "🎉 推送完成: ${uploaded} 个成功, ${skipped} 个跳过"
