package jobs

import (
	"fmt"
	"time"

	robfigcron "github.com/robfig/cron/v3"
)

// fireMargin covers River calling a periodic constructor a moment before the
// occurrence it fires for.
const fireMargin = time.Minute

var cronParser = robfigcron.NewParser(
	robfigcron.Second |
		robfigcron.Minute |
		robfigcron.Hour |
		robfigcron.Dom |
		robfigcron.Month |
		robfigcron.Dow |
		robfigcron.Descriptor,
)

// zonedSchedule evaluates a cron expression in a named zone, whatever zone the
// caller's time is in: River's periodic enqueuer works in UTC.
type zonedSchedule struct {
	schedule robfigcron.Schedule
	location *time.Location
}

func (s zonedSchedule) Next(t time.Time) time.Time {
	return s.schedule.Next(t.In(s.location))
}

func parseSchedule(expression string, location *time.Location) (zonedSchedule, error) {
	parsed, err := cronParser.Parse(expression)
	if err != nil {
		return zonedSchedule{}, err
	}
	schedule := zonedSchedule{schedule: parsed, location: location}
	next := schedule.Next(time.Now())
	if interval := schedule.Next(next).Sub(next); interval < time.Minute {
		return zonedSchedule{}, fmt.Errorf("schedule interval too frequent: %v (minimum: %v)", interval, time.Minute)
	}
	return schedule, nil
}

// dueOccurrence returns the occurrence a periodic job is inserted for at now.
//
// River keeps periodic schedules in memory, so an occurrence that came due
// while no engine ran is lost. A job with a catch-up window is also inserted
// when the engine starts; it then runs for its latest occurrence if that is no
// older than the window, and is not inserted otherwise. Uniqueness among
// active jobs keeps a start-up insert from duplicating a job still waiting.
func dueOccurrence(schedule zonedSchedule, now time.Time, catchUp time.Duration) (time.Time, bool) {
	if catchUp <= 0 {
		return now.UTC().Truncate(time.Second), true
	}
	latest, ok := latestOccurrence(schedule, now.Add(fireMargin), catchUp+fireMargin)
	if !ok || now.Sub(latest) > catchUp {
		return time.Time{}, false
	}
	return latest.UTC(), true
}

// latestOccurrence returns the last occurrence at or before t, looking back no
// further than window.
func latestOccurrence(schedule zonedSchedule, t time.Time, window time.Duration) (time.Time, bool) {
	var latest time.Time
	for next := schedule.Next(t.Add(-window)); !next.After(t); next = schedule.Next(next) {
		latest = next
	}
	return latest, !latest.IsZero()
}
