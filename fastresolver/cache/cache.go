package cache

import (
	"github.com/miekg/dns"
)

type Cache interface {
	Set(string, *dns.Msg)
	Get(string) (*dns.Msg, bool)
}

var _ Cache = (*None)(nil)

type None struct{}

// Get implements Cache
func (*None) Get(string) (*dns.Msg, bool) {
	return nil, false
}

// Set implements Cache
func (*None) Set(string, *dns.Msg) {
}
