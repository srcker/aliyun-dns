package network

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"net"
	"net/netip"
	"os"
	"strings"
)

const (
	ipv6AddressFile = "/proc/net/if_inet6"

	// Linux IPv6 地址标志。
	ipv6FlagTemporary  = 0x01
	ipv6FlagDADFailed  = 0x08
	ipv6FlagDeprecated = 0x20
	ipv6FlagTentative  = 0x40
)

// GetIPv4 直接读取指定网卡的 IPv4 地址，不调用 ifconfig 或外部 IP 查询服务。
func GetIPv4(interfaceName string) (netip.Addr, error) {
	iface, err := net.InterfaceByName(interfaceName)
	if err != nil {
		return netip.Addr{}, fmt.Errorf("查找网络接口 %s 失败: %w", interfaceName, err)
	}

	addresses, err := iface.Addrs()
	if err != nil {
		return netip.Addr{}, fmt.Errorf("读取网络接口 %s 地址失败: %w", interfaceName, err)
	}

	sharedAddressSpace := netip.MustParsePrefix("100.64.0.0/10")
	for _, address := range addresses {
		prefix, err := netip.ParsePrefix(address.String())
		if err != nil {
			continue
		}

		ip := prefix.Addr()
		if !ip.Is4() || !ip.IsGlobalUnicast() || ip.IsPrivate() || sharedAddressSpace.Contains(ip) {
			continue
		}

		return ip, nil
	}

	return netip.Addr{}, fmt.Errorf("网络接口 %s 没有可用的公网 IPv4 地址", interfaceName)
}

// GetIPv6 从 Linux 内核地址表读取指定网卡的稳定公网 IPv6 地址。
// 排除临时地址、ULA、链路本地地址、tentative、deprecated 和 DAD failed 地址。
func GetIPv6(interfaceName string) (netip.Addr, error) {
	iface, err := net.InterfaceByName(interfaceName)
	if err != nil {
		return netip.Addr{}, fmt.Errorf("查找网络接口 %s 失败: %w", interfaceName, err)
	}

	file, err := os.Open(ipv6AddressFile)
	if err != nil {
		return netip.Addr{}, fmt.Errorf("打开 %s 失败: %w", ipv6AddressFile, err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) != 6 || fields[5] != interfaceName {
			continue
		}

		// 字段依次为 IPv6、接口索引、前缀长度、作用域、标志、接口名。
		var interfaceIndex, scope, flags uint64
		if _, err := fmt.Sscanf(fields[1], "%x", &interfaceIndex); err != nil {
			continue
		}
		if _, err := fmt.Sscanf(fields[3], "%x", &scope); err != nil {
			continue
		}
		if _, err := fmt.Sscanf(fields[4], "%x", &flags); err != nil {
			continue
		}
		if int(interfaceIndex) != iface.Index || scope != 0 {
			continue
		}

		invalidFlags := uint64(ipv6FlagTemporary | ipv6FlagDADFailed | ipv6FlagDeprecated | ipv6FlagTentative)
		if flags&invalidFlags != 0 {
			continue
		}

		raw, err := hex.DecodeString(fields[0])
		if err != nil || len(raw) != 16 {
			continue
		}

		ip, ok := netip.AddrFromSlice(raw)
		if !ok || !ip.Is6() || ip.Is4In6() || !ip.IsGlobalUnicast() || ip.IsPrivate() {
			continue
		}

		return ip, nil
	}

	if err := scanner.Err(); err != nil {
		return netip.Addr{}, fmt.Errorf("读取 IPv6 地址表失败: %w", err)
	}

	return netip.Addr{}, fmt.Errorf("网络接口 %s 没有可用的稳定公网 IPv6 地址", interfaceName)
}
