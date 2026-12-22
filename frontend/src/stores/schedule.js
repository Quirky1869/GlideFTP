// Scheduled start of the transfer queue (v1.8.2 #174). Go keeps the time
// and holds every transfer paused meanwhile (transfer.Queue.Schedule); this
// store keeps the clock: every 30 s (and when the window comes back) it
// checks whether the time has come - a timer alone drifts while the
// computer sleeps. Missed while GlideFTP was closed: asked at the next
// launch (scheduleOverdue).
import { writable, get } from 'svelte/store';
import { EventsOn } from '../../wailsjs/runtime/runtime.js';
import { GetQueueSchedule, ScheduleQueue, CancelQueueSchedule, DropScheduledQueue, StartScheduledQueue, ResumePausedTransfers, GetSites } from '../../wailsjs/go/main/App.js';
import { accountKey, suppressNextQueueDone, queueVisible, transfers } from './transfers.js';
import { connections, activeConnectionId, addConnection } from './connection.js';
import { settings } from './settings.js';
import { security } from './security.js';

// Scheduled start time (Unix ms), 0 = none
export const queueSchedule = writable(0);
// Time of a schedule missed while GlideFTP was closed (asked once), 0 = none
export const scheduleOverdue = writable(0);
// Request to open the schedule panel: { then } (then = run once scheduled,
// "Transfer later..." of the files), null = closed
export const schedulePanel = writable(null);

let starting = false;

export function openSchedulePanel(then = null) {
  queueVisible.set(true);
  schedulePanel.set({ then });
}

let started = false;
export async function initSchedule() {
  if (started) return;
  started = true;
  EventsOn('queue:schedule', (at) => queueSchedule.set(at || 0));
  try {
    const at = await GetQueueSchedule();
    if (at) {
      queueSchedule.set(at);
      if (at <= Date.now()) scheduleOverdue.set(at);
    }
  } catch {}
  setInterval(check, 30000);
  document.addEventListener('visibilitychange', check);
}

function check() {
  const at = get(queueSchedule);
  if (!at || get(scheduleOverdue) || Date.now() < at) return;
  startScheduledNow();
}

// Holds the whole queue until at (Unix ms). Pausing the transfers empties
// the active queue: that is not a finished queue (no sound, no action).
export async function scheduleQueue(at) {
  suppressNextQueueDone();
  await ScheduleQueue(at);
  queueSchedule.set(at);
}

// "Later" at the missed-schedule question: the schedule goes, the transfers
// stay paused (the "Resume" bar offers them on the next connection).
export async function dropSchedule() {
  scheduleOverdue.set(0);
  await CancelQueueSchedule();
  queueSchedule.set(0);
}

// Transfers waiting in the queue (pending or paused): what "Cancel the
// schedule" asks about (v1.8.2 #174).
export function waitingTransfers() {
  return get(transfers).filter(j => j.status === 'pending' || j.status === 'paused').length;
}

// "Cancel the schedule" (v1.8.2 #174): removeJobs = the waiting transfers
// leave the queue too (their partial files are deleted, like a cancel);
// without it only the schedule goes (nothing waiting).
export async function cancelSchedule(removeJobs) {
  scheduleOverdue.set(0);
  if (removeJobs) {
    suppressNextQueueDone();
    await DropScheduledQueue();
  } else {
    await CancelQueueSchedule();
  }
  queueSchedule.set(0);
}

// Starts the queue now (time reached, "Start now", or the missed-schedule
// question). Servers without an open connection: reconnect to their saved
// site when it can be done without the user (password saved, GlideFTP not
// locked, room for one more tab), then resume there; else they wait for the
// "Resume" bar.
export async function startScheduledNow() {
  if (starting) return;
  starting = true;
  scheduleOverdue.set(0);
  try {
    const missing = (await StartScheduledQueue()) || [];
    queueSchedule.set(0);
    if (missing.length) await reconnectAccounts(missing);
  } catch {} finally {
    starting = false;
  }
}

async function reconnectAccounts(accounts) {
  if (get(security).locked) return;
  let sites = [];
  try { sites = (await GetSites()) || []; } catch { return; }
  for (const account of accounts) {
    const max = get(settings)?.maxConnections || 3;
    if (get(connections).length >= max) break;
    // Only when no one has to type anything: a saved password (normal),
    // anonymous, or a key file - never "ask password" / interactive.
    const site = sites.find(s => accountKey(s) === account && (
      s.authType === 'anonymous' || s.authType === 'key'
      || ((s.authType === 'normal' || !s.authType) && s.password)));
    if (!site) continue;
    try {
      await addConnection(site.id);
      const id = get(activeConnectionId);
      if (id) await ResumePausedTransfers(id);
    } catch {}
  }
}
