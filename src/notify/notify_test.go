package notify

import (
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

func TestChoosePicksTheBestPerUser(t *testing.T) {
	cands := []Candidate{
		{Name: "カタン", Scores: hours(map[int]float64{16: 0.6}), Interested: []uint{1, 2}},
		{Name: "遊び", Scores: hours(map[int]float64{14: 0.8, 15: 0.7}), Interested: []uint{2, 3}},
		{Name: "人狼", Scores: hours(map[int]float64{19: 0.4}), Interested: []uint{4}},
	}
	got := Choose(cands, 0.5)
	want := []Pick{
		{UserID: 1, Name: "カタン", Start: 16, End: 17, Score: 0.6},
		{UserID: 2, Name: "遊び", Start: 14, End: 16, Score: 0.8},
		{UserID: 3, Name: "遊び", Start: 14, End: 16, Score: 0.8},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestChooseKeepsTheFirstOnTie(t *testing.T) {
	cands := []Candidate{
		{Name: "カタン", Scores: hours(map[int]float64{16: 0.6}), Interested: []uint{1}},
		{Name: "ボドゲ", Scores: hours(map[int]float64{16: 0.6}), Interested: []uint{1}},
	}
	if got := Choose(cands, 0.5); len(got) != 1 || got[0].Name != "カタン" {
		t.Errorf("got %+v", got)
	}
}

func TestLineAndDayLabel(t *testing.T) {
	if got := Line("明日", Pick{Name: "カタン", Start: 16, End: 18}); got != "明日 16〜18 時にカタンができそう" {
		t.Errorf("line = %q", got)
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
