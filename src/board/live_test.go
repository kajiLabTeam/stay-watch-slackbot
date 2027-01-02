package board

import (
	"reflect"
	"testing"
	"time"
)

func TestPlayLevel(t *testing.T) {
	cuts := []float64{0.1, 0.2, 0.3}
	for p, want := range map[float64]int{0: 0, 0.099: 0, 0.1: 1, 0.19: 1, 0.2: 2, 0.29: 2, 0.3: 3, 0.9: 3} {
		if got := PlayLevel(p, cuts); got != want {
			t.Errorf("PlayLevel(%v) = %d, want %d", p, got, want)
		}
	}
}

func TestSessions(t *testing.T) {
	logs := []Log{
		{EventID: 1, Minute: 14*60 + 10, Status: "start", Participants: []uint{1, 2}},
		{EventID: 1, Minute: 14*60 + 40, Status: "pose", Participants: []uint{3}}, // 中断は続き。途中で加わった人も参加者
		{EventID: 2, Minute: 13 * 60, Status: "start", Participants: []uint{4}},
		{EventID: 2, Minute: 13*60 + 50, Status: "end", Participants: []uint{4, 5}},
		{EventID: 3, Minute: 12 * 60, Status: "end"},                               // 始まりがない
		{EventID: 1, Minute: 15 * 60, Status: "start", Participants: []uint{2, 6}}, // 続いているときの start は続き
		{EventID: 4, Minute: 16 * 60, Status: "start"},                             // 今より後
	}
	now := 15*60 + 20.0
	got := Sessions(logs, now)
	want := []Session{
		{EventID: 2, Start: 780, End: 830, Participants: []uint{4, 5}},
		{EventID: 1, Start: 850, End: now, Open: true, Participants: []uint{1, 2, 3, 6}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
	if on := Ongoing(got); len(on) != 1 || on[0].EventID != 1 {
		t.Errorf("ongoing = %+v", on)
	}
}

func TestSessionsRestartAfterEnd(t *testing.T) {
	logs := []Log{
		{EventID: 1, Minute: 600, Status: "start", Participants: []uint{1}},
		{EventID: 1, Minute: 660, Status: "end"},
		{EventID: 1, Minute: 700, Status: "start", Participants: []uint{2}},
	}
	got := Sessions(logs, 720)
	if len(got) != 2 || got[1].Start != 700 || !got[1].Open || !reflect.DeepEqual(got[1].Participants, []uint{2}) {
		t.Fatalf("a new start after an end is a new session with its own participants: %+v", got)
	}
}

func TestPlayedIn(t *testing.T) {
	// 14:50〜15:05 と 15:05〜15:15 の 2 つの活動：つなげて 15:00〜15:15 の 15 分なので 15 時は遊んでいない
	ss := []Session{{Start: 890, End: 905}, {Start: 905, End: 915}}
	if PlayedIn(ss, 15) {
		t.Error("15 minutes in the hour is not played")
	}
	ss = append(ss, Session{Start: 915, End: 925})
	if !PlayedIn(ss, 15) {
		t.Error("25 minutes in a row across activities is played")
	}
	if PlayedIn(nil, 15) {
		t.Error("nothing")
	}
}

func TestNoticeDue(t *testing.T) {
	c := NoticeConfig{Threshold: 0.3, WindowMinutes: 10, FirstHour: 11, LastHour: 19}
	ok := NoticeCheck{Hour: 16, Minute: 0, Play: 0.35}
	if !c.Due(ok) {
		t.Fatal("should notify")
	}
	for name, x := range map[string]NoticeCheck{
		"already today": {Hour: 16, Play: 0.35, AlreadyToday: true},
		"before 11":     {Hour: 10, Play: 0.35},
		"after 19":      {Hour: 20, Play: 0.35},
		"late in hour":  {Hour: 16, Minute: 10, Play: 0.35},
		"low":           {Hour: 16, Play: 0.29},
		"played before": {Hour: 16, Play: 0.35, PlayedBefore: true},
		"playing now":   {Hour: 16, Play: 0.35, PlayingNow: true},
	} {
		if c.Due(x) {
			t.Errorf("%s: should not notify", name)
		}
	}
}

func TestNoticeIDAndClock(t *testing.T) {
	if id := NoticeID(time.Date(2027, 1, 5, 0, 0, 0, 0, time.UTC), 9); id != "2027-01-05T09" {
		t.Errorf("id = %s", id)
	}
	if Clock(14*60+5) != "14:05" {
		t.Error("clock")
	}
}
