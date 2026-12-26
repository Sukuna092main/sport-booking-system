package availability

import "time"

// Interval uses half-open [Start,End) bounds: adjacent reservations are allowed.
type Interval struct {
	Start time.Time
	End   time.Time
}

func Overlaps(a, b Interval) bool {
	return a.End.After(a.Start) && b.End.After(b.Start) && a.Start.Before(b.End) && b.Start.Before(a.End)
}

// Past takes precedence over maintenance, which takes precedence over a booking.
// Both confirmed bookings and payment holds occupy the court.
func slotStatus(slot Interval, now time.Time, blackouts, bookings []Interval) string {
	if !slot.Start.After(now) || !slot.End.After(slot.Start) {
		return "past"
	}
	for _, interval := range blackouts {
		if Overlaps(slot, interval) {
			return "blackout"
		}
	}
	for _, interval := range bookings {
		if Overlaps(slot, interval) {
			return "booked"
		}
	}
	return "available"
}
