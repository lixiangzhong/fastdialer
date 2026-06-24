package fastdialer

import (
	"sync"
	"time"

	"github.com/lixiangzhong/fastresolver/v2"
)

const (
	// defaultResolverCacheSize 是默认 resolver 的 DNS 缓存容量。
	defaultResolverCacheSize = 50000

	// defaultResolverCacheTTL 是默认 resolver 的 DNS 缓存兜底 TTL。
	defaultResolverCacheTTL = time.Minute

	// defaultResolverSocketTimeout 是单个上游 DNS socket 请求的默认超时时间。
	defaultResolverSocketTimeout = 800 * time.Millisecond

	// defaultResolverLookupTimeout 是默认 resolver 单次解析链路的整体超时时间。
	defaultResolverLookupTimeout = 2 * time.Second

	// defaultResolverRateLimitQPS 是每个上游 DNS resolver 的默认 QPS 限速。
	defaultResolverRateLimitQPS = 100

	// defaultResolverFailureThreshold 是每个上游 DNS resolver 的默认熔断失败阈值。
	defaultResolverFailureThreshold = 100

	// defaultResolverRetryCount 是默认 resolver 链路的失败重试次数。
	defaultResolverRetryCount = 3
)

// defaultResolverServers 是默认使用的公共 DNS 上游列表。
var defaultResolverServers = []string{
	"114.114.114.114",
	"114.114.115.115",
	"223.5.5.5",
	"223.6.6.6",
	"119.29.29.29",
	"1.0.0.1",
	"1.1.1.1",
	"134.195.4.2",
	"149.112.112.112",
	"159.89.120.99",
	"185.228.168.9",
	"185.228.169.9",
	"195.46.39.39",
	"195.46.39.40",
	"205.171.2.65",
	"205.171.3.65",
	"208.67.220.220",
	"208.67.222.222",
	"216.146.35.35",
	"216.146.36.36",
	"64.6.64.6",
	"64.6.65.6",
	"74.82.42.42",
	"76.76.10.0",
	"76.76.2.0",
	"77.88.8.1",
	"77.88.8.8",
	"8.20.247.20",
	"8.26.56.26",
	"8.8.4.4",
	"8.8.8.8",
	"84.200.69.80",
	"84.200.70.40",
	"89.233.43.71",
	"9.9.9.9",
	"91.239.100.100",
}

var (
	// defaultResolverOnce 保证默认 resolver 只初始化一次。
	defaultResolverOnce sync.Once
	// cachedDefaultResolver 是包级别缓存的默认 resolver，所有 Dialer 实例共享。
	cachedDefaultResolver fastresolver.ILookup
)

// getDefaultResolver 返回包级别缓存的默认 resolver。
func getDefaultResolver() fastresolver.ILookup {
	defaultResolverOnce.Do(func() {
		cachedDefaultResolver = newDefaultResolver()
	})
	return cachedDefaultResolver
}

// newDefaultResolver 按 fastresolver 默认链路显式组装一个新的 resolver。
// 外部应通过 getDefaultResolver 获取缓存的单例。
func newDefaultResolver() fastresolver.ILookup {
	resolvers := make([]fastresolver.ILookup, 0, len(defaultResolverServers))
	for _, server := range defaultResolverServers {
		resolver, err := fastresolver.NewResolverWithTimeout(server, defaultResolverSocketTimeout)
		if err != nil {
			continue
		}

		// 每个上游独立限速和熔断，再交给负载均衡器选择。
		var lookup fastresolver.ILookup = resolver
		lookup = fastresolver.NewRateLimitResolver(lookup, defaultResolverRateLimitQPS)
		lookup = fastresolver.NewCircuitBreakerResolver(lookup, defaultResolverFailureThreshold)
		resolvers = append(resolvers, lookup)
	}

	base := fastresolver.NewLoadBalanceResolver(fastresolver.NewRandomBalancer(), resolvers...)
	return fastresolver.NewCustomResolverFromBase(
		base,
		fastresolver.WithTimeoutResolver(defaultResolverLookupTimeout),
		fastresolver.WithFollowCname(),
		fastresolver.WithCacheResolver(fastresolver.NewLRU(defaultResolverCacheSize, defaultResolverCacheTTL)),
		fastresolver.WithRetry(defaultResolverRetryCount),
	)
}
