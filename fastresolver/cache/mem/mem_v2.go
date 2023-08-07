package mem

import (
	"context"
	"log"
	"time"

	"github.com/allegro/bigcache/v3"
	"github.com/lixiangzhong/fastdialer/fastresolver/cache"
	"github.com/miekg/dns"
)

var _ cache.Cache = (*Mem)(nil)

func New() *Mem {
	cfg := bigcache.DefaultConfig(time.Minute)
	cfg.HardMaxCacheSize = 2048
	cache, err := bigcache.New(context.Background(), cfg)
	if err != nil {
		log.Fatal(err)
	}
	return &Mem{
		store: cache,
	}
}

type Mem struct {
	store *bigcache.BigCache
}

// Get implements cache.Cache.
func (m *Mem) Get(key string) (*dns.Msg, bool) {
	b, err := m.store.Get(key)
	if err != nil {
		return nil, false
	}
	msg := new(dns.Msg)
	err = msg.Unpack(b)
	return msg, err == nil
}

// Set implements cache.Cache.
func (m *Mem) Set(key string, val *dns.Msg) {
	b, err := val.Pack()
	if err != nil {
		return
	}
	m.store.Set(key, b)
}
