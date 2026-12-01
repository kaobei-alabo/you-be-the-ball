package netplay

import (
	"context"
	"net"
	"strconv"
	"testing"
	"time"
)

func TestDialWaitsBoundedByTimeout(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() { // accept but never answer
		c, err := ln.Accept()
		if err == nil {
			defer c.Close()
			time.Sleep(3 * tune.timeout)
		}
	}()
	start := time.Now()
	if _, err := Dial(context.Background(), ln.Addr().String()); err == nil {
		t.Fatal("Dial succeeded against a mute host")
	}
	if el := time.Since(start); el > 2*tune.timeout {
		t.Fatalf("Dial took %v, want about %v", el, tune.timeout)
	}
}

func TestDialHonoursContext(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := Dial(ctx, ln.Addr().String()); err == nil {
		t.Fatal("Dial succeeded")
	}
	if el := time.Since(start); el > tune.timeout/2 {
		t.Fatalf("Dial ignored ctx: took %v", el)
	}
}

func TestDialRefused(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	if _, err := Dial(context.Background(), addr); err == nil {
		t.Fatal("Dial to a closed port succeeded")
	}
}

func TestDialAddr(t *testing.T) {
	def := ":" + strconv.Itoa(Port)
	tests := []struct{ in, want string }{
		{"192.168.1.5", "192.168.1.5" + def},
		{"192.168.1.5:9000", "192.168.1.5:9000"},
		{" 10.0.0.2 ", "10.0.0.2" + def},
		{"::1", "[::1]" + def},
		{"[::1]:7", "[::1]:7"},
	}
	for _, tt := range tests {
		if got := dialAddr(tt.in); got != tt.want {
			t.Errorf("dialAddr(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
