// Command netbench measures the LAN play link (internal/netplay) at 60
// updates a second over plain TCP and over libp2p (TCP or QUIC), with the
// real dodgeball state driven by the AI [spec P1].
//
//	netbench local  [-transport all|tcp|p2p-tcp|p2p-quic] [-guests 13] [-delay 5ms] [-secs 30]
//	netbench host   -transport T [-listen ADDR] [-guests N] [-secs 30]
//	netbench guests -transport T -connect ADDR [-n N]
//
// local runs the host in this process and the guests in a child process, so
// the host's CPU is measured alone, and joins both logs for the latency.
// host and guests are for two machines (e.g. over Wi-Fi); they report the
// update intervals, gaps and disconnects but not the latency (no shared clock).
package main

import (
	"bufio"
	"context"
	"encoding/csv"
	"errors"
	"flag"
	"fmt"
	"math/rand/v2"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	libp2pquic "github.com/libp2p/go-libp2p/p2p/transport/quic"
	"github.com/libp2p/go-libp2p/p2p/transport/tcp"

	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/ai"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/lobby"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/netplay"
	"github.com/kaobei-alabo/you-be-the-ball/games/dodgeball/internal/sim"
)

var transports = []string{"tcp", "p2p-tcp", "p2p-quic"}

// gapThreshold is a pause in updates worth counting: a player notices it.
const gapThreshold = 200 * time.Millisecond

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	fs := flag.NewFlagSet(os.Args[1], flag.ExitOnError)
	transport := fs.String("transport", "all", "tcp, p2p-tcp, p2p-quic (local also takes all)")
	guests := fs.Int("guests", 13, "guests the host waits for")
	n := fs.Int("n", 1, "guests: connections to open from this machine")
	delay := fs.Duration("delay", 0, "added one-way delay on every write (local default: 5ms)")
	secs := fs.Int("secs", 30, "measured seconds once every guest has joined")
	listen := fs.String("listen", "", "host: listen address (default: all interfaces, random port)")
	connect := fs.String("connect", "", "guests: the address the host printed")
	recvLog := fs.String("recvlog", "", "guests: write guest,seq,unix-ns per update here")
	_ = fs.Parse(os.Args[2:])
	delaySet := false
	fs.Visit(func(f *flag.Flag) { delaySet = delaySet || f.Name == "delay" })
	if os.Args[1] == "local" && !delaySet {
		*delay = 5 * time.Millisecond
	}
	var err error
	switch os.Args[1] {
	case "local":
		list := transports
		if *transport != "all" {
			list = []string{*transport}
		}
		for _, t := range list {
			if err = runLocal(t, *guests, *delay, *secs); err != nil {
				break
			}
		}
	case "host":
		var r hostResult
		if r, err = runHost(*transport, *listen, *guests, 0, false, *secs, func(addr string) {
			fmt.Printf("Host ready. On the other machine:\n  netbench guests -transport %s -connect '%s' -n N\n", *transport, addr)
		}); err == nil {
			r.print()
		}
	case "guests":
		var rs []guestResult
		if rs, err = runGuests(*transport, *connect, *n, *delay, *recvLog); err == nil {
			printGuests(rs)
		}
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "netbench:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: netbench local|host|guests [flags]; see the package comment")
	os.Exit(2)
}

// ---- transports ----------------------------------------------------------

// newPeer starts a libp2p host for one transport, listening on loopback or
// the given multiaddr.
func newPeer(transport, listen string) (host.Host, error) {
	opts := []libp2p.Option{libp2p.DisableRelay()}
	switch transport {
	case "p2p-tcp":
		if listen == "" {
			listen = "/ip4/0.0.0.0/tcp/0"
		}
		opts = append(opts, libp2p.Transport(tcp.NewTCPTransport))
	case "p2p-quic":
		if listen == "" {
			listen = "/ip4/0.0.0.0/udp/0/quic-v1"
		}
		opts = append(opts, libp2p.Transport(libp2pquic.NewTransport))
	default:
		return nil, fmt.Errorf("unknown transport %q", transport)
	}
	return libp2p.New(append(opts, libp2p.ListenAddrStrings(listen))...)
}

// dialString is what a guest passes to -connect: ip:port for TCP, a full
// multiaddr with /p2p/ for libp2p. Loopback is preferred for local runs.
func dialString(h host.Host, local bool) string {
	addrs := h.Addrs()
	pick := addrs[0]
	for _, a := range addrs {
		isLoop := strings.HasPrefix(a.String(), "/ip4/127.")
		if isLoop == local {
			pick = a
			break
		}
	}
	return pick.String() + "/p2p/" + h.ID().String()
}

// ---- delay and byte count ------------------------------------------------

// linkConn delays every write by delay (one way, order kept, without slowing
// the writer) and counts the bytes written.
type linkConn struct {
	net.Conn
	delay time.Duration
	sent  *atomic.Int64

	mu      sync.Mutex
	cond    *sync.Cond
	queue   []pending
	err     error
	closing bool
	drained chan struct{} // closed when pump has written everything queued
}

type pending struct {
	due  time.Time
	data []byte
}

func wrap(c net.Conn, delay time.Duration, sent *atomic.Int64) net.Conn {
	l := &linkConn{Conn: c, delay: delay, sent: sent, drained: make(chan struct{})}
	l.cond = sync.NewCond(&l.mu)
	if delay > 0 {
		go l.pump()
	}
	return l
}

func (l *linkConn) Write(b []byte) (int, error) {
	l.sent.Add(int64(len(b)))
	if l.delay == 0 {
		return l.Conn.Write(b)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.err != nil {
		return 0, l.err
	}
	l.queue = append(l.queue, pending{time.Now().Add(l.delay), slices.Clone(b)})
	l.cond.Signal()
	return len(b), nil
}

func (l *linkConn) pump() {
	defer close(l.drained)
	for {
		l.mu.Lock()
		for len(l.queue) == 0 && !l.closing {
			l.cond.Wait()
		}
		if len(l.queue) == 0 {
			l.mu.Unlock()
			return
		}
		p := l.queue[0]
		l.queue = l.queue[1:]
		l.mu.Unlock()
		time.Sleep(time.Until(p.due))
		if _, err := l.Conn.Write(p.data); err != nil {
			l.mu.Lock()
			l.err = err
			l.mu.Unlock()
			return
		}
	}
}

// Close delivers what is still in flight (as a real link would), then closes.
func (l *linkConn) Close() error {
	l.mu.Lock()
	l.closing = true
	l.cond.Broadcast()
	l.mu.Unlock()
	if l.delay > 0 {
		select {
		case <-l.drained:
		case <-time.After(time.Second):
		}
	}
	return l.Conn.Close()
}

type wrapListener struct {
	net.Listener
	delay time.Duration
	sent  *atomic.Int64
}

func (w wrapListener) Accept() (net.Conn, error) {
	c, err := w.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return wrap(c, w.delay, w.sent), nil
}

// ---- host ----------------------------------------------------------------

type hostResult struct {
	transport      string
	guests, left   int
	ticks          int
	wall, cpu      time.Duration
	bytes          int64
	sendNs         []int64 // by Seq
	measuredFirst  uint64  // first Seq of the measured window
	measuredLast   uint64
	inputsReceived int // guest inputs taken, one per guest per tick
}

func (r hostResult) print() {
	fmt.Printf("host  %-9s %d guests, %d ticks in %s: CPU %.1f%% of a core, sent %.0f KB/s, %d left early, %d guest-ticks of input\n",
		r.transport, r.guests, r.ticks, r.wall.Round(time.Millisecond),
		100*r.cpu.Seconds()/r.wall.Seconds(), float64(r.bytes)/1024/r.wall.Seconds(), r.left, r.inputsReceived)
}

func cpuTime() time.Duration {
	var ru syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
	return time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
}

// runHost serves a room, waits for want guests, then broadcasts the AI's
// match at 60 Hz for secs and closes the room.
func runHost(transport, listen string, want int, delay time.Duration, local bool, secs int, ready func(addr string)) (hostResult, error) {
	r := hostResult{transport: transport, guests: want}
	var sent atomic.Int64
	var ln net.Listener
	var addr string
	if transport == "tcp" {
		if listen == "" {
			listen = ":0"
		}
		l, err := net.Listen("tcp", listen)
		if err != nil {
			return r, err
		}
		ip := "127.0.0.1"
		if !local {
			if lan, err := netplay.LocalIPv4(); err == nil {
				ip = lan
			}
		}
		ln, addr = l, net.JoinHostPort(ip, strconv.Itoa(l.Addr().(*net.TCPAddr).Port))
	} else {
		h, err := newPeer(transport, listen)
		if err != nil {
			return r, err
		}
		defer h.Close()
		ln, addr = netplay.ListenP2P(h), dialString(h, local)
	}
	nh, err := netplay.Listen(netplay.HostConfig{Listener: wrapListener{ln, delay, &sent}, Broadcast: "-"})
	if err != nil {
		return r, err
	}
	defer nh.Close()
	ready(addr)

	m := newMatchDriver(want)
	tick := time.NewTicker(time.Second / sim.TPS)
	defer tick.Stop()
	var start time.Time
	var cpu0 time.Duration
	var bytes0 int64
	joined, next := 0, lobby.Host+1
	r.sendNs = make([]int64, 1, (secs+60)*sim.TPS)
	waitUntil := time.Now().Add(60 * time.Second)
	for range tick.C {
		for _, msg := range nh.Poll() {
			switch msg.Kind {
			case netplay.MsgJoin:
				nh.Welcome(msg.Guest, next)
				next++
				joined++
			case netplay.MsgLeave:
				if !start.IsZero() {
					r.left++
				}
			}
		}
		r.inputsReceived += len(nh.Inputs())
		u := m.step()
		r.sendNs = append(r.sendNs, time.Now().UnixNano())
		nh.Broadcast(u) // Seq = len(sendNs)-1
		switch {
		case start.IsZero() && joined >= want:
			start, cpu0, bytes0 = time.Now(), cpuTime(), sent.Load()
			r.measuredFirst = uint64(len(r.sendNs))
		case start.IsZero() && time.Now().After(waitUntil):
			return r, fmt.Errorf("only %d of %d guests joined in 60 s", joined, want)
		case !start.IsZero():
			r.ticks++
			if time.Since(start) >= time.Duration(secs)*time.Second {
				r.wall, r.cpu, r.bytes = time.Since(start), cpuTime()-cpu0, sent.Load()-bytes0
				r.measuredLast = uint64(len(r.sendNs) - 1)
				return r, nil
			}
		}
	}
	return r, nil
}

// matchDriver plays the dodgeball sim with AI for every actor, as a host
// with want guests would broadcast it, restarting when a match ends.
type matchDriver struct {
	guests int
	seed   uint64
	state  sim.State
	brains []*ai.Brain
	chars  []string
}

func newMatchDriver(guests int) *matchDriver {
	m := &matchDriver{guests: guests}
	m.restart()
	return m
}

func (m *matchDriver) restart() {
	m.seed++
	roles := []sim.Role{sim.RoleBoss}
	for range max(m.guests+1, lobby.MinPlayers) {
		roles = append(roles, sim.RoleEmployee)
	}
	s, err := sim.New(sim.Setup{Seed: m.seed, Roles: roles, P1: 1, Rules: sim.DefaultRules()})
	if err != nil {
		panic(err)
	}
	m.state = s
	m.brains = make([]*ai.Brain, len(roles))
	m.chars = make([]string, len(roles))
	for i := range m.brains {
		m.brains[i] = ai.New(sim.ActorID(i), m.seed*100+uint64(i))
		m.chars[i] = fmt.Sprintf("char-%02d", i)
	}
}

func (m *matchDriver) step() netplay.Update {
	if m.state.Phase == sim.PhaseOver {
		m.restart()
	}
	in := make([]sim.Input, len(m.brains))
	for i, b := range m.brains {
		in[i] = b.Next(m.state)
	}
	var evs []sim.Event
	m.state, evs = sim.Step(m.state, sim.Frame{Inputs: in})
	seats := []netplay.Seat{{Actor: 1, Player: lobby.Host}}
	for i := range m.guests {
		seats = append(seats, netplay.Seat{Actor: sim.ActorID(i + 2), Player: lobby.PlayerNo(i + 2)})
	}
	return netplay.Update{Screen: netplay.ScreenPlay, Match: &netplay.MatchView{State: m.state, Events: evs, Chars: m.chars, Seats: seats}}
}

// ---- guests --------------------------------------------------------------

type guestResult struct {
	id        int
	received  int
	missed    int             // Seqs the host's coalescing skipped
	intervals []time.Duration // between consecutive updates
	gaps      int             // intervals over gapThreshold
	recv      [][2]int64      // seq, unix ns
	lost      error           // the link failed before the host closed the room
}

func runGuests(transport, connect string, n int, delay time.Duration, recvLog string) ([]guestResult, error) {
	if connect == "" {
		return nil, errors.New("guests: -connect is required")
	}
	ctx := context.Background()
	gs := make([]*netplay.Guest, n)
	for i := range gs {
		c, err := dialOne(ctx, transport, connect)
		if err != nil {
			return nil, err
		}
		if gs[i], err = netplay.Join(ctx, wrap(c, delay, new(atomic.Int64))); err != nil {
			return nil, fmt.Errorf("guest %d join: %w", i, err)
		}
	}
	rs := make([]guestResult, n)
	var wg sync.WaitGroup
	for i, g := range gs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rs[i] = follow(i, g)
		}()
	}
	wg.Wait()
	if recvLog != "" {
		if err := writeRecv(recvLog, rs); err != nil {
			return rs, err
		}
	}
	return rs, nil
}

func dialOne(ctx context.Context, transport, connect string) (net.Conn, error) {
	if transport == "tcp" {
		var d net.Dialer
		return d.DialContext(ctx, "tcp", connect)
	}
	h, err := newPeer(transport, "")
	if err != nil {
		return nil, err
	}
	to, err := peer.AddrInfoFromString(connect)
	if err != nil {
		return nil, fmt.Errorf("bad -connect %q: %w", connect, err)
	}
	return netplay.DialP2P(ctx, h, *to)
}

// follow polls a guest every millisecond, as a fast game loop would, while
// pressing random keys, until the room closes or the link fails.
func follow(id int, g *netplay.Guest) guestResult {
	r := guestResult{id: id}
	rng := rand.New(rand.NewPCG(uint64(id), 7))
	var last time.Time
	var lastSeq uint64
	nextKey, nextFrame := time.Now(), time.Now()
	var keys sim.Input
	for {
		now := time.Now()
		for _, u := range g.Updates() {
			if lastSeq != 0 && u.Seq > lastSeq+1 {
				r.missed += int(u.Seq - lastSeq - 1)
			}
			if !last.IsZero() {
				d := now.Sub(last)
				r.intervals = append(r.intervals, d)
				if d > gapThreshold {
					r.gaps++
				}
			}
			last, lastSeq = now, u.Seq
			r.received++
			r.recv = append(r.recv, [2]int64{int64(u.Seq), now.UnixNano()})
		}
		if now.After(nextFrame) { // one input per frame, as a game loop sends them
			if now.After(nextKey) {
				keys = sim.Input{Left: rng.IntN(2) == 0, Right: rng.IntN(2) == 0, Fire: rng.IntN(4) == 0}
				nextKey = now.Add(200 * time.Millisecond)
			}
			g.SendInput(keys)
			nextFrame = now.Add(time.Second / sim.TPS)
		}
		if err := g.Err(); err != nil {
			var rej netplay.RejectError
			if !errors.As(err, &rej) || rej.Reason != netplay.ReasonHostClosed {
				r.lost = err
			}
			_ = g.Close()
			return r
		}
		time.Sleep(time.Millisecond)
	}
}

func writeRecv(path string, rs []guestResult) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(f)
	for _, r := range rs {
		for _, x := range r.recv {
			fmt.Fprintf(w, "%d,%d,%d\n", r.id, x[0], x[1])
		}
	}
	if err := w.Flush(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// ---- local: host here, guests in a child process -------------------------

func runLocal(transport string, guests int, delay time.Duration, secs int) error {
	dir, err := os.MkdirTemp("", "netbench")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	logPath := filepath.Join(dir, "recv.csv")
	self, err := os.Executable()
	if err != nil {
		return err
	}
	var child *exec.Cmd
	childErr := make(chan error, 1)
	r, err := runHost(transport, "", guests, delay, true, secs, func(addr string) {
		child = exec.Command(self, "guests", "-transport", transport, "-connect", addr,
			"-n", strconv.Itoa(guests), "-recvlog", logPath, "-delay", delay.String())
		child.Stderr = os.Stderr
		out, err := os.Create(filepath.Join(dir, "guests.txt"))
		if err != nil {
			childErr <- err
			return
		}
		child.Stdout = out
		if err := child.Start(); err != nil {
			childErr <- err
			return
		}
		go func() { childErr <- child.Wait() }()
	})
	if err != nil {
		return err
	}
	// runHost closed the room on return; the guests exit once they see it.
	if err := <-childErr; err != nil {
		return fmt.Errorf("guests process: %w", err)
	}
	lat, err := latencies(logPath, r)
	if err != nil {
		return err
	}
	fmt.Printf("\n== %s, %d guests, %s one-way delay, %ds\n", transport, guests, delay, secs)
	r.print()
	out, _ := os.ReadFile(filepath.Join(dir, "guests.txt"))
	fmt.Print(string(out))
	fmt.Printf("latency  host send -> guest sees: p50 %s  p99 %s  max %s (%d samples)\n",
		pct(lat, 50), pct(lat, 99), pct(lat, 100), len(lat))
	return nil
}

// latencies joins the guests' receive log with the host's send times, over
// the measured window only.
func latencies(path string, r hostResult) ([]time.Duration, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	var out []time.Duration
	for _, row := range rows {
		seq, _ := strconv.ParseUint(row[1], 10, 64)
		ns, _ := strconv.ParseInt(row[2], 10, 64)
		if seq < r.measuredFirst || seq > r.measuredLast || int(seq) >= len(r.sendNs) {
			continue
		}
		out = append(out, time.Duration(ns-r.sendNs[seq]))
	}
	return out, nil
}

// ---- report --------------------------------------------------------------

func pct(ds []time.Duration, p int) time.Duration {
	if len(ds) == 0 {
		return 0
	}
	s := slices.Clone(ds)
	slices.Sort(s)
	i := (len(s) - 1) * p / 100
	return s[i].Round(100 * time.Microsecond)
}

func printGuests(rs []guestResult) {
	var all []time.Duration
	received, missed, gaps, lost := 0, 0, 0, 0
	for _, r := range rs {
		all = append(all, r.intervals...)
		received += r.received
		missed += r.missed
		gaps += r.gaps
		if r.lost != nil {
			lost++
			fmt.Printf("guest %d lost the link: %v\n", r.id, r.lost)
		}
	}
	fmt.Printf("guests %d: %d updates, %d skipped by coalescing, interval p50 %s p99 %s max %s, %d gaps > %s, %d disconnected\n",
		len(rs), received, missed, pct(all, 50), pct(all, 99), pct(all, 100), gaps, gapThreshold, lost)
}
