<script lang="ts">
	import { createEventDispatcher } from 'svelte';
	import type { ActiveModelInfo } from '$lib/api';
	import { getCuratedModels } from '$lib/models/curated';

	export let models: ActiveModelInfo[] = [];
	export let value = '';

	const dispatch = createEventDispatcher<{ select: { model: string } }>();

	$: curatedModels = getCuratedModels(models);

	function selectModel(model: string) {
		dispatch('select', { model });
	}
</script>

<div class="picker-wrap" aria-label="Model picker">
	{#if curatedModels.length === 0}
		<span class="empty">Model unavailable</span>
	{:else}
		{#each curatedModels as model}
			<button
				type="button"
				class="chip"
				class:active={model.id === value}
				on:click={() => selectModel(model.id)}
			>
				{model.display_name}
			</button>
		{/each}
	{/if}
</div>

<style>
	.picker-wrap {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		max-width: min(56vw, 460px);
		overflow-x: auto;
		scrollbar-width: thin;
	}

	.chip {
		border: 1px solid var(--border);
		background: transparent;
		color: var(--text-secondary);
		padding: 6px 10px;
		border-radius: 999px;
		font-size: 0.8rem;
		line-height: 1.1;
		white-space: nowrap;
		cursor: pointer;
	}

	.chip:hover {
		background: var(--bg-secondary);
	}

	.chip.active {
		background: color-mix(in oklab, var(--accent) 18%, transparent);
		border-color: color-mix(in oklab, var(--accent) 70%, var(--border));
		color: var(--text-primary);
	}

	.empty {
		padding: 6px 8px;
		color: var(--text-secondary);
		font-size: 0.78rem;
	}
</style>
