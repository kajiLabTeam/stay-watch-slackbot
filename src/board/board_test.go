package board

import (
	"testing"
	"time"
)

type item struct {
	name  string
	score float64
}

func names(xs []item) string {
	s := ""
	for i, x := range xs {
		if i > 0 {
			s += ","
		}
		s += x.name
	}
	return s
}

func TestTop(t *testing.T) {
	xs := []item{{"a", 0.2}, {"b", 0.6}, {"c", 0.04}, {"d", 0.6}, {"e", 0.3}, {"f", 0}}
	score := func(x item) float64 { return x.score }
	if got := names(Top(xs, score, 3, 0.05)); got != "b,d,e" {
		t.Errorf("top 3 = %s, want b,d,e (ties keep order, c is under the floor)", got)
	}
	if got := names(Top(xs, score, 10, 0.05)); got != "b,d,e,a" {
		t.Errorf("all above floor = %s", got)
	}
	if got := names(Top(xs, score, 3, 0)); got != "b,d,e" {
		t.Errorf("floor 0 = %s", got)
	}
	if got := Top(xs, score, 3, 0.9); len(got) != 0 {
		t.Errorf("nothing above 0.9: %v", got)
	}
	if got := names(Top([]item{{"z", 0}}, score, 3, 0)); got != "" {
		t.Errorf("a zero score is never shown: %s", got)
	}
}

func TestLikely(t *testing.T) {
	xs := []item{{"a", 0.4}, {"b", 0.9}, {"c", 0.5}, {"d", 0.7}}
	if got := names(Likely(xs, func(x item) float64 { return x.score }, 0.5)); got != "b,d,c" {
		t.Errorf("likely = %s, want b,d,c", got)
	}
}

func TestKindOf(t *testing.T) {
	for name, want := range map[string]Kind{"遊び": KindPlay, "Switch": KindDigital, "ボドゲ": KindAnalog, "その他": KindNone} {
		if got := KindOf(name); got != want {
			t.Errorf("KindOf(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestScheduleWeekday(t *testing.T) {
	jst := time.FixedZone("JST", 9*60*60)
	wed := time.Date(2026, 12, 23, 10, 0, 0, 0, jst)
	sat := time.Date(2026, 12, 26, 10, 0, 0, 0, jst)
	cases := []struct {
		param string
		now   time.Time
		want  time.Weekday
		err   bool
	}{
		{"", wed, time.Wednesday, false},
		{"", sat, time.Monday, false},
		{"0", wed, time.Monday, false},
		{"4", wed, time.Friday, false},
		{"5", wed, 0, true},
		{"-1", wed, 0, true},
		{"x", wed, 0, true},
	}
	for _, c := range cases {
		got, err := ScheduleWeekday(c.param, c.now)
		if (err != nil) != c.err || (!c.err && got != c.want) {
			t.Errorf("ScheduleWeekday(%q, %v) = %v, %v", c.param, c.now.Weekday(), got, err)
		}
	}
}
