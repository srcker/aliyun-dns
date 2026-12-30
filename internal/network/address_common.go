package network

import (
	"fmt"
	"net"
	"net/netip"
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
