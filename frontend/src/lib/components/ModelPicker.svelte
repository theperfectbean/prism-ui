<script lang="ts">
	import { createEventDispatcher } from 'svelte';
	import { onMount } from 'svelte';
	import type { ActiveModelInfo } from '$lib/api';
	import { getCuratedModels } from '$lib/models/curated';

	export let models: ActiveModelInfo[] = [];
	export let value = '';

	const dispatch = createEventDispatcher<{ select: { model: string } }>();
	let open = false;
	let rootEl: HTMLDivElement;

	$: curatedModels = getCuratedModels(models);

	function selectModel(model: string) {
		dispatch('select', { model });
		open = false;
	}

	function toggleOpen() {
		open = !open;
	}

	function onWindowKeydown(event: KeyboardEvent) {
		if (!open) return;
		if (event.key === 'Escape') {
			open = false;
		}
	}

	onMount(() => {
		const onDocClick = (event: MouseEvent) => {
			if (!rootEl?.contains(event.target as Node)) {
				open = false;
			}
		};

		document.addEventListener('click', onDocClick);
		return () => document.removeEventListener('click', onDocClick);
	});

	$: if (curatedModels.length > 0 && !curatedModels.some((model) => model.id === value)) {
		dispatch('select', { model: curatedModels[0].id });
	}
</script>

<svelte:window on:keydown={onWindowKeydown} />

<div class="picker-wrap" aria-label="Model picker" bind:this={rootEl}>
	<button type="button" class="model-trigger" on:click={toggleOpen} aria-haspopup="menu" aria-expanded={open}>
		Model ▾
	</button>
	{#if open}
		<div class="menu" role="menu" aria-label="Select model">
			{#if curatedModels.length === 0}
				<span class="empty">Model unavailable</span>
			{:else}
				{#each curatedModels as model}
					<button
						type="button"
						class="item"
						class:active={model.id === value}
						on:click={() => selectModel(model.id)}
						role="menuitemradio"
						aria-checked={model.id === value}
					>
						{model.display_name}
					</button>
				{/each}
			{/if}
		</div>
	{/if}
</div>

<style>
	.picker-wrap {
		position: relative;
		display: inline-flex;
	}

	.model-trigger {
		border: 1px solid var(--border);
		background: transparent;
		color: var(--text-secondary);
		padding: 6px 10px;
		border-radius: 999px;
		font-size: 0.8rem;
		line-height: 1.1;
		cursor: pointer;
		white-space: nowrap;
	}

	.model-trigger:hover {
		background: var(--bg-secondary);
	}

	.menu {
		position: absolute;
		right: 0;
		top: calc(100% + 6px);
		min-width: 190px;
		padding: 6px;
		border-radius: 10px;
		border: 1px solid var(--border);
		background: var(--bg-surface);
		box-shadow: 0 8px 18px rgba(0, 0, 0, 0.12);
		display: flex;
		flex-direction: column;
		gap: 2px;
		z-index: 20;
	}

	.item {
		width: 100%;
		border: none;
		background: transparent;
		color: var(--text-secondary);
		text-align: left;
		font-size: 0.82rem;
		line-height: 1.2;
		padding: 7px 8px;
		border-radius: 8px;
		cursor: pointer;
	}

	.item:hover {
		background: var(--bg-secondary);
	}

	.item.active {
		background: color-mix(in oklab, var(--accent) 16%, transparent);
		color: var(--text-primary);
	}

	.empty {
		padding: 7px 8px;
		color: var(--text-secondary);
		font-size: 0.78rem;
	}
</style>
