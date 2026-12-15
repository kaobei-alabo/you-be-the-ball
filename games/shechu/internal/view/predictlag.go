package view

import "time"

// heldLog is what the player held and since when: a ring of the last
// HeldLogLen changes of direction. It is long enough to cover PredictMaxTks
// of the most restless fingers, and fixed, so At never allocates.
type heldLog struct {
	d    [HeldLogLen]Dir8
	t    [HeldLogLen]time.Duration
	head int // slot of the newest change
	n    int
}

// add notes that d is held at now; only a change is kept.
func (l *heldLog) add(d Dir8, now time.Duration) {
	if l.n > 0 && l.d[l.head] == d {
		return
	}
	l.head = (l.head + 1) % HeldLogLen
	l.n = min(l.n+1, HeldLogLen)
	l.d[l.head], l.t[l.head] = d, now
}

// at is the direction held at time t. Before the log begins it is the
// oldest direction logged (a key held since before the first frame).
func (l *heldLog) at(t time.Duration) Dir8 {
	if l.n == 0 {
		return DirNone
	}
	i := l.head
	for k := 0; k < l.n-1 && l.t[i] > t; k++ {
		i = (i - 1 + HeldLogLen) % HeldLogLen
	}
	return l.d[i]
}

// lagMeter measures how long a new direction takes to show in the
// pictures: from the frame it was first held to the arrival of the first
// picture in which the 社畜 faces it and walks (the host turns a walking
// 社畜 to the way it walks). That is the time the keys spend on the wire
// and in the host's frame and the guest's buffer, all the predictor has
// to cover. Samples are averaged, so one late picture moves it a little.
type lagMeter struct {
	ticks   float64 // the estimate
	sampled bool
	want    Dir8 // the direction waiting to be seen, or DirNone
	since   time.Duration
	facing  uint8 // the previous picture's facing
	moved   bool  // whether the previous picture had moved
}

func (m *lagMeter) reset() { *m = lagMeter{ticks: LagStartTks, want: DirNone} }

// pressed notes a change of the held direction at now.
func (m *lagMeter) pressed(d Dir8, now time.Duration) {
	m.want, m.since = d, now
}

// picture notes a picture arriving at now in which the 社畜 faces facing
// and has (or has not) moved since the one before.
func (m *lagMeter) picture(facing uint8, moved bool, now time.Duration) {
	fresh := uint8(m.want) != m.facing || !m.moved
	if m.want != DirNone && moved && uint8(m.want) == facing && fresh {
		m.sample(float64(now-m.since) / float64(time.Second) * tps)
		m.want = DirNone
	}
	if m.want != DirNone && now-m.since > ticksDur(2*PredictMaxTks) {
		m.want = DirNone // never seen (walking into a wall, turned by a swing): no sample
	}
	m.facing, m.moved = facing, moved
}

// sample takes one measured lag in ticks into the estimate.
func (m *lagMeter) sample(ticks float64) {
	ticks = min(max(ticks, LagMinTks), PredictMaxTks)
	if !m.sampled {
		m.ticks, m.sampled = ticks, true
		return
	}
	m.ticks += (ticks - m.ticks) * LagBlend
}

// arrivals steadies when pictures arrive. The host makes one every tick,
// exactly; the wire and the guest's buffer add a delay that jitters. A
// picture that arrives late is older than its arrival says, so the
// predictor would walk it on too little and the drawn 社畜 would stutter
// with every burst. So a picture's arrival is taken as its tick's time plus
// the least delay seen lately: the least creeps up by ArriveCreep a
// picture, so a link that slows is followed, and a delay more than
// ArriveReset over it (a pause, a stall) starts it again.
type arrivals struct {
	have bool
	off  time.Duration // the least delay: arrival − the tick's time
}

// of is when the picture of tick is taken to have arrived, given it
// arrived at now; never later than now.
func (a *arrivals) of(tick uint32, now time.Duration) time.Duration {
	d := now - ticksDur(float64(tick))
	switch {
	case !a.have || d > a.off+ArriveReset:
		a.have, a.off = true, d
	default:
		a.off = min(a.off+ArriveCreep, d)
	}
	return min(ticksDur(float64(tick))+a.off, now)
}
