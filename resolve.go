package fastdialer

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net"
	"net/netip"

	"github.com/lixiangzhong/fastresolver/v2"
	"github.com/miekg/dns"
)

const (
	// networkTCP6 是仅 IPv6 TCP 拨号网络名。
	networkTCP6 = "tcp6"

	// networkUDP6 是仅 IPv6 UDP 拨号网络名。
	networkUDP6 = "udp6"
)

// resolveDialAddress 将域名地址解析成可直接拨号的 IP 地址。
func (d *Dialer) resolveDialAddress(ctx context.Context, network, address string) (string, error) {
	dialAddresses, err := d.resolveDialAddresses(ctx, network, address)
	if err != nil {
		return "", err
	}
	return dialAddresses[0], nil
}

// resolveDialAddresses 将域名地址解析成可直接拨号的候选 IP 地址列表。
func (d *Dialer) resolveDialAddresses(ctx context.Context, network, address string) ([]string, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	if isIPLiteral(host) {
		return []string{address}, nil
	}

	ipAddresses, err := d.lookupIPsByType(ctx, host, dnsRecordType(network))
	if err != nil {
		return nil, err
	}
	return joinHostPorts(ipAddresses, port), nil
}

// lookupIPsByType 查询 host 的指定类型记录并返回随机化后的 IP 地址列表。
func (d *Dialer) lookupIPsByType(ctx context.Context, host string, qtype uint16) ([]string, error) {
	dnsrr, err := d.resolver().Lookup(ctx, host, qtype)
	if err != nil {
		return nil, err
	}

	ipAddresses := ipAddressesByType(dnsrr, qtype)
	// 没有目标地址记录时直接返回明确错误，避免把空地址交给 net.Dialer。
	if len(ipAddresses) == 0 {
		return nil, fmt.Errorf("no such host: %s", host)
	}
	return shuffledStrings(ipAddresses), nil
}

// dnsRecordType 根据网络类型选择 DNS 查询记录类型。
func dnsRecordType(network string) uint16 {
	switch network {
	case networkTCP6, networkUDP6:
		return dns.TypeAAAA
	default:
		return dns.TypeA
	}
}

// ipAddressesByType 返回 DNS 响应中匹配记录类型的 IP 地址列表。
func ipAddressesByType(dnsrr fastresolver.DNSRR, qtype uint16) []string {
	switch qtype {
	case dns.TypeAAAA:
		return dnsrr.AAAA
	default:
		return dnsrr.A
	}
}

// isIPLiteral 判断 host 是否已经是 IP 字面量。
func isIPLiteral(host string) bool {
	_, err := netip.ParseAddr(host)
	return err == nil
}

// joinHostPorts 将 IP 地址列表转换成 net.Dialer 可直接使用的 host:port 地址列表。
func joinHostPorts(ipAddresses []string, port string) []string {
	dialAddresses := make([]string, 0, len(ipAddresses))
	for _, ipAddress := range ipAddresses {
		dialAddresses = append(dialAddresses, net.JoinHostPort(ipAddress, port))
	}
	return dialAddresses
}

// shuffledStrings 返回一个随机化顺序后的字符串列表副本。
func shuffledStrings(values []string) []string {
	shuffled := append([]string(nil), values...)
	rand.Shuffle(len(shuffled), func(leftIndex, rightIndex int) {
		shuffled[leftIndex], shuffled[rightIndex] = shuffled[rightIndex], shuffled[leftIndex]
	})
	return shuffled
}
