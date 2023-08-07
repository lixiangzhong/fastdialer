package helper

import (
	"net"
	"net/netip"
	"strconv"
	"strings"
)

func LookupIPPort(host string) ([]string, uint16, error) {
	result := make([]string, 0, 1)
	if addr, err := netip.ParseAddr(host); err == nil {
		result = append(result, addr.String())
		return result, 53, nil
	}
	host, port, err := net.SplitHostPort(host)
	if err == nil {
		Port, err := strconv.Atoi(port)
		if err != nil {
			return nil, 0, err
		}
		if addr, err := netip.ParseAddr(host); err == nil {
			return []string{addr.String()}, uint16(Port), nil
		}
		iplist, err := net.LookupIP(host)
		if err != nil {
			return nil, uint16(Port), err
		}
		for _, ip := range iplist {
			result = append(result, ip.String())
		}
		return result, uint16(Port), nil
	}
	if strings.Contains(err.Error(), "missing port in address") {
		hosts, err := net.LookupIP(host)
		if err != nil {
			return nil, 0, err
		}
		for _, ip := range hosts {
			result = append(result, ip.String())
		}
		return result, 53, nil
	}
	return nil, 0, err
}
