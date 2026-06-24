package fastdialer

import (
	"context"
	"errors"
	"net"
	"sync"
	"testing"

	"github.com/lixiangzhong/fastresolver/v2"
	"github.com/miekg/dns"
)

type fakeResolver struct {
	mu          sync.Mutex
	lookupCount int
	qtype       uint16
	response    fastresolver.DNSRR
	err         error
}

func (f *fakeResolver) Lookup(ctx context.Context, name string, qtype uint16) (fastresolver.DNSRR, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.lookupCount++
	if f.qtype != 0 && qtype != f.qtype {
		return fastresolver.DNSRR{}, errors.New("unexpected query type")
	}
	return f.response, f.err
}

func TestResolveDialAddressSkipsResolverForIPLiteral(t *testing.T) {
	resolver := &fakeResolver{}
	dialer := &Dialer{Resolver: resolver}

	address, err := dialer.resolveDialAddress(context.Background(), "tcp", net.JoinHostPort("127.0.0.1", "80"))
	if err != nil {
		t.Fatalf("resolve dial address: %v", err)
	}

	if address != "127.0.0.1:80" {
		t.Fatalf("address = %q, want %q", address, "127.0.0.1:80")
	}
	if resolver.lookupCount != 0 {
		t.Fatalf("lookup count = %d, want 0", resolver.lookupCount)
	}
}

func TestResolveDialAddressUsesARecordForHostname(t *testing.T) {
	resolver := &fakeResolver{
		qtype:    dns.TypeA,
		response: fastresolver.DNSRR{A: []string{"192.0.2.10"}},
	}
	dialer := &Dialer{Resolver: resolver}

	address, err := dialer.resolveDialAddress(context.Background(), "tcp", net.JoinHostPort("example.com", "443"))
	if err != nil {
		t.Fatalf("resolve dial address: %v", err)
	}

	if address != "192.0.2.10:443" {
		t.Fatalf("address = %q, want %q", address, "192.0.2.10:443")
	}
	if resolver.lookupCount != 1 {
		t.Fatalf("lookup count = %d, want 1", resolver.lookupCount)
	}
}

func TestResolveDialAddressUsesAAAARecordForIPv6Network(t *testing.T) {
	resolver := &fakeResolver{
		qtype:    dns.TypeAAAA,
		response: fastresolver.DNSRR{AAAA: []string{"2001:db8::10"}},
	}
	dialer := &Dialer{Resolver: resolver}

	address, err := dialer.resolveDialAddress(context.Background(), "tcp6", net.JoinHostPort("example.com", "443"))
	if err != nil {
		t.Fatalf("resolve dial address: %v", err)
	}

	if address != "[2001:db8::10]:443" {
		t.Fatalf("address = %q, want %q", address, "[2001:db8::10]:443")
	}
	if resolver.lookupCount != 1 {
		t.Fatalf("lookup count = %d, want 1", resolver.lookupCount)
	}
}

func TestResolveDialAddressReturnsErrorWithoutARecord(t *testing.T) {
	dialer := &Dialer{Resolver: &fakeResolver{}}

	_, err := dialer.resolveDialAddress(context.Background(), "tcp", net.JoinHostPort("example.com", "443"))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestResolverFallbackReusesDefaultResolver(t *testing.T) {
	dialer := &Dialer{}

	firstResolver := dialer.resolver()
	secondResolver := dialer.resolver()

	if firstResolver == nil {
		t.Fatal("first resolver is nil")
	}
	if firstResolver != secondResolver {
		t.Fatal("resolver fallback should reuse initialized resolver")
	}
}

func TestNetDialerFallbackDoesNotMutateDialer(t *testing.T) {
	dialer := &Dialer{}

	firstDialer := dialer.netDialer()
	secondDialer := dialer.netDialer()

	if firstDialer == nil {
		t.Fatal("first net dialer is nil")
	}
	if secondDialer == nil {
		t.Fatal("second dialer is nil")
	}
	if dialer.Dialer != nil {
		t.Fatal("net dialer fallback should not mutate zero-value dialer")
	}
}
