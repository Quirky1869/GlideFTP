<script>
  // v1.8.1 #161 - usual local locations (GetLocalPlaces: home, Desktop,
  // Documents..., then drives / mounted disks), shown under the local path
  // bar and the Settings "Default local directory" field. The parent keeps
  // the keyboard: `highlighted` = index in `places`, onPick(place).
  // Items use mousedown|preventDefault so the input keeps the focus.
  import { t } from '../i18n/index.js';
  import { unroll } from '../utils/motion.js';
  import { animationsOn } from '../stores/settings.js';

  export let places = [];
  export let highlighted = -1;
  export let onPick = () => {};
  export let current = '';
  // Opens upwards (Settings field near the bottom of the window).
  export let above = false;

  const LABELS = {
    home: 'placeHome', desktop: 'placeDesktop', documents: 'placeDocuments',
    downloads: 'placeDownloads', pictures: 'placePictures', music: 'placeMusic',
    videos: 'placeVideos',
  };

  $: label = (p) => p.kind === 'drive'
    ? (p.path === '/' ? $t('placeRoot') : p.name || p.path)
    : $t(LABELS[p.kind] || 'placeHome');
  $: firstDrive = places.findIndex(p => p.kind === 'drive');
  const norm = (p) => (p || '').replace(/[/\\]+$/, '').toLowerCase();
</script>

<!-- Unrolls from the top down when it opens, rolls back up when it closes
     (the other way round when it opens upwards) - v1.8.2 #168. |global:
     the parent's {#if} creates and removes the whole component. -->
<div
  class="places"
  class:above
  role="listbox"
  in:unroll|global={{ enabled: $animationsOn, duration: 260, up: above }}
  out:unroll|global={{ enabled: $animationsOn, duration: 200, up: above }}
>
  {#each places as p, i (p.path)}
    {#if i === 0 && p.kind !== 'drive'}
      <div class="places-head">{$t('placesFolders')}</div>
    {/if}
    {#if i === firstDrive}
      <div class="places-head" class:sep={i > 0}>{$t('placesDrives')}</div>
    {/if}
    <div
      class="place"
      class:highlighted={i === highlighted}
      class:current={current && norm(current) === norm(p.path)}
      role="option"
      aria-selected={i === highlighted}
      title={p.path}
      on:mousedown|preventDefault={() => onPick(p)}
    >
      <span class="place-icon">
        {#if p.kind === 'home'}
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"><path d="M3 10.5 12 3l9 7.5V20a1 1 0 0 1-1 1h-5v-6h-6v6H4a1 1 0 0 1-1-1z"/></svg>
        {:else if p.kind === 'desktop'}
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><rect x="2" y="4" width="20" height="13" rx="2"/><line x1="8" y1="21" x2="16" y2="21"/><line x1="12" y1="17" x2="12" y2="21"/></svg>
        {:else if p.kind === 'documents'}
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"><path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/><polyline points="14 2 14 8 20 8"/><line x1="8" y1="13" x2="16" y2="13"/><line x1="8" y1="17" x2="14" y2="17"/></svg>
        {:else if p.kind === 'downloads'}
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><polyline points="7 10 12 15 17 10"/><line x1="12" y1="15" x2="12" y2="3"/></svg>
        {:else if p.kind === 'pictures'}
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"><rect x="3" y="3" width="18" height="18" rx="2"/><circle cx="8.5" cy="8.5" r="1.5"/><polyline points="21 15 16 10 5 21"/></svg>
        {:else if p.kind === 'music'}
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"><path d="M9 18V5l12-2v13"/><circle cx="6" cy="18" r="3"/><circle cx="18" cy="16" r="3"/></svg>
        {:else if p.kind === 'videos'}
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linejoin="round"><polygon points="23 7 16 12 23 17 23 7"/><rect x="1" y="5" width="15" height="14" rx="2"/></svg>
        {:else}
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><rect x="2" y="13" width="20" height="8" rx="2"/><path d="M5.5 13 8 4h8l2.5 9"/><line x1="17" y1="17" x2="17.01" y2="17"/></svg>
        {/if}
      </span>
      <span class="place-name">{label(p)}</span>
      <span class="place-path">{p.path}</span>
    </div>
  {/each}
</div>

<style>
.places {
  position: absolute;
  top: 100%;
  left: 0;
  right: 0;
  margin-top: 2px;
  z-index: 200;
  max-height: 340px;
  overflow-y: auto;
  padding: 4px 0;
  background: var(--bg-secondary);
  border: 1px solid var(--border);
  border-radius: 6px;
  box-shadow: 0 6px 20px rgba(0,0,0,0.35);
}
.places.above { top: auto; bottom: 100%; margin: 0 0 2px; }
.places-head {
  padding: 6px 10px 3px;
  font-size: 10px;
  font-weight: 700;
  letter-spacing: 0.05em;
  text-transform: uppercase;
  color: var(--text-secondary);
}
.places-head.sep { border-top: 1px solid var(--border); margin-top: 4px; padding-top: 8px; }
.place {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 5px 10px;
  font-size: 12px;
  color: var(--text-primary);
  cursor: pointer;
  white-space: nowrap;
}
.place:hover, .place.highlighted { background: var(--accent-subtle-bg); }
.place-icon { display: flex; color: var(--accent); flex-shrink: 0; }
.place-icon svg { width: 14px; height: 14px; }
.place-name { flex-shrink: 0; font-weight: 500; }
.place.current .place-name { color: var(--accent); font-weight: 700; }
.place-path {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  text-align: right;
  color: var(--text-secondary);
  font-size: 11px;
}
</style>
