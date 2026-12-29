# Aliyun DDNS for OpenWrt

基于 Go 标准库实现的阿里云 DNS 动态解析服务（V1.1.1），适配 OpenWrt `aarch64_cortex-a53`。支持纯命令行参数运行，也支持 JSON 配置文件；命令行参数优先级高于配置文件。

## 功能

- 可完全通过启动参数配置，不依赖 UCI 配置。
- 支持 `-config` 指定 JSON 配置文件路径。
- 支持 A / AAAA 记录，可分别启用或关闭。
- 默认每 600 秒检查一次，启动后立即执行首次同步。
- 从指定 WAN 网卡直接读取 IPv4；从 `/proc/net/if_inet6` 读取稳定 IPv6。
- IPv6 过滤临时、ULA、链路本地、tentative、deprecated 和 DAD failed 地址。
- 精确匹配 RR、记录类型和解析线路；只更新已有 DNS 记录，不自动创建或删除。
- IP 未变化时不调用更新 API。
- procd 守护运行，日志输出到 OpenWrt `logread`。
- 无 Web 页面、无 HTTP 监听端口、无第三方 Go 依赖。

## 一、仅使用命令行参数

不需要配置文件，所有参数直接传入启动命令：

```sh
./aliyun-ddns-openwrt-aarch64 \
    -interface=pppoe-wan \
    -ttl=60 \
    -interval=600 \
    -access-key-id=YOUR_ACCESS_KEY_ID \
    -access-key-secret=YOUR_ACCESS_KEY_SECRET \
    -domain=example.com \
    -rr=@ \
    -line=default \
    -ipv4-enabled=true \
    -ipv6-enabled=true
```

最小必填参数为：

- `-access-key-id` 或 `-access_key_id`：阿里云 AccessKey ID
- `-access-key-secret` 或 `-access_key_secret`：阿里云 AccessKey Secret
- `-domain`：主域名

其余参数有默认值。比如只修改网卡和 TTL：

```sh
./aliyun-ddns-openwrt-aarch64 -interface=pppoe-wan -ttl=60
```

注意：命令行参数中的 AccessKey 可能被同机用户通过进程列表或 `/proc` 读取。长期运行建议使用权限为 `0600` 的配置文件，不建议把密钥直接写进启动参数。

## 二、使用 JSON 配置文件

通过 `-config` 指定配置文件，文件路径可以任意指定，扩展名不作限制：

```sh
./aliyun-ddns-openwrt-aarch64 -config=/www/aliyun.config
```

JSON 示例：

```json
{
    "enabled": true,
    "interval": 600,
    "interface": "pppoe-wan",
    "access_key_id": "YOUR_ACCESS_KEY_ID",
    "access_key_secret": "YOUR_ACCESS_KEY_SECRET",
    "endpoint": "alidns.cn-hangzhou.aliyuncs.com",
    "domain": "example.com",
    "rr": "@",
    "line": "default",
    "ttl": 600,
    "ipv4_enabled": true,
    "ipv6_enabled": true
}
```

例如配置文件中 `ttl` 为 600，但启动时传入 `-ttl=60`，最终使用 60：

```sh
./aliyun-ddns-openwrt-aarch64 -config=/www/aliyun.config -interface=pppoe-wan -ttl=60
```

配置优先级：**程序默认值 < JSON 配置文件 < 命令行显式参数**。

## 三、参数说明

| 参数 | 默认值 | 说明 |
|---|---|---|
| `-config` | 空 | JSON 配置文件路径 |
| `-enabled` | `true` | 是否启用服务 |
| `-interval` | `600` | 检测间隔，单位秒，最小 30 |
| `-interface` | `pppoe-wan` | 获取地址的 WAN 接口 |
| `-access-key-id` | 空 | 阿里云 AccessKey ID |
| `-access-key-secret` | 空 | 阿里云 AccessKey Secret |
| `-endpoint` | 阿里云杭州 Endpoint | DNS API Endpoint |
| `-domain` | 空 | 主域名，例如 `example.com` |
| `-rr` | `@` | 主机记录，根域名使用 `@` |
| `-line` | `default` | DNS 解析线路 |
| `-ttl` | `600` | DNS TTL，单位秒，必须大于 0 |
| `-ipv4-enabled` | `true` | 是否同步 A 记录 |
| `-ipv6-enabled` | `true` | 是否同步 AAAA 记录 |

JSON 字段名使用下划线格式，例如 `access_key_id`、`ipv6_enabled`。AccessKey 命令行参数同时兼容短横线和下划线两种写法；其他参数仍使用短横线格式。使用 `-version` 查看版本、提交号和构建时间。

## 四、OpenWrt 安装

在编译机执行：

```sh
./build.sh arm64
```

将 `build/aliyun-ddns`、`files/aliyun-ddns.init` 和 `files/aliyun-ddns.json` 上传到路由器后，执行安装脚本，或按以下方式手动安装：

```sh
install -m 0755 build/aliyun-ddns /usr/bin/aliyun-ddns
install -m 0755 files/aliyun-ddns.init /etc/init.d/aliyun-ddns
install -m 0600 files/aliyun-ddns.json /etc/aliyun-ddns.json
/etc/init.d/aliyun-ddns enable
```

编辑 `/etc/aliyun-ddns.json`，填写 AccessKey 和域名，然后启动：

```sh
vi /etc/aliyun-ddns.json
chmod 600 /etc/aliyun-ddns.json
/etc/init.d/aliyun-ddns start
```

服务脚本实际执行：

```sh
/usr/bin/aliyun-ddns -config=/etc/aliyun-ddns.json
```

## 五、运维与排查

```sh
/etc/init.d/aliyun-ddns start
/etc/init.d/aliyun-ddns stop
/etc/init.d/aliyun-ddns restart
/etc/init.d/aliyun-ddns enable
logread -f -e aliyun-ddns
ip addr show dev pppoe-wan
cat /proc/net/if_inet6
```

查看版本和所有参数：

```sh
/usr/bin/aliyun-ddns -version
/usr/bin/aliyun-ddns -h
```

## 六、注意事项

1. 请先在阿里云 DNS 控制台创建需要管理的 A / AAAA 记录，程序只更新已存在的记录。
2. RAM 用户只授予必要的 `alidns:DescribeDomainRecords` 和 `alidns:UpdateDomainRecord` 权限。
3. `-ttl=60` 会按 60 秒提交给阿里云；实际能否设置成功取决于阿里云 DNS 套餐及该记录允许的 TTL 范围。
4. 系统时间必须准确，阿里云 RPC 签名依赖 UTC 时间戳。
5. 命令行密钥可能暴露在进程参数中，生产环境推荐 JSON 文件并设置 `0600` 权限。
