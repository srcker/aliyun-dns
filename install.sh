#!/bin/sh
set -eu

ROOT="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
[ "$(id -u)" -eq 0 ] || { echo "请使用 root 执行安装" >&2; exit 1; }
[ -f "$ROOT/build/aliyun-ddns" ] || { echo "缺少 build/aliyun-ddns，请先执行 ./build.sh arm64" >&2; exit 1; }

install -m 0755 "$ROOT/build/aliyun-ddns" /usr/bin/aliyun-ddns
if [ ! -f /etc/aliyun-ddns.json ]; then
	install -m 0600 "$ROOT/files/aliyun-ddns.json" /etc/aliyun-ddns.json
else
	chmod 0600 /etc/aliyun-ddns.json
fi
install -m 0755 "$ROOT/files/aliyun-ddns.init" /etc/init.d/aliyun-ddns

/etc/init.d/aliyun-ddns enable

echo "安装完成。请编辑 /etc/aliyun-ddns.json 配置阿里云密钥和域名。"
echo "配置完成后执行：/etc/init.d/aliyun-ddns restart"
