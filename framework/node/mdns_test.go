package node

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/zeroconf/v2"
)

// fakeInterfaces makes mDNS run on these interfaces, by name, until the
// test ends.
func fakeInterfaces(t *testing.T, names ...string) {
	t.Helper()
	old := mdnsInterfaces
	t.Cleanup(func() { mdnsInterfaces = old })
	mdnsInterfaces = func() []net.Interface {
		var out []net.Interface
		for i, n := range names {
			out = append(out, net.Interface{Index: i + 1, Name: n, Flags: net.FlagUp | net.FlagMulticast})
		}
		return out
	}
}

type fakeResponder struct {
	iface, instance string
	ips, txt        []string
	stuck           chan struct{} // Shutdown waits for it, if not nil
	stopped         chan struct{}
}

func (r *fakeResponder) Shutdown() {
	if r.stuck != nil {
		<-r.stuck
	}
	close(r.stopped)
}

// fakeResponders records the responders started, stuck on the interfaces
// named, until the test ends.
func fakeResponders(t *testing.T, stuckOn ...string) *[]*fakeResponder {
	t.Helper()
	old := respondOn
	release := make(chan struct{})
	t.Cleanup(func() { respondOn = old; close(release) })
	var mu sync.Mutex
	var rs []*fakeResponder
	respondOn = func(iface net.Interface, instance, _ string, ips, txt []string) (responder, error) {
		mu.Lock()
		defer mu.Unlock()
		r := &fakeResponder{iface: iface.Name, instance: instance, ips: ips, txt: txt, stopped: make(chan struct{})}
		for _, s := range stuckOn {
			if s == iface.Name {
				r.stuck = release
			}
		}
		rs = append(rs, r)
		return r, nil
	}
	return &rs
}

// The bug this design fixes: one socket for every interface, so a write
// blocked on one silenced the node on all of them. Each interface gets a
// responder of its own, announcing the same node.
func TestANodeIsAnnouncedOnEachInterfaceApart(t *testing.T) {
	fakeInterfaces(t, "lo0", "en0", "bridge100")
	rs := fakeResponders(t)
	n := open(t, t.TempDir())
	if err := n.Announce("_ybtb-test._udp"); err != nil {
		t.Fatal(err)
	}
	if len(*rs) != 3 {
		t.Fatalf("%d responders, want one per interface (3)", len(*rs))
	}
	first := (*rs)[0]
	if len(first.txt) == 0 || !strings.HasPrefix(first.txt[0], dnsaddrPrefix) || !strings.Contains(first.txt[0], n.ID()) {
		t.Errorf("TXT %q: want dnsaddr records naming the node", first.txt)
	}
	if len(first.ips) == 0 || first.ips[0] != "127.0.0.1" {
		t.Errorf("ips %q: want the node's address", first.ips)
	}
	for i, r := range *rs {
		if r.iface != fmt.Sprint([]string{"lo0", "en0", "bridge100"}[i]) {
			t.Errorf("responder %d on %s", i, r.iface)
		}
		if r.instance != first.instance || strings.Join(r.txt, " ") != strings.Join(first.txt, " ") {
			t.Errorf("%s announces %s %q, %s announces %s %q: want one node", r.iface, r.instance, r.txt, first.iface, first.instance, first.txt)
		}
	}
}

func TestStoppingAnAnnouncementIsNotHeldByAStuckInterface(t *testing.T) {
	fakeInterfaces(t, "en0", "bridge100")
	rs := fakeResponders(t, "bridge100")
	n := open(t, t.TempDir())
	a, err := n.announce("_ybtb-test._udp")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	a.Close()
	if took := time.Since(start); took > mdnsStop+time.Second {
		t.Errorf("closing took %v, want at most about %v", took, mdnsStop)
	}
	select {
	case <-(*rs)[0].stopped:
	default:
		t.Error("en0's responder was not stopped")
	}
}

// A browse stuck on one interface (its query write blocked: it never
// returns, never closes its channel) must not keep the others' finds from
// being reported.
func TestDiscoveryGoesOnPastAStuckInterface(t *testing.T) {
	fakeInterfaces(t, "bridge100", "en0")
	other := open(t, t.TempDir())
	info, err := other.AddrInfo()
	if err != nil {
		t.Fatal(err)
	}
	addrs, err := peer.AddrInfoToP2pAddrs(&info)
	if err != nil {
		t.Fatal(err)
	}
	var txt []string
	for _, a := range addrs {
		txt = append(txt, dnsaddrPrefix+a.String())
	}
	release := make(chan struct{})
	old := browseOn
	t.Cleanup(func() { browseOn = old; close(release) })
	browseOn = func(ctx context.Context, iface net.Interface, _ string, ch chan<- *zeroconf.ServiceEntry) error {
		if iface.Name == "bridge100" {
			<-release // stuck for good, as zeroconf was
			return nil
		}
		ch <- &zeroconf.ServiceEntry{Text: txt}
		<-ctx.Done()
		close(ch)
		return nil
	}
	n := open(t, t.TempDir())
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	seen := make(chan struct{})
	var once sync.Once
	done := make(chan struct{})
	go func() {
		defer close(done)
		n.Discover(ctx, "_ybtb-test._udp", func(p peer.AddrInfo) {
			if p.ID.String() == other.ID() {
				once.Do(func() { close(seen) })
			}
		})
	}()
	select {
	case <-seen:
	case <-ctx.Done():
		t.Error("the node found on en0 was never reported")
	}
	cancel()
	<-done // Discover returns with an interface still stuck
}

// stressEnv runs the real-mDNS stress test; programs it starts see it set
// to "child".
const stressEnv = "YBTB_MDNS_STRESS"

// stressPrograms is how many programs announce and browse at once. With
// one socket for every interface, about one in three missed each other on
// a Mac with virtual machine bridges.
const stressPrograms = 12

// TestManyNearbyProgramsFindEachOther is the original failure: many
// programs on one computer, each announcing and browsing at once over real
// mDNS. Run it on a computer with many interfaces (virtual machines,
// VPNs): YBTB_MDNS_STRESS=1 go test -run ManyNearby ./framework/node/
func TestManyNearbyProgramsFindEachOther(t *testing.T) {
	if os.Getenv(stressEnv) != "1" {
		t.Skip("set " + stressEnv + "=1 to run real mDNS in many programs at once")
	}
	var wg sync.WaitGroup
	failed := make(chan string, stressPrograms)
	for i := range stressPrograms {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cmd := exec.Command(os.Args[0], "-test.run", "^TestNearbyNodesFindEachOther$", "-test.count", "1")
			cmd.Env = append(os.Environ(), stressEnv+"=child")
			if out, err := cmd.CombinedOutput(); err != nil {
				failed <- fmt.Sprintf("program %d: %v\n%s", i, err, out)
			}
		}()
	}
	wg.Wait()
	close(failed)
	n := 0
	for f := range failed {
		n++
		t.Log(f)
	}
	if n > 0 {
		t.Errorf("%d of %d programs did not find each other's node", n, stressPrograms)
	}
}
