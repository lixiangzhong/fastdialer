package mem

import (
	"time"

	lru "github.com/hashicorp/golang-lru/v2"
	"github.com/lixiangzhong/fastdialer/fastresolver/cache"
	"github.com/miekg/dns"
)

var _ cache.Cache = (*LRU)(nil)

type LRU struct {
	store *lru.Cache[string, LRUItem[*dns.Msg]]
}

// Get implements cache.Cache.
func (l *LRU) Get(key string) (*dns.Msg, bool) {
	v, ok := l.store.Get(key)
	if !ok {
		return nil, false
	}
	if time.Now().Unix() > v.Expire {
		l.store.Remove(key)
		return nil, false
	}
	return v.Data, true
}

// Set implements cache.Cache.
func (l *LRU) Set(key string, val *dns.Msg) {
	l.store.Add(key, LRUItem[*dns.Msg]{
		Data:   val,
		Expire: time.Now().Unix() + 300,
	})
}

func NewLRU() *LRU {
	cache, err := lru.New[string, LRUItem[*dns.Msg]](3 * 10000)
	if err != nil {
		panic("lru.New")
	}
	return &LRU{
		store: cache,
	}
}

type LRUItem[T any] struct {
	Data   T
	Expire int64
}
