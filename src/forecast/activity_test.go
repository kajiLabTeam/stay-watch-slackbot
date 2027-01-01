package forecast

import (
	"math"
	"testing"
	"time"

	"github.com/kajiLabTeam/stay-watch-predict/days"
	"github.com/kajiLabTeam/stay-watch-predict/session"
)

var jst = time.FixedZone("JST", 9*60*60)

func at(d time.Time, h, m int) time.Time {
	return time.Date(d.Year(), d.Month(), d.Day(), h, m, 0, 0, jst)
}

// Wednesdays 15:00–16:30 for 12 weeks; the log of today must not count.
func wednesdays() ([]session.Log, time.Time) {
	first := days.Date(2026, 9, 2)
	var ls []session.Log
	for w := range 12 {
		d := first.AddDate(0, 0, 7*w)
		ls = append(ls, session.Log{Time: at(d, 15, 0), Status: session.Start}, session.Log{Time: at(d, 16, 30), Status: session.End})
	}
	today := first.AddDate(0, 0, 84)
	ls = append(ls, session.Log{Time: at(today, 9, 0), Status: session.Start})
	return ls, today
}

func TestActivityRegular(t *testing.T) {
	ls, today := wednesdays()
	a := Activity([][]session.Log{ls}, nil, today, time.Wednesday, DefaultOptions)
	// 12 週すべて。重み（半減期 15 週）の合計 W ≈ 9.5 で、r = (W + 0.5) / (W + 2.5) ≈ 0.83
	if a.Occurrence < 0.8 || a.Occurrence >= 1 {
		t.Fatalf("occurrence = %v", a.Occurrence)
	}
	if a.Ongoing[15] < 0.6 || a.Ongoing[16] < 0.3 || a.Ongoing[18] > 0.01 || a.Ongoing[9] > 0.01 {
		t.Errorf("ongoing 9/15/16/18 = %v %v %v %v", a.Ongoing[9], a.Ongoing[15], a.Ongoing[16], a.Ongoing[18])
	}
	// 開始はすべて 15 時台。なめらかにする（σ の下限 45 分）ので 16 時台にも少し広がるが、15 時台より小さい
	if a.Start[15] < 0.35 || a.Start[16] >= a.Start[15] {
		t.Errorf("start 15/16 = %v %v", a.Start[15], a.Start[16])
	}
	if a.End[16] < 0.4 || a.End[14] > 0.05 {
		t.Errorf("end 14/16 = %v %v", a.End[14], a.End[16])
	}
	var sum float64
	for _, v := range a.Start {
		sum += v
	}
	if sum > a.Occurrence+1e-9 {
		t.Errorf("start probabilities sum %v exceeds occurrence %v", sum, a.Occurrence)
	}
}

// Several sessions on one day: the smoothed hourly values stay probabilities (0 to 1).
func TestManySessionsPerDayStayProbabilities(t *testing.T) {
	first := days.Date(2026, 9, 2)
	var ls []session.Log
	for w := range 8 {
		d := first.AddDate(0, 0, 7*w)
		for _, h := range []int{13, 14, 15} {
			ls = append(ls, session.Log{Time: at(d, h, 0), Status: session.Start}, session.Log{Time: at(d, h, 40), Status: session.End})
		}
	}
	a := Activity([][]session.Log{ls}, nil, first.AddDate(0, 0, 56), time.Wednesday, DefaultOptions)
	for h, v := range a.Ongoing {
		if v < 0 || v > 1 {
			t.Fatalf("ongoing[%d] = %v", h, v)
		}
	}
	if a.Ongoing[14] < a.Ongoing[10] {
		t.Errorf("ongoing at 14 (%v) should exceed 10 (%v)", a.Ongoing[14], a.Ongoing[10])
	}
}

func TestClosedDaysAreNotAbsences(t *testing.T) {
	ls, today := wednesdays()
	var kept []session.Log
	gone := days.NewSet(days.Date(2026, 9, 9), days.Date(2026, 9, 16))
	for _, l := range ls {
		if !gone.Has(l.Time) {
			kept = append(kept, l)
		}
	}
	all := Activity([][]session.Log{kept}, nil, today, time.Wednesday, DefaultOptions)
	withClosed := Activity([][]session.Log{kept}, func(d time.Time) bool { return !gone.Has(d) }, today, time.Wednesday, DefaultOptions)
	if withClosed.Occurrence <= all.Occurrence {
		t.Errorf("closed days should not lower the rate: %v <= %v", withClosed.Occurrence, all.Occurrence)
	}
}

// A group counts a day once even when two member activities happen.
func TestGroupMergesMembers(t *testing.T) {
	ls, today := wednesdays()
	var other []session.Log
	for _, l := range ls {
		if l.Status == session.Start && l.Time.Hour() == 15 {
			other = append(other, session.Log{Time: l.Time.Add(30 * time.Minute), Status: session.Start}, session.Log{Time: l.Time.Add(3 * time.Hour), Status: session.End})
		}
	}
	single := Activity([][]session.Log{ls}, nil, today, time.Wednesday, DefaultOptions)
	group := Activity([][]session.Log{ls, other}, nil, today, time.Wednesday, DefaultOptions)
	if math.Abs(group.Occurrence-single.Occurrence) > 1e-12 {
		t.Errorf("same days, same occurrence: %v vs %v", group.Occurrence, single.Occurrence)
	}
	// 単独は 15:00〜16:30、グループはもう一方と合わせて 15:00〜18:00
	if group.Ongoing[17] <= single.Ongoing[17] {
		t.Errorf("the group runs longer: %v <= %v", group.Ongoing[17], single.Ongoing[17])
	}
}

func TestOtherWeekdayAndNoLogs(t *testing.T) {
	ls, today := wednesdays()
	a := Activity([][]session.Log{ls}, nil, today, time.Monday, DefaultOptions)
	if a.Occurrence > 0.2 {
		t.Errorf("Monday occurrence = %v", a.Occurrence)
	}
	for _, v := range a.Ongoing {
		if v != 0 {
			t.Fatal("never on Monday: ongoing should be 0")
		}
	}
	if b := Activity(nil, nil, today, time.Monday, DefaultOptions); b.Occurrence != 0 || len(b.Ongoing) != Hours {
		t.Errorf("no logs: %+v", b)
	}
}
