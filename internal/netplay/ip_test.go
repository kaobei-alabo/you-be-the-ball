package netplay

import (
	"net"
	"testing"
)

func ips(s ...string) []net.IP {
	out := make([]net.IP, len(s))
	for i, a := range s {
		out[i] = net.ParseIP(a)
	}
	return out
}

func TestPickIPv4(t *testing.T) {
	tests := []struct {
		name string
		in   []net.IP
		want string
		ok   bool
	}{
		{"none", nil, "", false},
		{"loopback only", ips("127.0.0.1"), "", false},
		{"ipv6 only", ips("fe80::1"), "", false},
		{"prefers 192.168", ips("8.8.8.8", "10.0.0.3", "192.168.1.23"), "192.168.1.23", true},
		{"then 10/8", ips("172.20.0.1", "10.0.0.3"), "10.0.0.3", true},
		{"then 172.16/12", ips("8.8.4.4", "172.31.9.9"), "172.31.9.9", true},
		{"172.32 is public", ips("172.32.0.1", "172.16.0.1"), "172.16.0.1", true},
		{"public fallback", ips("127.0.0.1", "8.8.8.8"), "8.8.8.8", true},
		{"first of a rank", ips("192.168.0.2", "192.168.0.3"), "192.168.0.2", true},
		{"link-local last", ips("169.254.1.1", "8.8.8.8"), "8.8.8.8", true},
	}
	for _, tt := range tests {
		got, err := pickIPv4(tt.in)
		if (err == nil) != tt.ok || got != tt.want {
			t.Errorf("%s: got %q, %v; want %q ok=%v", tt.name, got, err, tt.want, tt.ok)
		}
	}
}

func TestLocalIPv4DoesNotPanic(t *testing.T) {
	if ip, err := LocalIPv4(); err == nil && net.ParseIP(ip).To4() == nil {
		t.Fatalf("LocalIPv4 = %q, not IPv4", ip)
	}
}
