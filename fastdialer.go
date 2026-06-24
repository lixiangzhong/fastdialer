package fastdialer

import (
	"context"
	"net"
	"time"

	"github.com/lixiangzhong/fastresolver/v2"
)

const (
	// defaultDialTimeout 是默认 TCP/UDP 连接超时时间。
	defaultDialTimeout = 7 * time.Second
)

// Dialer 在拨号前使用 fastresolver 解析域名 A 记录。
type Dialer struct {
	// Resolver 负责域名解析，nil 时使用本包组装的默认 resolver。
	Resolver fastresolver.ILookup

	// Dialer 负责实际网络拨号，nil 时使用默认拨号器。
	*net.Dialer
}

// NewDialer 创建使用默认 resolver 和拨号超时的 Dialer。
func NewDialer() *Dialer {
	return &Dialer{
		Resolver: getDefaultResolver(),
		Dialer:   newDefaultNetDialer(),
	}
}

// netDialer 返回可用的底层 net.Dialer。
func (d *Dialer) netDialer() *net.Dialer {
	if d.Dialer != nil {
		return d.Dialer
	}
	d.Dialer = newDefaultNetDialer()
	return d.Dialer
}

// resolver 返回可用的域名解析器。
func (d *Dialer) resolver() fastresolver.ILookup {
	if d.Resolver != nil {
		return d.Resolver
	}
	d.Resolver = getDefaultResolver()
	return d.Resolver
}

// newDefaultNetDialer 创建默认的底层 net.Dialer，禁用 Happy Eyeballs 以保持快速拨号语义。
func newDefaultNetDialer() *net.Dialer {
	return &net.Dialer{
		Timeout:       defaultDialTimeout,
		FallbackDelay: -1,
	}
}

// Dial 使用 background context 建立网络连接。
func (d *Dialer) Dial(network, address string) (net.Conn, error) {
	return d.dial(context.Background(), network, address)
}

// DialContext 使用指定 context 建立网络连接。
func (d *Dialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	return d.dial(ctx, network, address)
}
