package view

import "time"

// StrQualityFell is what the screen shows, once, when Quality has dropped
// the larger picture (architecture 6.2).
const StrQualityFell = "畫面太吃力，已改為省電畫質（Esc 選單可改回）"

// Quality decides the automatic fall from the larger picture (k = 2) to
// the smaller one (k = 1), from the time between Draws: when at least
// QualitySlowShare of the Draw intervals of the last QualityWindow were
// over QualitySlow. It falls once per app run (the screen keeps one
// Quality for the run) and never comes back by itself; the player can
// choose the larger picture again in the Esc menu.
//
// It is a pure decision on the measured times, so it is tested without a
// screen; the screen applies it (SetDetail) and shows StrQualityFell.
//
// The window is kept in QualityBuckets slots of equal time, so a Draw
// costs a few additions and nothing is allocated. An interval longer than
// QualityGap (the window hidden, the app paused, a match loading) is not
// slowness: it is skipped. Intervals measured at k = 1, or before the
// window has been watched for its whole length, decide nothing.
type Quality struct {
	fell     bool
	have     bool
	last     time.Duration // the previous Draw
	start    time.Duration // when watching at k = 2 began
	slot     int64         // the bucket index of the newest Draw
	all      [QualityBuckets]uint16
	slow     [QualityBuckets]uint16
	sumAll   int
	sumSlow  int
	watching bool
}

// NewClock starts over with a new time base (a new match's screen counts
// its own times from 0): the next Draw only sets the base, and the window
// is emptied when watching begins again. A fall already made stays made.
func (q *Quality) NewClock() { q.have, q.watching = false, false }

// Fell is whether the fall has happened in this run.
func (q *Quality) Fell() bool { return q.fell }

// Draw notes a Draw at now, drawn at picture size detail (1 or 2). It
// returns true exactly once: on the Draw after which the screen should fall
// to k = 1 and say StrQualityFell.
func (q *Quality) Draw(now time.Duration, detail int) bool {
	if q.fell {
		return false
	}
	if detail < 2 {
		q.have, q.watching = false, false // the smaller picture: nothing to fall from
		return false
	}
	if !q.have {
		q.have, q.last = true, now
		return false
	}
	dt := now - q.last
	q.last = now
	if dt <= 0 || dt > QualityGap {
		return false
	}
	if !q.watching {
		q.clear(now)
	}
	q.add(now, dt > QualitySlow)
	if now-q.start < QualityWindow || q.sumAll == 0 {
		return false
	}
	if float64(q.sumSlow) >= QualitySlowShare*float64(q.sumAll) {
		q.fell = true
		return true
	}
	return false
}

// clear empties the window and starts watching at now.
func (q *Quality) clear(now time.Duration) {
	q.all, q.slow = [QualityBuckets]uint16{}, [QualityBuckets]uint16{}
	q.sumAll, q.sumSlow = 0, 0
	q.start, q.slot, q.watching = now, int64(now/qualityBucket), true
}

// add counts one interval ending at now, first emptying the buckets the
// window has moved past.
func (q *Quality) add(now time.Duration, slow bool) {
	s := int64(now / qualityBucket)
	q.slot = max(q.slot, s-QualityBuckets) // a long jump: every bucket is out
	for ; q.slot < s; q.slot++ {
		i := int((q.slot + 1) % QualityBuckets)
		q.sumAll -= int(q.all[i])
		q.sumSlow -= int(q.slow[i])
		q.all[i], q.slow[i] = 0, 0
	}
	i := int(s % QualityBuckets)
	q.all[i]++
	q.sumAll++
	if slow {
		q.slow[i]++
		q.sumSlow++
	}
}

// qualityBucket is the time one bucket of the window covers.
const qualityBucket = QualityWindow / QualityBuckets
