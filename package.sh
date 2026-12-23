#!/bin/bash

set -e  # 出错立即退出

# 版本号与 build_all.sh 保持一致（scripts/version.sh），可用 VERSION 环境变量覆盖
VERSION="${VERSION:-$(bash scripts/version.sh)}"

# 包文件名追加提交哈希（如 bbx-1.0.2.243.gabcdef12-linux-amd64.tar.gz），
# 同版本不同提交的构建产物可互相区分；RPM/DEB 元数据里的版本仍为纯 VERSION。
GIT_COMMIT=$(git rev-parse --short=8 HEAD 2>/dev/null || echo "unknown")
PKG_VERSION="${VERSION}.g${GIT_COMMIT}"

# 检查必要目录是否存在
for dir in conf scripts/appctl.sh release/linux-amd64 release/linux-arm64 release/linux-loong64 release/linux-loong64-abi1; do
    if [ ! -e "$dir" ]; then
        echo "错误: $dir 不存在，请检查项目结构。"
        exit 1
    fi
done

# 清理旧输出
rm -rf release/bbx-*.tar.gz
rm -rf release/bbx-*.rpm
rm -rf release/bbx-*.deb
rm -rf release/bbx

# 打包通用函数
package_arch() {
    local arch=$1          # amd64 / arm64 / loong64
    local src_dir=$2       # 二进制源目录，如 release/linux-amd64
    local output_name=$3   # 输出文件名，如 bbx-linux-amd64.tar.gz

    echo "📦 打包 $arch 架构..."

    local temp_pkg="release/bbx"  # 统一使用 bbx 作为目录名

    # 清理临时目录
    rm -rf "$temp_pkg"

    # 创建目录结构
    mkdir -p "$temp_pkg/bin" "$temp_pkg/logs"

    # 拷贝配置和脚本
    cp upgrade.sh "$temp_pkg/"
    cp LICENSE "$temp_pkg/"
    cp -r conf "$temp_pkg/"
    cp scripts/appctl.sh "$temp_pkg/bin/"
    chmod +x "$temp_pkg/bin/appctl.sh"

    # 拷贝对应架构的二进制
    cp "$src_dir"/bbx-server* "$temp_pkg/bbx-server"
    cp "$src_dir"/bbx-cli-* "$temp_pkg/bbx-cli"
    chmod +x "$temp_pkg/bbx-server" "$temp_pkg/bbx-cli"

    # 打包 tar.gz（在 dest 目录内打包）
    (cd release && tar -zcvf "$output_name" bbx)
    echo "✅ $output_name 生成完成"

    # 使用 nfpm 打包 RPM 和 DEB
    if command -v nfpm >/dev/null 2>&1; then
        # pkg_arch: 写入包元数据的架构名（deb 风格，nfpm 会为 rpm 自动转换）。
        # loong64-abi1 (龙芯旧世界) 元数据架构同为 loong64，仅输出文件名加以区分。
        local pkg_arch rpm_name
        if [ "$arch" = "loong64-abi1" ]; then
            pkg_arch="loong64"
            rpm_name="loongarch64-abi1"
        elif [ "$arch" = "amd64" ]; then
            pkg_arch="amd64"
            rpm_name="x86_64"
        elif [ "$arch" = "arm64" ]; then
            pkg_arch="arm64"
            rpm_name="aarch64"
        else
            pkg_arch="$arch"
            rpm_name="loongarch64"
        fi

        # 生成临时 nfpm 配置
        sed -e "s|{{ARCH}}|$pkg_arch|g" \
            -e "s|{{VERSION}}|$VERSION|g" \
            nfpm.template.yaml > "/tmp/nfpm-$arch.yaml"

        # RPM
        nfpm package -f "/tmp/nfpm-$arch.yaml" -p rpm -t "release/bbx-${PKG_VERSION}.${rpm_name}.rpm"
        echo "✅ bbx-${PKG_VERSION}.${rpm_name}.rpm 生成完成"

        # DEB (架构名与 Go 一致: amd64 / arm64 / loong64)
        nfpm package -f "/tmp/nfpm-$arch.yaml" -p deb -t "release/bbx-${PKG_VERSION}.${arch}.deb"
        echo "✅ bbx-${PKG_VERSION}.${arch}.deb 生成完成"

        rm -f "/tmp/nfpm-$arch.yaml"
    else
        echo "⚠️  nfpm 未安装，跳过 RPM/DEB 打包"
        echo "    安装命令: go install github.com/goreleaser/nfpm/v2/cmd/nfpm@latest"
    fi

    # 清理临时目录（避免影响下一个架构）
    rm -rf "$temp_pkg"
}

# 分别打包 amd64、arm64、loong64（新世界）和 loong64-abi1（龙芯旧世界）
package_arch "amd64"        "release/linux-amd64"         "bbx-${PKG_VERSION}-linux-amd64.tar.gz"
package_arch "arm64"        "release/linux-arm64"         "bbx-${PKG_VERSION}-linux-arm64.tar.gz"
package_arch "loong64"      "release/linux-loong64"       "bbx-${PKG_VERSION}-linux-loong64.tar.gz"
package_arch "loong64-abi1" "release/linux-loong64-abi1"  "bbx-${PKG_VERSION}-linux-loong64-abi1.tar.gz"

echo "🎉 所有架构打包完成！"
