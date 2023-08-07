package fastresolver

import (
	"log"
	"net"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lixiangzhong/fastdialer/helper"
)

type Upstreams struct {
	upstreams []Upstream
	lb        LoadBalance
	rw        sync.RWMutex
}

type Upstream interface {
	Addr() string
	Protocol() string
	Available() bool
	MarkAvailable(bool)
}

func (u *Upstreams) Add(upstream Upstream) {
	u.rw.Lock()
	defer u.rw.Unlock()
	for _, v := range u.upstreams {
		if v.Addr() == upstream.Addr() && v.Protocol() == upstream.Protocol() {
			return
		}
	}
	u.upstreams = append(u.upstreams, upstream)
}

func (u *Upstreams) Remove(upstream Upstream) {
	u.rw.Lock()
	defer u.rw.Unlock()
	for i, v := range u.upstreams {
		if v.Addr() == upstream.Addr() && v.Protocol() == upstream.Protocol() {
			u.upstreams = append(u.upstreams[:i], u.upstreams[i+1:]...)
			return
		}
	}
}

func (u *Upstreams) Get() Upstream {
	u.rw.RLock()
	defer u.rw.RUnlock()
	return u.lb.Select(u.upstreams)
}

var _ Upstream = (*upstream)(nil)

type upstream struct {
	protocol string
	ip       string
	port     uint16
	failed   *atomic.Uint64
	success  *atomic.Uint64
}

// Available implements Upstream
func (u *upstream) Available() bool {
	success := u.success.Load()
	failed := u.failed.Load()
	total := success + failed
	if total < 100 {
		return true
	}
	if success == 0 {
		return false
	}
	return u.success.Load() >= u.failed.Load()
}

// MarkAvailable implements Upstream
func (u *upstream) MarkAvailable(ok bool) {
	if ok {
		u.success.Add(1)
	} else {
		u.failed.Add(1)
	}
}

// Protocol implements Upstream
func (u *upstream) Protocol() string {
	if u.protocol == "" {
		return "udp"
	}
	return u.protocol
}

func (r upstream) Addr() string {
	return net.JoinHostPort(r.ip, strconv.Itoa(int(r.port)))
}

func NewUpstream(address []string, networks ...string) []Upstream {
	if len(networks) == 0 {
		networks = append(networks, "udp")
	}
	upstreams := make([]Upstream, 0, len(address))
	for _, addr := range address {
		iplist, port, err := helper.LookupIPPort(addr)
		if err == nil {
			for _, ip := range iplist {
				for _, network := range networks {
					u := &upstream{
						protocol: network,
						ip:       ip,
						port:     port,
						failed:   new(atomic.Uint64),
						success:  new(atomic.Uint64),
					}
					upstreams = append(upstreams, u)
				}
			}
		}
	}
	return upstreams
}

func debugPrintUpstream(upstreams ...Upstream) {
	if len(upstreams) == 0 {
		log.Println("debugPrintUpstream", "[]")
		return
	}
	for _, u := range upstreams {
		up, ok := u.(*upstream)
		if ok {
			log.Println("debugPrintUpstream", up.Protocol(), up.Addr(), up.Available(), up.success.Load(), up.failed.Load())
		}
	}
}

func DebugPrintUpstream(r *Resolver) {
	for {
		debugPrintUpstream(r.Upstream.upstreams...)
		time.Sleep(time.Second * 3)
	}
}
