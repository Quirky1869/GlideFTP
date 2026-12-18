// Command log (v1.8.2 #167): commands sent to the servers and their
// answers, fed by the Go side ("cmdlog:lines" batches, see
// internal/connection/cmdlog.go). Kept in memory only, last MAX_LINES lines.
import { writable } from 'svelte/store';
import { EventsOn } from '../../wailsjs/runtime/runtime.js';

const MAX_LINES = 5000;

export const cmdLog = writable([]);

let started = false;
export function initCmdLog() {
  if (started) return;
  started = true;
  EventsOn('cmdlog:lines', (lines) => {
    if (!lines?.length) return;
    cmdLog.update(list => {
      const all = list.concat(lines);
      return all.length > MAX_LINES ? all.slice(all.length - MAX_LINES) : all;
    });
  });
}

export function clearCmdLog() {
  cmdLog.set([]);
}

// A server reply 4xx / 5xx or an error without reply: shown in red.
export function isLogError(line) {
  return line.kind === 'error' || (line.kind === 'reply' && /^[45]\d\d/.test(line.text || ''));
}

// Text of a line (info lines are translated from their key).
export function logText(line, t) {
  if (line.kind !== 'info') return line.text || '';
  return t('log_' + line.key).replace('{x}', line.arg || '');
}

export function logTime(line) {
  const d = new Date(line.time);
  return [d.getHours(), d.getMinutes(), d.getSeconds()].map(n => String(n).padStart(2, '0')).join(':');
}

export const LOG_MARK = { cmd: '→', reply: '←', error: '✕', info: '•' };
