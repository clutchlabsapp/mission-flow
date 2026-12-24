// Package jobs runs the app's background work on schedules admins can see
// and change: sending email, recounting roll-ups, cleaning up old sessions,
// and whatever plugins schedule.
package jobs

import (
	"errors"
	"fmt"
	"time"
)

// Kinds of schedule.
const (
	Interval = "interval" // every so many seconds
	Daily    = "daily"    // once a day at a time of day
	Weekly   = "weekly"   // once a week on a weekday at a time of day
	// Repeat is what administrators set: every so many minutes, hours or
	// days, counted from a start.
	Repeat = "repeat"
)

// Units of a repeat.
const (
	Minutes = "minutes"
	Hours   = "hours"
	Days    = "days"
)

// maximumCount is the most units between runs of a repeat.
const maximumCount = 10_000

// startLayout is a repeat's start, a date and time with no zone.
const startLayout = "2006-01-02T15:04"

// MinimumInterval is the shortest gap between runs a schedule may set.
const MinimumInterval = 5

// Schedule says when a job runs. Times of day are in the organization's
// time zone.
type Schedule struct {
	Kind string `json:"kind"`
	// Seconds between runs, for an interval.
	Seconds int `json:"seconds,omitempty"`
	// At is the time of day, "HH:MM" in 24-hour time, for daily and weekly.
	At string `json:"at,omitempty"`
	// Weekday is 0 for Sunday through 6 for Saturday, for weekly.
	Weekday int `json:"weekday,omitempty"`
	// Count and Unit are how long between runs, for a repeat.
	Count int    `json:"count,omitempty"`
	Unit  string `json:"unit,omitempty"`
	// Start is a repeat's first run, "YYYY-MM-DDTHH:MM". When it has passed,
	// the runs still fall where they would have, counting from it.
	Start string `json:"start,omitempty"`
}

// Every is an interval schedule.
func Every(d time.Duration) Schedule {
	return Schedule{Kind: Interval, Seconds: int(d / time.Second)}
}

// DailyAt is a daily schedule at "HH:MM".
func DailyAt(at string) Schedule { return Schedule{Kind: Daily, At: at} }

// ErrBadSchedule is a schedule that can't be followed.
var ErrBadSchedule = errors.New("not a valid schedule")

// Check refuses a schedule that can't be followed.
func (s Schedule) Check() error {
	switch s.Kind {
	case Interval:
		if s.Seconds < MinimumInterval {
			return fmt.Errorf("%w: runs must be at least %d seconds apart", ErrBadSchedule, MinimumInterval)
		}
		return nil
	case Daily, Weekly:
		if _, _, ok := clock(s.At); !ok {
			return fmt.Errorf("%w: the time must be HH:MM", ErrBadSchedule)
		}
		if s.Kind == Weekly && (s.Weekday < 0 || s.Weekday > 6) {
			return fmt.Errorf("%w: the weekday must be 0 (Sunday) to 6 (Saturday)", ErrBadSchedule)
		}
		return nil
	case Repeat:
		if s.Count < 1 || s.Count > maximumCount {
			return fmt.Errorf("%w: the number must be a whole number from 1 to %d", ErrBadSchedule, maximumCount)
		}
		if s.Unit != Minutes && s.Unit != Hours && s.Unit != Days {
			return fmt.Errorf("%w: the unit must be minutes, hours or days", ErrBadSchedule)
		}
		start, err := time.Parse(startLayout, s.Start)
		if err != nil || start.Year() < 2000 || start.Year() > 2199 {
			return fmt.Errorf("%w: the start must be a date and a time", ErrBadSchedule)
		}
		return nil
	}
	return fmt.Errorf("%w: unknown kind %q", ErrBadSchedule, s.Kind)
}

// Next is the first time after after that the schedule runs. Times of day
// are read in loc; on a day the clocks skip that time, the run is at the
// same moment Go's time.Date picks, an hour later.
func (s Schedule) Next(after time.Time, loc *time.Location) time.Time {
	switch s.Kind {
	case Repeat:
		return s.repeat(after, loc)
	case Interval:
		return after.Add(time.Duration(max(s.Seconds, MinimumInterval)) * time.Second)
	case Daily, Weekly:
		hour, minute, _ := clock(s.At)
		local := after.In(loc)
		day := time.Date(local.Year(), local.Month(), local.Day(), hour, minute, 0, 0, loc)
		for i := 0; i < 9; i++ {
			candidate := time.Date(local.Year(), local.Month(), local.Day()+i, hour, minute, 0, 0, loc)
			if !candidate.After(after) {
				continue
			}
			if s.Kind == Weekly && int(candidate.Weekday()) != s.Weekday {
				continue
			}
			return candidate.UTC()
		}
		return day.AddDate(0, 0, 7).UTC()
	}
	return after.Add(time.Hour)
}

// repeat is the next run after after, counting from the start. Days keep
// the time of day when the clocks change; minutes and hours keep the time
// between runs.
func (s Schedule) repeat(after time.Time, loc *time.Location) time.Time {
	start, _ := time.ParseInLocation(startLayout, s.Start, loc)
	if start.After(after) {
		return start.UTC()
	}
	count := max(s.Count, 1)
	if s.Unit != Days {
		step := time.Duration(count) * time.Minute
		if s.Unit == Hours {
			step = time.Duration(count) * time.Hour
		}
		return start.Add((after.Sub(start)/step + 1) * step).UTC()
	}
	// The run on or before that day, and then the first one that is later.
	passed := int(after.Sub(start).Hours()/24) / count
	for n := max(passed-1, 0); ; n++ {
		next := time.Date(start.Year(), start.Month(), start.Day()+n*count, start.Hour(), start.Minute(), 0, 0, loc)
		if next.After(after) {
			return next.UTC()
		}
	}
}

// Calendar is true for a schedule tied to the time of day, which moves
// when the organization's time zone changes.
func (s Schedule) Calendar() bool { return s.Kind != Interval }

func clock(at string) (hour, minute int, ok bool) {
	t, err := time.Parse("15:04", at)
	if err != nil || len(at) != 5 {
		return 0, 0, false
	}
	return t.Hour(), t.Minute(), true
}
