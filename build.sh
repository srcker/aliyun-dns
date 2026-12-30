#!/bin/sh
set -eu

TARGET="${1:-linux/arm64}"
case "$TARGET" in
    arm64|aarch64) TARGET="linux/arm64" ;;
    amd64|x64) TARGET="linux/amd64" ;;
    armv7) TARGET="linux/arm/v7" ;;
esac
OUTPUT_DIR="${OUTPUT_DIR:-build}"
VERSION="${VERSION:-1.2.0}"
COMMIT="${COMMIT:-unknown}"
BUILD_DATE="${BUILD_DATE:-$(date -u +%Y-%m-%dT%H:%M:%SZ)}"

case "$TARGET" in
    linux/386|linux/amd64|linux/arm64|linux/arm/v7|linux/mips|linux/mipsle|linux/mips64|linux/mips64le|darwin/amd64|darwin/arm64|windows/386|windows/amd64|windows/arm64)
        GOOS="${TARGET%%/*}"
        REST="${TARGET#*/}"
        if [ "$REST" = "arm/v7" ]; then
            GOARCH="arm"
            GOARM="7"
        else
            GOARCH="$REST"
            GOARM=""
        fi
        ;;
    *)
        echo "不支持的构建目标: $TARGET" >&2
        echo "支持: linux/{386,amd64,arm64,arm/v7,mips,mipsle,mips64,mips64le}, darwin/{amd64,arm64}, windows/{386,amd64,arm64}" >&2
        exit 1
        ;;
esac

mkdir -p "$OUTPUT_DIR"
BINARY="aliyun-ddns-${GOOS}-${GOARCH}"
if [ "$GOOS" = "windows" ]; then
    BINARY="${BINARY}.exe"
fi
LDFLAGS="-s -w -buildid= -X main.version=$VERSION -X main.commit=$COMMIT -X main.buildDate=$BUILD_DATE"

if [ -n "$GOARM" ]; then
    CGO_ENABLED=0 GOOS="$GOOS" GOARCH="$GOARCH" GOARM="$GOARM" \
        go build -trimpath -ldflags="$LDFLAGS" -o "$OUTPUT_DIR/$BINARY" ./cmd/aliyun-ddns
else
    CGO_ENABLED=0 GOOS="$GOOS" GOARCH="$GOARCH" \
        go build -trimpath -ldflags="$LDFLAGS" -o "$OUTPUT_DIR/$BINARY" ./cmd/aliyun-ddns
fi

echo "编译完成: $OUTPUT_DIR/$BINARY"
