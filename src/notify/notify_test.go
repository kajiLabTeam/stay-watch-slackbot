package notify

import (
	"strings"
	"testing"
	"time"
)

func hours(m map[int]float64) []float64 {
	s := make([]float64, 24)
	for h, v := range m {
		s[h] = v
	}
	return s
}

func TestBestRange(t *testing.T) {
	s := hours(map[int]float64{15: 0.4, 16: 0.6, 17: 0.7, 18: 0.3, 20: 0.55})
	start, end, max, ok := BestRange(s, 0.5)
	if !ok || start != 16 || end != 18 || max != 0.7 {
		t.Errorf("got %d〜%d max %v ok %v; want 16〜18 0.7", start, end, max, ok)
	}
	if _, _, _, ok := BestRange(s, 0.8); ok {
		t.Error("max 0.7 is below 0.8")
	}
	if _, _, _, ok := BestRange(make([]float64, 24), 0); ok {
		t.Error("all zero: nothing to send even with threshold 0")
	}
	// The range may reach the ends of the day.
	if start, end, _, ok := BestRange(hours(map[int]float64{22: 0.6, 23: 0.9}), 0.5); !ok || start != 22 || end != 24 {
		t.Errorf("late: %d〜%d", start, end)
	}
}

func member(id uint, name string, presence map[int]float64) Member {
	return Member{ID: id, Name: name, Presence: hours(presence)}
}

func TestChoosePicksTheBestPerUser(t *testing.T) {
	cands := []Candidate{
		{Name: "カタン", Scores: hours(map[int]float64{16: 0.6}), Interested: []Member{
			member(1, "a", map[int]float64{16: 0.9}), member(2, "b", map[int]float64{16: 0.7})}},
		{Name: "遊び", Scores: hours(map[int]float64{14: 0.8, 15: 0.7}), Interested: []Member{
			member(2, "b", map[int]float64{14: 0.6}), member(3, "c", map[int]float64{15: 0.8})}},
		{Name: "人狼", Scores: hours(map[int]float64{19: 0.4}), Interested: []Member{member(4, "d", nil)}},
	}
	got := Choose(cands, 0.5, 0.5)
	want := []struct {
		id   uint
		name string
		with string
	}{
		{1, "カタン", "b"}, // b is likely at 16 時
		{2, "遊び", "c"},  // 遊び (0.8) beats カタン (0.6) for b
		{3, "遊び", "b"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, w := range want {
		g := got[i]
		if g.UserID != w.id || g.Name != w.name || strings.Join(g.With, ",") != w.with {
			t.Errorf("%d: got %+v, want %+v", i, g, w)
		}
	}
	if got[1].Start != 14 || got[1].End != 16 {
		t.Errorf("遊び range = %d〜%d", got[1].Start, got[1].End)
	}
}

func TestCompanionsExcludeSelfAndUnlikely(t *testing.T) {
	ms := []Member{
		member(1, "self", map[int]float64{16: 1}),
		member(2, "late", map[int]float64{17: 0.6}), // likely only in the second hour of the range
		member(3, "best", map[int]float64{16: 0.9}),
		member(4, "unlikely", map[int]float64{16: 0.4}),
		member(5, "outside", map[int]float64{19: 0.9}),
	}
	if got := strings.Join(companions(ms, 1, 16, 18, 0.5), ","); got != "best,late" {
		t.Errorf("got %q, want best,late", got)
	}
}

func TestChooseKeepsTheFirstOnTie(t *testing.T) {
	cands := []Candidate{
		{Name: "カタン", Scores: hours(map[int]float64{16: 0.6}), Interested: []Member{member(1, "a", nil)}},
		{Name: "ボドゲ", Scores: hours(map[int]float64{16: 0.6}), Interested: []Member{member(1, "a", nil)}},
	}
	if got := Choose(cands, 0.5, 0.5); len(got) != 1 || got[0].Name != "カタン" {
		t.Errorf("got %+v", got)
	}
}

func TestLineAndDayLabel(t *testing.T) {
	if got := Line("明日", Pick{Name: "カタン", Start: 16, End: 18}); got != "明日 16〜18 時にカタンができそう" {
		t.Errorf("line = %q", got)
	}
	if got := Line("明日", Pick{Name: "カタン", Start: 16, End: 18, With: []string{"tada", "enami"}}); got != "明日 16〜18 時にカタンができそう（一緒にできそう：tada、enami）" {
		t.Errorf("line with members = %q", got)
	}
	jst := time.FixedZone("JST", 9*60*60)
	mon := time.Date(2026, 12, 28, 18, 0, 0, 0, jst) // Monday
	if got := DayLabel(time.Tuesday, mon); got != "明日" {
		t.Errorf("Tuesday from Monday = %q", got)
	}
	if got := DayLabel(time.Friday, mon); got != "金曜" {
		t.Errorf("Friday from Monday = %q", got)
	}
}
