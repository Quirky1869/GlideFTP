// Last non-null value of a store (v1.8.2 #168). A popup whose box has a
// closing animation (#168) stays on screen while it plays, and Svelte still
// updates it once its store is back to null: reading `$store.name` there
// throws, and an error during a Svelte update stops every later screen
// update (the whole window looked frozen). The popup keeps testing the live
// store in its {#if} (so it closes at once) and reads its contents from this
// latched copy, which keeps the last shown value during the animation.
import { derived } from 'svelte/store';

export function latched(store) {
  let last = null;
  return derived(store, (v) => {
    if (v !== null && v !== undefined) last = v;
    return last;
  });
}
