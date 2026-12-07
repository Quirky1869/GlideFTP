// Sounds are embedded as base64 data: URIs (frontend/src/utils/sounds.generated.js,
// produced by scripts/generate_notification_sounds.py) rather than imported as
// plain asset files. WebKitGTK's <audio> loader only recognizes a fixed set of
// URI schemes (http/https/file/data/blob/...); Wails serves the frontend through
// its own custom `wails://` scheme, which isn't in that list, so a plain asset
// URL fails instantly with a GStreamer-less "FormatError" - in both `wails dev`
// and the compiled binary - before any playback is even attempted. data: URIs
// sidestep the scheme check entirely and work identically in dev and build.
import { SOUND_DATA_URLS } from './sounds.generated.js';
import { GetCustomSound } from '../../wailsjs/go/main/App.js';

// Any sound (custom ones especially) is cut after this, with a short fade-out
export const MAX_SOUND_SECONDS = 5;
// Shortest section the sound trimmer allows (v1.8.1, SoundTrimmer.svelte)
export const TRIM_MIN_SECONDS = 0.3;
const FADE_MS = 400;

// Fade-out length for a section of `seconds` (never more than a third of it)
export function fadeMsFor(seconds) {
  return Math.min(FADE_MS, Math.max(0, seconds * 1000 / 3));
}

// Section of the custom sound chosen in the trimmer (settings
// customSoundStart / customSoundEnd, seconds). end 0 = none: the first
// MAX_SOUND_SECONDS are played. Returns null when not usable.
export function customSegment(s) {
  const start = Number(s?.customSoundStart) || 0;
  const end = Number(s?.customSoundEnd) || 0;
  if (end <= 0 || start < 0 || end - start < TRIM_MIN_SECONDS - 0.001 || end - start > MAX_SOUND_SECONDS + 0.001) return null;
  return { start, end };
}

// User-supplied sound (Settings > Notifications > Load a sound...), id "custom".
// Stored by the backend in the config dir, fetched once as a data: URI.
export const CUSTOM_SOUND_ID = 'custom';
let customSoundUrl = null; // null = not fetched yet, '' = none installed

// Soft, short notification sounds - offered in Settings > Notifications.
// `label` is a translation key resolved via $t() in the UI.
export const NOTIFICATION_SOUNDS = [
  { id: 'chime', label: 'soundChime', url: SOUND_DATA_URLS.chime },
  { id: 'bell', label: 'soundBell', url: SOUND_DATA_URLS.bell },
  { id: 'pop', label: 'soundPop', url: SOUND_DATA_URLS.pop },
  { id: 'glass', label: 'soundGlass', url: SOUND_DATA_URLS.glass },
  { id: 'siren', label: 'soundSiren', url: SOUND_DATA_URLS.siren },
  { id: 'buzzer', label: 'soundBuzzer', url: SOUND_DATA_URLS.buzzer },
  { id: 'alert', label: 'soundAlert', url: SOUND_DATA_URLS.alert },
  { id: 'alarm', label: 'soundAlarm', url: SOUND_DATA_URLS.alarm },
  { id: 'ring', label: 'soundRing', url: SOUND_DATA_URLS.ring },
  { id: 'trill', label: 'soundTrill', url: SOUND_DATA_URLS.trill },
  { id: 'ping', label: 'soundPing', url: SOUND_DATA_URLS.ping },
  { id: 'beep', label: 'soundBeep', url: SOUND_DATA_URLS.beep },
  { id: 'signal', label: 'soundSignal', url: SOUND_DATA_URLS.signal },
];

// One cached Audio instance per sound, kept alive for the app's lifetime.
// A bare `new Audio(url).play()` with no reference kept can get garbage
// collected by WebKit's JS engine before playback actually starts (silent,
// no error) - caching avoids that and lets rapid re-triggers replay cleanly.
const audioCache = {};

function getAudio(sound) {
  let audio = audioCache[sound.id];
  if (!audio) {
    audio = new Audio(sound.url);
    audioCache[sound.id] = audio;
  }
  return audio;
}

// Called after a new custom sound is installed ('' after removal)
export function setCustomSoundUrl(url) {
  customSoundUrl = url || '';
  delete audioCache[CUSTOM_SOUND_ID];
}

// data: URI of the installed custom sound ('' = none)
export async function getCustomSoundUrl() {
  if (customSoundUrl === null) {
    try { customSoundUrl = (await GetCustomSound()) || ''; } catch { customSoundUrl = ''; }
  }
  return customSoundUrl;
}

async function resolveSound(id) {
  if (id === CUSTOM_SOUND_ID) {
    if (customSoundUrl === null) {
      try { customSoundUrl = (await GetCustomSound()) || ''; } catch { customSoundUrl = ''; }
    }
    if (customSoundUrl) return { id: CUSTOM_SOUND_ID, url: customSoundUrl };
  }
  return NOTIFICATION_SOUNDS.find(s => s.id === id) || NOTIFICATION_SOUNDS[0];
}

// Checks a data: URI decodes as audio. Resolves with its duration in seconds
// (Infinity/NaN for some streams), rejects if WebKit/GStreamer can't read it.
export function probeSound(url) {
  return new Promise((resolve, reject) => {
    const audio = new Audio();
    const timer = setTimeout(() => done(new Error('timeout')), 8000);
    function done(err) {
      clearTimeout(timer);
      audio.removeAttribute('src');
      err ? reject(err) : resolve(audio.duration);
    }
    audio.addEventListener('loadedmetadata', () => done(null), { once: true });
    audio.addEventListener('error', () => done(new Error('unreadable')), { once: true });
    audio.preload = 'metadata';
    audio.src = url;
  });
}

let stopTimers = [];
let playing = null;
let playSeq = 0;

// Seeks before playing: the element may not have its metadata yet (a
// currentTime set then is ignored), so wait for it, then for the seek.
function seekTo(audio, t) {
  return new Promise(resolve => {
    let done = false;
    const finish = () => { if (!done) { done = true; resolve(); } };
    const apply = () => {
      if (Math.abs(audio.currentTime - t) < 0.02) return finish();
      audio.addEventListener('seeked', finish, { once: true });
      try { audio.currentTime = t; } catch { finish(); }
      setTimeout(finish, 1500);
    };
    if (audio.readyState >= 1) apply();
    else {
      audio.addEventListener('loadedmetadata', apply, { once: true });
      setTimeout(finish, 3000);
    }
  });
}

function stopCurrent() {
  playSeq++;
  stopTimers.forEach(clearTimeout);
  stopTimers = [];
  if (playing) {
    playing.pause();
    playing.volume = 1;
    playing = null;
  }
}

// volumePct (0-100, setting notificationVolume, v1.8.1) is a share of the
// system / app mixer level: an Audio element can't play louder than 1.0.
// segment ({ start, end } from customSegment(settings), custom sound only)
// plays the section chosen in the sound trimmer; otherwise the sound plays
// from its start. Playback stops after MAX_SOUND_SECONDS at most, fading
// out over the last FADE_MS (shorter for a very short section).
export async function playNotificationSound(id, volumePct = 100, segment = null) {
  const sound = await resolveSound(id);
  const vol = Math.min(1, Math.max(0, (Number(volumePct) || 0) / 100));
  stopCurrent();
  if (vol === 0) return;
  const mine = playSeq;
  const seg = sound.id === CUSTOM_SOUND_ID ? segment : null;
  const from = seg ? seg.start : 0;
  const seconds = seg ? Math.min(MAX_SOUND_SECONDS, seg.end - seg.start) : MAX_SOUND_SECONDS;
  try {
    const audio = getAudio(sound);
    audio.volume = vol;
    playing = audio;
    await seekTo(audio, from);
    if (mine !== playSeq) return; // another sound started meanwhile
    await audio.play();
    if (mine !== playSeq) { audio.pause(); return; }
    // timers start once playback has really started (decoding / seeking a
    // long custom sound can take a moment)
    const total = seconds * 1000;
    const fade = fadeMsFor(seconds);
    const steps = 8;
    for (let i = 1; i <= steps; i++) {
      stopTimers.push(setTimeout(() => { audio.volume = Math.max(0, vol * (1 - i / steps)); }, total - fade + (fade * i) / steps));
    }
    stopTimers.push(setTimeout(stopCurrent, total));
  } catch (e) {
    console.error('[GlideFTP] notification sound error:', e);
  }
}
