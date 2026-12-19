// Scheduled start time for display (v1.8.2 #174): "02:00" today,
// "demain 02:00" tomorrow, else the date and the time.
export function formatScheduleTime(ms, t, locale) {
  const d = new Date(ms);
  const time = `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}`;
  const start = (x) => { const c = new Date(x); c.setHours(0, 0, 0, 0); return c.getTime(); };
  const days = Math.round((start(d) - start(Date.now())) / 864e5);
  if (days === 0) return t('schedWhenToday').replace('{time}', time);
  if (days === 1) return t('schedWhenTomorrow').replace('{time}', time);
  const date = d.toLocaleDateString(locale === 'fr' ? 'fr-FR' : 'en-GB', { weekday: 'short', day: 'numeric', month: 'short' });
  return `${date} ${time}`;
}
