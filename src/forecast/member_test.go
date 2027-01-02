package forecast

import (
	"testing"

	"github.com/kajiLabTeam/stay-watch-predict/score"
)

func TestInterp(t *testing.T) {
	pts := make([]float64, 144)
	for i := range pts {
		pts[i] = float64(i) / 143
	}
	f := Interp(pts)
	if f(0) != 0 || f(15) != (pts[1]+pts[2])/2 {
		t.Errorf("interp: %v %v", f(0), f(15))
	}
	if f(1440) != 1 {
		t.Errorf("end of day: %v", f(1440))
	}
	if Interp(nil) != nil {
		t.Error("nil points give a nil CDF")
	}
}

func TestMemberState(t *testing.T) {
	low, high := 0.05, 0.5
	left := 780.0
	cases := []struct {
		p    PersonToday
		want score.State
	}{
		{PersonToday{InRoom: true, Arrived: true}, score.InRoom},
		{PersonToday{Arrived: true, LeftAt: &left}, score.SteppedOut},
		{PersonToday{Remaining: &low}, score.NotComing},
		{PersonToday{Remaining: &high}, score.NotArrived},
	}
	for _, c := range cases {
		if got := Member(c.p, 800, 0.1).State; got != c.want {
			t.Errorf("%+v: got %v, want %v", c.p, got, c.want)
		}
	}
	back := 0.7
	if m := Member(PersonToday{Arrived: true, LeftAt: &left, Return: &back}, 800, 0.1); m.Return != 0.7 {
		t.Errorf("return = %v, want the backend's 0.7", m.Return)
	}
	if m := Member(PersonToday{Arrived: true, LeftAt: &left}, 800, 0.1); m.Return != 0.2 {
		t.Errorf("return without the backend's value = %v, want the prior mean 0.2", m.Return)
	}
}
