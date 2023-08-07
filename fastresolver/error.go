package fastresolver

import (
	"errors"

	"github.com/miekg/dns"
)

// var _ error = &NetError{}

var (
	// nxdomain = errors.New("nxdomain")
	// notfound = errors.New("no such host")
	ErrRefused = errors.New("rcode refused")
)

// type NetError struct {
// 	Err       error
// 	Name      string
// 	Server    string
// 	IsTimeout bool
// 	IsRefused bool
// }

// // Error implements error
// func (e *NetError) Error() string {
// 	if e == nil {
// 		return "<nil>"
// 	}
// 	s := "lookup " + e.Name
// 	if e.Server != "" {
// 		s += " on " + e.Server
// 	}
// 	s += ": " + e.Err.Error()
// 	return s
// }

// // Timeout reports whether this error represents a timeout.
// func (e *NetError) Timeout() bool {
// 	return e.IsTimeout || helper.IsTimeout(e.Err)
// }

// // Refused reports whether this error represents a refused.
// func (e *NetError) Refused() bool {
// 	return e.IsRefused || helper.IsRefused(e.Err)
// }

// // Unwrap implements errors.Unwrap.
// func (e *NetError) Unwrap() error {
// 	return e.Err
// }

// func makeNetError(raddr string, rsp *dns.Msg, err error) (*dns.Msg, error) {
// 	if err == nil {
// 		return rsp, nil
// 	}
// 	if rsp == nil {
// 		return nil, &NetError{
// 			Err:       err,
// 			Server:    raddr,
// 			IsTimeout: helper.IsTimeout(err),
// 			IsRefused: helper.IsRefused(err),
// 		}
// 	}
// 	return rsp, &NetError{
// 		Err:       err,
// 		Name:      rsp.Question[0].Name,
// 		Server:    raddr,
// 		IsTimeout: helper.IsTimeout(err),
// 		IsRefused: helper.IsRefused(err) || rsp.Rcode == dns.RcodeRefused,
// 	}
// }

// IsNotFound 返回是否无解析 (无域名或无解析)
func IsNotFound(rsp *dns.Msg) bool {
	if rsp == nil {
		return false
	}
	if rsp.Rcode == dns.RcodeNameError { //nxdomain
		return true
	}
	qtype := rsp.Question[0].Qtype
	if qtype != dns.TypeSOA && len(rsp.Answer) == 0 {
		for _, v := range rsp.Ns {
			if _, ok := v.(*dns.SOA); ok {
				return true
			}
		}
	}
	return false
}

// func IsHijacked(rsp *dns.Msg) bool {
// 	if rsp == nil {
// 		return false
// 	}
// 	qtype := rsp.Question[0].Qtype
// 	if qtype != dns.TypeA && len(rsp.Answer) == 1 {
// 		for _, v := range rsp.Answer {
// 			if _, ok := v.(*dns.A); ok {
// 				return true
// 			}
// 		}
// 	}
// 	return false
// }

// var _ error = &ResolverError{}

// type ResolverError struct {
// 	Name       string
// 	Server     string
// 	IsNxDomain bool
// 	IsHijacked bool
// 	IsNotFound bool
// }

// // Error implements error
// func (e *ResolverError) Error() string {
// 	if e == nil {
// 		return "<nil>"
// 	}
// 	s := "lookup " + e.Name
// 	if e.IsNxDomain {
// 		s += ": NXDOMAIN"
// 	}
// 	if e.IsHijacked {
// 		s += ": Hijacked"
// 	}
// 	if e.IsNotFound {
// 		s += ": Not Such Host"
// 	}
// 	return s
// }

// func makeResolverError(rsp *dns.Msg, err error) (*dns.Msg, error) {
// 	if rsp != nil && err == nil {
// 		qname := rsp.Question[0].Name
// 		if IsNotFound(rsp) {
// 			return rsp, &ResolverError{
// 				Name:       qname,
// 				IsNxDomain: rsp.Rcode == dns.RcodeNameError,
// 				IsNotFound: true,
// 			}
// 		}
// 		if IsHijacked(rsp) {
// 			return rsp, &ResolverError{
// 				Name:       qname,
// 				IsHijacked: true,
// 			}
// 		}
// 	}
// 	return rsp, err
// }
