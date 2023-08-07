package fastresolver

import "github.com/lixiangzhong/fastdialer/helper"

type LoadBalance interface {
	Select(upstreams []Upstream) Upstream
}

var _ LoadBalance = &randomSelecter{}

type randomSelecter struct{}

// Select implements LoadBalance
func (*randomSelecter) Select(upstreams []Upstream) Upstream {
	available := make([]int, 0, len(upstreams))
	for i, v := range upstreams {
		if !v.Available() {
			continue
		}
		available = append(available, i)
	}
	if len(available) == 0 {
		return helper.RandOne(upstreams)
	}
	return upstreams[helper.RandOne(available)]
}
