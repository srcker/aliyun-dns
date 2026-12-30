//go:build darwin || windows

package network

import (
	"fmt"
	"net"
	"net/netip"
)

// GetIPv6 通过 Go 网络接口 API 读取 macOS / Windows 的全局 IPv6 地址。
// 非 Linux 系统不提供统一的临时地址标志接口，因此这里只过滤非公网地址。
func GetIPv6(interfaceName string) (netip.Addr, error) {
	iface, err := net.InterfaceByName(interfaceName)
	if err != nil {
		return netip.Addr{}, fmt.Errorf("查找网络接口 %s 失败: %w", interfaceName, err)
	}

	addresses, err := iface.Addrs()
	if err != nil {
		return netip.Addr{}, fmt.Errorf("读取网络接口 %s 地址失败: %w", interfaceName, err)
	}

	for _, address := range addresses {
		prefix, err := netip.ParsePrefix(address.String())
		if err != nil {
			continue
		}

		ip := prefix.Addr()
		if !ip.Is6() || ip.Is4In6() || !ip.IsGlobalUnicast() || ip.IsPrivate() {
			continue
		}

		return ip, nil
	}

	return netip.Addr{}, fmt.Errorf("网络接口 %s 没有可用的公网 IPv6 地址", interfaceName)
}
