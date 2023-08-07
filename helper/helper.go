package helper

import (
	"errors"
	"math/rand"
	"net"
	"strings"
	"time"

	"golang.org/x/net/publicsuffix"
)

func TLDPlusOne(name string) string {
	domain, err := publicsuffix.EffectiveTLDPlusOne(strings.TrimSuffix(name, "."))
	if err != nil {
		return name
	}
	return domain
}

func ShuffleSlice[T any](s []T) {
	rand.Shuffle(len(s), func(i, j int) {
		s[i], s[j] = s[j], s[i]
	})
}

func RandOne[T any](s []T) T {
	n := len(s)
	switch n {
	case 0:
		return *new(T)
	case 1:
		return s[0]
	default:
		r := rand.New(rand.NewSource(time.Now().UnixNano()))
		return s[r.Intn(n)]
	}
}

func IsTimeout(err error) bool {
	if err == nil {
		return false
	}
	var netErr *net.OpError
	if errors.As(err, &netErr) {
		return netErr.Timeout()
	}
	return false
}

func IsRefused(err error) bool {
	if err == nil {
		return false
	}
	netErr := &net.OpError{}
	if errors.As(err, &netErr) {
		s := netErr.Err.Error()
		if strings.Contains(s, "connection reset by peer") {
			return true
		}
		if strings.Contains(s, "connection refused") {
			return true
		}
	}
	return false
}

func Map[T, R any](s []T, f func(T) R) []R {
	result := make([]R, 0, len(s))
	for _, v := range s {
		result = append(result, f(v))
	}
	return result
}
