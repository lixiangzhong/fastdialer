package fastdialer

import (
	"context"
	"errors"
	"net"
	"sync"
	"time"

	"github.com/lixiangzhong/fastresolver/v2"
)

const (
	// defaultDialTimeout 是默认 TCP/UDP 连接超时时间。
	defaultDialTimeout = 7 * time.Second

	// defaultDialRaceDelay 是多个候选 IP 之间错峰发起拨号的间隔。
	defaultDialRaceDelay = 50 * time.Millisecond
)

// Dialer 在拨号前使用 fastresolver 解析域名 A/AAAA 记录。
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
	return newDefaultNetDialer()
}

// resolver 返回可用的域名解析器。
func (d *Dialer) resolver() fastresolver.ILookup {
	if d.Resolver != nil {
		return d.Resolver
	}
	return getDefaultResolver()
}

// newDefaultNetDialer 创建默认的底层 net.Dialer，地址竞速由本包在解析后控制。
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

type dialResult struct {
	conn net.Conn
	err  error
}

// dial 解析目标地址后委托底层 net.Dialer 建立连接。
func (d *Dialer) dial(ctx context.Context, network, address string) (net.Conn, error) {
	dialAddresses, err := d.resolveDialAddresses(ctx, network, address)
	if err != nil {
		return nil, err
	}
	if len(dialAddresses) == 1 {
		return d.netDialer().DialContext(ctx, network, dialAddresses[0])
	}

	return d.raceDial(ctx, network, dialAddresses)
}

// raceDial 对多个候选地址错峰拨号，返回最先成功建立的连接。
func (d *Dialer) raceDial(ctx context.Context, network string, dialAddresses []string) (net.Conn, error) {
	dialCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	resultCh := make(chan dialResult, len(dialAddresses))
	netDialer := d.netDialer()

	var waitGroup sync.WaitGroup
	for addressIndex, dialAddress := range dialAddresses {
		addressIndex := addressIndex
		dialAddress := dialAddress
		waitGroup.Go(func() {
			dialAfterDelay(dialCtx, addressIndex)
			conn, err := netDialer.DialContext(dialCtx, network, dialAddress)
			sendDialResult(dialCtx, resultCh, dialResult{conn: conn, err: err})
		})
	}

	// 等待所有拨号完成后关闭结果通道，让失败路径能完整收集错误。
	go func() {
		waitGroup.Wait()
		close(resultCh)
	}()

	var errs []error
	for result := range resultCh {
		if result.err != nil {
			errs = append(errs, result.err)
			continue
		}

		cancel()
		go closeUnusedDialResults(resultCh)
		return result.conn, nil
	}
	return nil, errors.Join(errs...)
}

// dialAfterDelay 按候选地址序号错峰发起拨号，降低并发拨号的额外开销。
func dialAfterDelay(ctx context.Context, addressIndex int) {
	if addressIndex == 0 {
		return
	}

	delayTimer := time.NewTimer(time.Duration(addressIndex) * defaultDialRaceDelay)
	defer delayTimer.Stop()

	select {
	case <-ctx.Done():
	case <-delayTimer.C:
	}
}

// sendDialResult 发送拨号结果；若已有连接胜出，则关闭当前成功连接避免泄漏。
func sendDialResult(ctx context.Context, resultCh chan<- dialResult, result dialResult) {
	if result.conn != nil && ctx.Err() != nil {
		result.conn.Close()
		return
	}

	select {
	case <-ctx.Done():
		if result.conn != nil {
			result.conn.Close()
		}
	case resultCh <- result:
	}
}

// closeUnusedDialResults 关闭竞速失败但已经建立成功的连接。
func closeUnusedDialResults(resultCh <-chan dialResult) {
	for result := range resultCh {
		if result.conn != nil {
			result.conn.Close()
		}
	}
}
