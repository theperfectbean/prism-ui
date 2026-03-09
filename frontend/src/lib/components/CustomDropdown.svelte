<script context="module" lang="ts">
  import { writable } from 'svelte/store';
  export const activeDropdown = writable<string | null>(null);
  let dropdownCounter = 0;
</script>

<script lang="ts">
  import { createEventDispatcher } from 'svelte';

  export let value: string;
  export let options: { value: string; label: string }[] = [];
  export let placeholder: string = 'Select...';

  const dispatch = createEventDispatcher<{ change: string }>();
  const dropdownId = `dropdown-${dropdownCounter++}`;

  $: isOpen = $activeDropdown === dropdownId;

  function toggle(e: Event) {
    e.stopPropagation();
    if (isOpen) {
      $activeDropdown = null;
    } else {
      $activeDropdown = dropdownId;
    }
  }

  function selectOption(val: string) {
    $activeDropdown = null;
    dispatch('change', val);
  }

  function onWindowClick() {
    if ($activeDropdown === dropdownId) {
      $activeDropdown = null;
    }
  }

  let selectedLabel = '';
  $: {
    const opt = (options || []).find(o => o.value === value);
    selectedLabel = opt ? opt.label : (value || placeholder);
  }
</script>

<svelte:window on:click={onWindowClick} />

<div class="dropdown-container">
  <button type="button" class="dropdown-trigger pill-input" on:click={toggle}>
    {selectedLabel}
  </button>
  {#if isOpen}
    <ul class="dropdown-menu">
      {#each options as option}
        <!-- svelte-ignore a11y-click-events-have-key-events -->
        <!-- svelte-ignore a11y-no-noninteractive-element-interactions -->
        <li class:selected={value === option.value} on:click|stopPropagation={() => selectOption(option.value)}>
          {option.label}
        </li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  .dropdown-container {
    position: relative;
    display: inline-block;
  }
  
  .dropdown-trigger {
    padding: 4px 10px;
    border-radius: 999px;
    background: var(--bg-secondary, #f1f5f9);
    font-size: 0.85rem;
    border: none;
    color: var(--text-primary);
    cursor: pointer;
    min-width: 120px;
    max-width: 180px;
    text-align: center;
    appearance: none;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  
  .dropdown-trigger:focus, .dropdown-trigger:hover {
    outline: none;
    background: color-mix(in oklab, var(--bg-secondary, #f1f5f9) 80%, var(--accent, #3b82f6));
  }
  
  .dropdown-menu {
    position: absolute;
    top: 100%;
    margin-top: 0.5rem;
    left: 50%;
    transform: translateX(-50%);
    z-index: 50;
    max-height: 250px;
    overflow-y: auto;
    background: var(--bg-surface, #ffffff);
    border-radius: 0.5rem;
    box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
    min-width: 200px;
    margin: 0;
    padding: 0;
    list-style-type: none;
  }

  :global([data-theme="dark"]) .dropdown-menu {
    box-shadow: 0 8px 32px rgba(0, 0, 0, 0.4);
    border: 1px solid var(--border, #333);
  }

  .dropdown-menu::-webkit-scrollbar {
    width: 6px;
  }
  
  .dropdown-menu::-webkit-scrollbar-thumb {
    background: var(--bg-secondary, #ccc);
    border-radius: 4px;
  }
  
  :global(.dropdown-menu li), li {
    list-style: none !important;
    list-style-type: none !important;
    padding: 8px 16px;
    margin: 0;
    font-size: 0.9rem;
    cursor: pointer;
    color: var(--text-primary);
    transition: background 0.2s;
    text-align: left;
  }
  
  li:hover {
    background: var(--bg-secondary, #e2e8f0);
  }
  
  li.selected {
    background: color-mix(in oklab, var(--bg-secondary, #f1f5f9) 80%, var(--accent, #3b82f6));
    font-weight: 500;
  }
</style>
