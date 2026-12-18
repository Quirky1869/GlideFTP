<script>
  // Inline rename input of a panel row (list, search results, tree) and the
  // "name already taken" message under it. Enter / leaving the field commit,
  // Escape cancels; the name without its extension is pre-selected.
  import { selectBaseName } from '../../utils/selectBaseName.js';

  export let value;              // bound: the name being typed
  export let msg = '';           // error under the field (red field too)
  export let isDir = false;      // folders: whole name selected
  export let tree = false;       // narrower look of the tree view
  export let onCommit;
  export let onCancel;
  export let onInput = () => {};
</script>

<input
  class={tree ? 'tree-rename-input' : 'rename-input'}
  class:conflict={!!msg}
  type="text"
  bind:value
  on:input={onInput}
  on:click|stopPropagation
  on:keydown={(e) => { if (e.key === 'Enter') onCommit(); if (e.key === 'Escape') onCancel(); }}
  on:blur={onCommit}
  use:selectBaseName={isDir}
/>
{#if msg}<span class="rename-msg" role="alert">{msg}</span>{/if}

<style>
.rename-input {
  flex: 1;
  background: var(--bg-input);
  border: 1px solid var(--accent);
  border-radius: 3px;
  color: var(--text-primary);
  padding: 1px 6px;
  font-size: 13px;
  outline: none;
}
.tree-rename-input {
  background: var(--bg-input);
  border: 1px solid var(--accent);
  border-radius: 3px;
  color: var(--text-primary);
  font-size: 13px;
  padding: 1px 5px;
  outline: none;
  width: 160px;
  max-width: 100%;
}
/* Name already taken: red field + message under it */
.rename-input.conflict,
.tree-rename-input.conflict {
  border-color: var(--danger);
  box-shadow: 0 0 0 1px var(--danger);
}
.rename-msg {
  position: absolute;
  top: calc(100% + 4px);
  left: 0;
  z-index: 20;
  padding: 2px 8px;
  border: 1px solid var(--danger);
  border-radius: 3px;
  background: var(--bg-secondary);
  color: var(--danger);
  font-size: 12px;
  font-weight: 600;
  white-space: nowrap;
  pointer-events: none;
}
</style>
