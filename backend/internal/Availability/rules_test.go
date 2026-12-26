package availability

import (
	"testing"
	"time"
)

func TestHalfOpenExclusionRules(t *testing.T) {
	base := time.Date(2026, 10, 9, 0, 0, 0, 0, time.UTC)
	slot := Interval{base.Add(time.Hour), base.Add(2 * time.Hour)}
	for _, tc := range []struct {
		name   string
		now    time.Time
		blocks []Interval
		want   bool
	}{
		{"free", base, nil, true},
		{"past", slot.Start, nil, false},
		{"partial", base, []Interval{{base.Add(90 * time.Minute), base.Add(100 * time.Minute)}}, false},
		{"adjacent before", base, []Interval{{base, slot.Start}}, true},
		{"adjacent after", base, []Interval{{slot.End, slot.End.Add(time.Hour)}}, true},
		{"empty blocker", base, []Interval{{base.Add(90 * time.Minute), base.Add(90 * time.Minute)}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := slotStatus(slot, tc.now, nil, tc.blocks); (got == "available") != tc.want {
				t.Fatal(got)
			}
		})
	}
}

func TestSlotStatusPriority(t *testing.T) {
	now := time.Date(2026, 10, 9, 0, 0, 0, 0, time.UTC)
	slot := Interval{now.Add(time.Hour), now.Add(2 * time.Hour)}
	both := []Interval{slot}
	if got := slotStatus(slot, slot.Start, both, both); got != "past" {
		t.Fatal(got)
	}
	if got := slotStatus(slot, now, both, both); got != "blackout" {
		t.Fatal(got)
	}
	if got := slotStatus(slot, now, nil, both); got != "booked" {
		t.Fatal(got)
	}
}
