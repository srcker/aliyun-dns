#!/bin/sh
set -eu

TARGET_ARCH="${1:-arm64}"
OUTPUT_DIR="${OUTPUT_DIR:-build}"
mkdir -p "$OUTPUT_DIR"

case "$TARGET_ARCH" in
	arm64|aarch64)
		GOARCH=arm64
		;;
	*)
		echo "不支持的目标架构: $TARGET_ARCH（当前仅配置 arm64）" >&2
		exit 1
		;;
esac

VERSION="${VERSION:-1.1.1}"
COMMIT="${COMMIT:-unknown}"
BUILD_DATE="${BUILD_DATE:-$(date -u +%Y-%m-%dT%H:%M:%SZ)}"
LDFLAGS="-s -w -buildid= -X main.version=$VERSION -X main.commit=$COMMIT -X main.buildDate=$BUILD_DATE"

CGO_ENABLED=0 GOOS=linux GOARCH="$GOARCH" \
	go build -trimpath -ldflags="$LDFLAGS" \
	-o "$OUTPUT_DIR/aliyun-ddns" ./cmd/aliyun-ddns

echo "编译完成: $OUTPUT_DIR/aliyun-ddns"
