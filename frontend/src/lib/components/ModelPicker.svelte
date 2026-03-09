<script lang="ts">
	import { createEventDispatcher } from 'svelte';
	import type { ActiveModelInfo } from '$lib/api';

	export let models: ActiveModelInfo[] = [];
	export let value = '';

	const dispatch = createEventDispatcher<{ select: { model: string } }>();
	let open = false;

	function selectModel(model: string) {
		dispatch('select', { model });
		open = false;
	}

	function tierLabel(tier: string) {
		if (tier === 'flagship') return 'Flagship';
		if (tier === 'speed') return 'Speed';
		return 'Standard';
	}
</script>

<div class="picker-wrap">
	<button type="button" class="picker-trigger" on:click={() => (open = !open)}>
		{#if value}
			{models.find((m) => m.id === value)?.display_name ?? value}
		{:else}
			Model
		{/if}
	</button>

	{#if open}
		<div class="picker-menu">
			{#if models.length === 0}
				<div class="empty">No models available</div>
			{:else}
				{#each models as model, index}
					{#if index === 0 || models[index - 1].tier !== model.tier}
						<div class="group">{tierLabel(model.tier)}</div>
					{/if}
					<button
						type="button"
						class="option"
						class:active={model.id === value}
						on:click={() => selectModel(model.id)}
					>
						{model.display_name}
					</button>
				{/each}
			{/if}
		</div>
	{/if}
</div>

<style>
	.picker-wrap { position: relative; }
	.picker-trigger {
		border: none;
		border-radius: 999px;
		padding: 8px 12px;
		background: var(--bg-secondary);
		color: var(--text-primary);
		font-size: 0.85rem;
		cursor: pointer;
	}
	.picker-menu {
		position: absolute;
		right: 0;
		top: calc(100% + 8px);
		z-index: 10;
		min-width: 220px;
		max-height: 280px;
		overflow: auto;
		background: var(--bg-surface);
		border: 1px solid var(--border);
		border-radius: 10px;
		padding: 6px;
	}
	.group {
		padding: 8px 10px 4px;
		font-size: 0.75rem;
		text-transform: uppercase;
		color: var(--text-secondary);
	}
	.option {
		display: block;
		width: 100%;
		text-align: left;
		border: none;
		background: transparent;
		color: var(--text-primary);
		padding: 8px 10px;
		border-radius: 8px;
		cursor: pointer;
	}
	.option:hover,
	.option.active { background: var(--bg-secondary); }
	.empty {
		padding: 10px;
		color: var(--text-secondary);
		font-size: 0.9rem;
	}
</style>
