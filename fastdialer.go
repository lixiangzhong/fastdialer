package fastdialer

import (
	"context"
	"net"
	"net/netip"
	"time"

	"github.com/lixiangzhong/fastdialer/fastresolver"
	"github.com/lixiangzhong/fastdialer/fastresolver/cache/mem"
	"github.com/lixiangzhong/fastdialer/helper"
)

type Dialer struct {
	Resolver *fastresolver.Resolver
	*net.Dialer
}

func NewDialer() *Dialer {
	return &Dialer{
		Resolver: fastresolver.NewResolver(fastresolver.WithCache(mem.NewLRU())),
		Dialer: &net.Dialer{
			Timeout:       7 * time.Second,
			FallbackDelay: -1,
		},
	}
}

func (d *Dialer) dial(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	_, err = netip.ParseAddr(host)
	if err == nil {
		return d.Dialer.DialContext(ctx, network, address)
	}
	iplist, err := d.Resolver.LookupA(host)
	if err != nil {
		return nil, err
	}
	iplist, err = d.Resolver.TraceA(host)
	if err != nil {
		return nil, err
	}
	return d.Dialer.DialContext(ctx, network, net.JoinHostPort(helper.RandOne(iplist), port))
}

func (d *Dialer) Dial(network, address string) (net.Conn, error) {
	return d.dial(context.Background(), network, address)
}

func (d *Dialer) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	return d.dial(ctx, network, address)
}
