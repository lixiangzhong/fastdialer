package fastresolver

import (
	"errors"
	"fmt"
	"time"

	"github.com/lixiangzhong/fastdialer/fastresolver/cache"
	"github.com/lixiangzhong/fastdialer/helper"
	"github.com/lixiangzhong/fastdialer/singleflight"
	"github.com/miekg/dns"
	"github.com/zonedb/zonedb"
)

var DefaultUpstreams = NewUpstream([]string{"114.114.114.114", "1.1.1.1", "8.8.8.8", "223.5.5.5"})

var ErrNoUpstream = errors.New("no upstream")
var (
	defaultDialTimeout  = 5 * time.Second
	defaultReadTimeout  = 2 * time.Second
	defaultWriteTimeout = 2 * time.Second
	defaultRetry        = 3
)

type OptionFunc func(*Resolver)

func WithCache(c cache.Cache) OptionFunc {
	return func(r *Resolver) {
		r.cache = c
	}
}

func WithUpstream(upstream ...Upstream) OptionFunc {
	return func(r *Resolver) {
		r.Upstream.upstreams = upstream
	}
}

func NewResolver(opts ...OptionFunc) *Resolver {
	r := &Resolver{
		singleflight: new(singleflight.Group[*dns.Msg]),
		cache:        &cache.None{},
		Upstream: &Upstreams{
			upstreams: DefaultUpstreams,
			lb:        &randomSelecter{},
		},
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

type Resolver struct {
	singleflight *singleflight.Group[*dns.Msg]
	cache        cache.Cache
	Upstream     *Upstreams
	dialTimeout  time.Duration
	retry        int
}

func (r *Resolver) DialTimeout() time.Duration {
	if r.dialTimeout == 0 {
		return defaultDialTimeout
	}
	return r.dialTimeout
}

func (r *Resolver) Retry() int {
	if r.retry == 0 {
		return defaultRetry
	}
	return r.retry
}

// LookupA
func (r *Resolver) LookupA(host string) ([]string, error) {
	return r.lookupA(host)
}

func (r *Resolver) lookupA(host string, upstreams ...Upstream) ([]string, error) {
	var err error
	var rsp *dns.Msg
	if len(upstreams) > 0 {
		rsp, _, err = r.exchangeWithCache(host, dns.TypeA, upstreams...)
	} else {
		rsp, _, err = r.exchangeWithCache(host, dns.TypeA, r.Upstream.upstreams...)
	}
	return filterA(rsp, err)
}

func (r *Resolver) LookupNs(host string) ([]string, error) {
	return r.lookupNs(host)
}

func (r *Resolver) lookupNs(host string, upstreams ...Upstream) ([]string, error) {
	var err error
	var rsp *dns.Msg

	if len(upstreams) > 0 {
		rsp, _, err = r.exchangeWithCache(host, dns.TypeNS, upstreams...)
	} else {
		rsp, _, err = r.exchangeWithCache(host, dns.TypeNS, r.Upstream.upstreams...)
	}
	return filterNs(rsp, err)
}

func (r *Resolver) TraceA(host string) ([]string, error) {
	msg, err := r.trace(host, dns.TypeA)
	return filterA(msg, err)
}

func (r *Resolver) TraceNs(host string) ([]string, error) {
	msg, err := r.trace(host, dns.TypeNS)
	return filterNs(msg, err)
}

func (r *Resolver) trace(host string, qtype uint16, upstreams ...Upstream) (*dns.Msg, error) {
	reqkey := reqKey{host, qtype}
	if msg, hit := r.cache.Get(reqkey.String()); hit {
		return msg, nil
	}
	if len(upstreams) == 0 {
		domain := helper.TLDPlusOne(host)
		z := zonedb.PublicZone(domain)
		if z == nil || len(z.NameServers) == 0 {
			return nil, errors.New(host + " : no such zone")
		}
		var e error
		nameserver := make([]string, len(z.NameServers))
		copy(nameserver, z.NameServers)
		helper.ShuffleSlice(nameserver)
		for _, ns := range nameserver {
			iplist, err := r.LookupA(ns)
			// fmt.Println(ns, iplist, err)
			if err == nil {
				return r.trace(host, qtype, NewUpstream(iplist)...)
			}
			e = err
		}
		return nil, e
	}
	msg, err := r.exchange(host, qtype, upstreams...)
	if err != nil {
		return msg, err
	}
	if msg.Authoritative {
		if qtype == dns.TypeA {
			if cname, _ := filterCNAME(msg, nil); cname != "" {
				return r.trace(cname, qtype)
			}
		}
		r.cache.Set(reqkey.String(), msg)
		return msg, err
	}
	var e error
	helper.ShuffleSlice(msg.Ns)
	for _, rr := range msg.Ns {
		ns, ok := rr.(*dns.NS)
		if ok {
			iplist, err := r.LookupA(ns.Ns)
			// fmt.Println(ns.Ns, iplist, err)
			if err == nil {
				return r.trace(host, qtype, NewUpstream(iplist)...)
			}
			e = err
		}
	}
	return nil, e
}

// exchangeWithCache
func (r *Resolver) exchangeWithCache(host string, qtype uint16, upstream ...Upstream) (*dns.Msg, bool, error) {
	var hitCache bool
	reqkey := reqKey{host, qtype}
	msg, err, _ := r.singleflight.Do(reqkey.String(), func() (*dns.Msg, error) {
		if msg, cached := r.cache.Get(reqkey.String()); cached {
			hitCache = true
			return msg, nil
		}
		rsp, err := r.exchange(host, qtype, upstream...)
		if err != nil {
			return nil, err
		}
		r.cache.Set(reqkey.String(), rsp)
		return rsp, err
	})
	return msg, hitCache, err
}

func (r *Resolver) exchange(host string, qtype uint16, upstream ...Upstream) (*dns.Msg, error) {
	var errs error
	for i := 0; i < r.Retry(); i++ {
		if len(upstream) == 0 {
			return nil, ErrNoUpstream
		}
		u := r.Upstream.lb.Select(upstream)
		rsp, err := exchangeFrom(host, qtype, u.Protocol(), u.Addr(), r.DialTimeout())
		// log.Println(host, qtype, u.Addr(), err)
		if err != nil {
			errs = errors.Join(errs, err)
			u.MarkAvailable(false)
			continue
		}
		if rsp.Rcode == dns.RcodeRefused {
			errs = errors.Join(errs, ErrRefused)
			u.MarkAvailable(false)
			continue
		}
		u.MarkAvailable(true)
		if IsNotFound(rsp) {
			return rsp, nil
		}
		return rsp, nil
	}
	return nil, errs
}

type reqKey struct {
	host  string
	qtype uint16
}

func (r reqKey) String() string {
	return fmt.Sprintf("%s|%d", r.host, r.qtype)
}
