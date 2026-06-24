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

// dial 解析目标地址后委托底层 net.Dialer 建立连接。
func (d *Dialer) dial(ctx context.Context, network, address string) (net.Conn, error) {
	dialAddress, err := d.resolveDialAddress(ctx, network, address)
	if err != nil {
		return nil, err
	}
	return d.netDialer().DialContext(ctx, network, dialAddress)
}

// resolveDialAddress 将域名地址解析成可直接拨号的 IP 地址。
func (d *Dialer) resolveDialAddress(ctx context.Context, network, address string) (string, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return "", err
	}
	if isIPLiteral(host) {
		return address, nil
	}

	// tcp6/udp6 使用 AAAA，其他 network 保持旧实现的 IPv4 语义。
	ipAddress, err := d.lookupIP(ctx, host, dnsRecordType(network))
	if err != nil {
		return "", err
	}
	return net.JoinHostPort(ipAddress, port), nil
}

// lookupIP 查询 host 的指定类型记录并从结果中选出一个 IP 地址。
func (d *Dialer) lookupIP(ctx context.Context, host string, qtype uint16) (string, error) {
	dnsrr, err := d.resolver().Lookup(ctx, host, qtype)
	if err != nil {
		return "", err
	}

	ipAddresses := ipAddressesByType(dnsrr, qtype)
	// 没有目标地址记录时直接返回明确错误，避免把空地址交给 net.Dialer。
	if len(ipAddresses) == 0 {
		return "", fmt.Errorf("no such host: %s", host)
	}
	return randOne(ipAddresses), nil
}

// dnsRecordType 根据网络类型选择 DNS 查询记录类型。
func dnsRecordType(network string) uint16 {
	switch network {
	case "tcp6", "udp6":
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

// randOne 从非空字符串列表中随机选择一个值。
func randOne(values []string) string {
	switch len(values) {
	case 0:
		return ""
	case 1:
		return values[0]
	default:
		return values[rand.IntN(len(values))]
	}
}
