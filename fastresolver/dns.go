package fastresolver

import (
	"errors"
	"time"

	"github.com/lixiangzhong/fastdialer/helper"
	"github.com/miekg/dns"
)

func exchange(conn *dns.Conn, host string, typ uint16) (*dns.Msg, error) {
	m := new(dns.Msg)
	m.Id = dns.Id()
	m.Question = make([]dns.Question, 1)
	m.RecursionDesired = true
	m.Question[0] = dns.Question{
		Name:   dns.Fqdn(host),
		Qtype:  typ,
		Qclass: dns.ClassINET,
	}
	c := new(dns.Client)
	c.ReadTimeout = defaultReadTimeout
	c.WriteTimeout = defaultWriteTimeout
	rsp, _, err := c.ExchangeWithConn(m, conn)
	return rsp, err
}

func exchangeFrom(qname string, qtype uint16, network, address string, timeout time.Duration) (*dns.Msg, error) {
	conn, err := dns.DialTimeout(network, address, timeout)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	return exchange(conn, qname, qtype)
}

func filterAnswer[T any](msg *dns.Msg, err error) ([]T, error) {
	if err != nil {
		return nil, err
	}
	if msg == nil {
		return nil, errors.New("empty response")
	}
	result := make([]T, 0, len(msg.Answer))
	for _, rr := range msg.Answer {
		if val, ok := rr.(T); ok {
			result = append(result, val)
		}
	}
	return result, nil
}

func filterA(msg *dns.Msg, err error) ([]string, error) {
	answer, err := filterAnswer[*dns.A](msg, err)
	if err != nil {
		return nil, err
	}
	return helper.Map(answer, func(v *dns.A) string { return v.A.String() }), nil
}

func filterNs(msg *dns.Msg, err error) ([]string, error) {
	answer, err := filterAnswer[*dns.NS](msg, err)
	if err != nil {
		return nil, err
	}
	return helper.Map(answer, func(v *dns.NS) string { return v.Ns }), nil
}

func filterCNAME(msg *dns.Msg, err error) (string, error) {
	answer, err := filterAnswer[*dns.CNAME](msg, err)
	if err != nil {
		return "", err
	}
	for _, v := range answer {
		return v.Target, nil
	}
	return "", errors.New("cname not found")
}
