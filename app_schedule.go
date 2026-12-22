package main

import (
	"errors"
	"time"
)

// Scheduled start of the transfer queue (v1.8.2 #174): the whole queue waits
// until a chosen time (a night download for example), see transfer.Queue
// Schedule / ReleaseSchedule. The frontend (stores/schedule.js) keeps the
// clock: it calls StartScheduledQueue when the time comes, and asks at the
// next launch if GlideFTP was closed then.

// ScheduleQueue holds the queue until atMs (Unix milliseconds, in the future).
func (a *App) ScheduleQueue(atMs int64) error {
	at := time.UnixMilli(atMs)
	if !at.After(time.Now()) {
		return errors.New("schedule_past")
	}
	a.queue.Schedule(at)
	return nil
}

// GetQueueSchedule returns the scheduled start (Unix ms), 0 when none.
func (a *App) GetQueueSchedule() int64 {
	t := a.queue.ScheduledAt()
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}

// CancelQueueSchedule drops the schedule; the transfers stay paused.
func (a *App) CancelQueueSchedule() {
	a.queue.CancelSchedule()
}

// DropScheduledQueue drops the schedule and removes the waiting transfers
// from the queue (v1.8.2 #174). Returns how many were removed.
func (a *App) DropScheduledQueue() int {
	return a.queue.DropScheduled()
}

// StartScheduledQueue starts the scheduled queue now: every paused transfer
// with an open connection to its server account restarts. Returns the
// accounts (protocol://user@host:port) without an open connection.
func (a *App) StartScheduledQueue() []string {
	return a.queue.ReleaseSchedule(a.targetForJob)
}
