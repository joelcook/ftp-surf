package clock

import "time"

var eastern = mustLoad("America/New_York")

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

func Eastern() *time.Location { return eastern }

func Local(t time.Time) time.Time { return t.In(eastern) }

func FloorHour(t time.Time) time.Time {
	return t.UTC().Truncate(time.Hour)
}

// StartOfLocalDay returns the UTC instant matching local-midnight of the
// calendar day that contains t (in the Eastern zone).
func StartOfLocalDay(t time.Time) time.Time {
	l := Local(t)
	return time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, l.Location()).UTC()
}
