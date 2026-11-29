package netplay

import (
	"errors"
	"fmt"
	"net"
)

var errNoIPv4 = errors.New("netplay: no IPv4 address")

func localIPv4() (string, error) {
	ifs, err := net.Interfaces()
	if err != nil {
		return "", fmt.Errorf("netplay: list interfaces: %w", err)
	}
	var cands []net.IP
	for _, ifc := range ifs {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := ifc.Addrs()
		if err != nil {
			continue // one broken interface should not hide the others
		}
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok {
				cands = append(cands, n.IP)
			}
		}
	}
	return pickIPv4(cands)
}

// ipRank orders candidates: lower is better, -1 means unusable.
func ipRank(ip net.IP) int {
	v4 := ip.To4()
	switch {
	case v4 == nil || v4.IsLoopback() || v4.IsUnspecified():
		return -1
	case v4[0] == 192 && v4[1] == 168:
		return 0
	case v4[0] == 10:
		return 1
	case v4[0] == 172 && v4[1]&0xf0 == 16:
		return 2
	case v4.IsLinkLocalUnicast():
		return 4
	}
	return 3
}

// pickIPv4 returns the best-ranked address, the first one on ties.
func pickIPv4(ips []net.IP) (string, error) {
	best, bestRank := "", -1
	for _, ip := range ips {
		r := ipRank(ip)
		if r < 0 || (bestRank >= 0 && r >= bestRank) {
			continue
		}
		best, bestRank = ip.To4().String(), r
	}
	if bestRank < 0 {
		return "", errNoIPv4
	}
	return best, nil
}
