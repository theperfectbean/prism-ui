<script lang="ts">
	import { createEventDispatcher } from 'svelte';
	import { availableModels } from '$lib/stores/models';
	import { selectedModel } from '$lib/stores/chat';
	import ModelPicker from './ModelPicker.svelte';

	const dispatch = createEventDispatcher<{
		send: { text: string; mode: 'web' | 'academic' | 'files' };
		upload: { file: File };
	}>();

	export let disabled = false;
	let text = '';
	let mode: 'web' | 'academic' | 'files' = 'web';
	let advancedOpen = false;
	let textareaEl: HTMLTextAreaElement;
	let fileInputEl: HTMLInputElement;
	let resizeFrame = 0;

	const modes: Array<{ label: string; value: 'web' | 'academic' | 'files' }> = [
		{ label: 'Web', value: 'web' },
		{ label: 'Academic', value: 'academic' },
		{ label: 'Files', value: 'files' }
	];

	const starterQueries = [
		'What are the latest breakthroughs in battery technology?',
		'Explain current trends in AI safety research.',
		'What macro factors are moving global markets this week?',
		'What does recent evidence say about sleep and longevity?'
	];

	function autoresize() {
		if (!textareaEl) return;
		if (resizeFrame) {
			cancelAnimationFrame(resizeFrame);
		}
		resizeFrame = requestAnimationFrame(() => {
			textareaEl.style.height = '0px';
			textareaEl.style.height = `${Math.min(textareaEl.scrollHeight, 200)}px`;
		});
	}

	function submit() {
		const value = text.trim();
		if (!value || disabled) return;
		dispatch('send', { text: value, mode });
		text = '';
		autoresize();
	}

	function onKeydown(event: KeyboardEvent) {
		if (event.key === 'Enter' && !event.shiftKey) {
			event.preventDefault();
			submit();
		}
	}

	function openPicker() {
		fileInputEl?.click();
	}

	function onPickFile(event: Event) {
		const input = event.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		dispatch('upload', { file });
		input.value = '';
	}

	function onModelSelect(event: CustomEvent<{ model: string }>) {
		selectedModel.set(event.detail.model);
	}

	function applyStarterQuery(query: string) {
		if (disabled) return;
		text = query;
		autoresize();
		textareaEl?.focus();
	}
</script>

<div class="unified-input-container">
	<div class="mode-row" role="tablist" aria-label="Search mode">
		{#each modes as item}
			<button
				type="button"
				class="mode-pill"
				class:active={mode === item.value}
				on:click={() => (mode = item.value)}
				disabled={disabled}
			>
				{item.label}
			</button>
		{/each}
	</div>

	<textarea
		bind:this={textareaEl}
		bind:value={text}
		on:input={autoresize}
		on:keydown={onKeydown}
		rows="1"
		placeholder="Ask anything..."
		disabled={disabled}
	></textarea>
	<div class="control-bar">
		<div class="left-controls">
			<button type="button" class="ghost attach" on:click={openPicker} disabled={disabled}>Attach</button>
		</div>
		<div class="right-controls">
			<button
				type="button"
				class="ghost advanced"
				on:click={() => (advancedOpen = !advancedOpen)}
				disabled={disabled}
			>
				Advanced
			</button>
			<button type="button" class="send" on:click={submit} disabled={disabled || text.trim().length === 0}>
				Research
			</button>
		</div>
	</div>
	{#if advancedOpen}
		<div class="advanced-row">
			<ModelPicker models={$availableModels} value={$selectedModel} on:select={onModelSelect} />
		</div>
	{/if}

	<div class="starter-grid" aria-label="Suggested starter queries">
		{#each starterQueries as query}
			<button type="button" class="starter-pill" on:click={() => applyStarterQuery(query)} disabled={disabled}>
				{query}
			</button>
		{/each}
	</div>

	<input bind:this={fileInputEl} type="file" hidden on:change={onPickFile} />
</div>

<style>
	.unified-input-container {
		display: flex;
		flex-direction: column;
		background: var(--bg-surface, #ffffff);
		border-radius: 1.5rem;
		box-shadow: 0 4px 24px rgba(0, 0, 0, 0.08), 0 2px 8px rgba(0, 0, 0, 0.04);
		padding: 18px;
		width: 100%;
		max-width: 920px;
		margin: 0 auto;
		border: none;
	}
	
	:global([data-theme="dark"]) .unified-input-container {
		box-shadow: 0 8px 32px rgba(0, 0, 0, 0.2);
	}

	.mode-row {
		display: flex;
		gap: 8px;
		margin-bottom: 12px;
		flex-wrap: wrap;
	}

	.mode-pill {
		border: 1px solid var(--border);
		background: transparent;
		color: var(--text-secondary);
		padding: 6px 12px;
		border-radius: 999px;
		font-size: 0.82rem;
		min-height: 34px;
	}

	.mode-pill.active {
		background: color-mix(in oklab, var(--accent) 20%, transparent);
		color: var(--text-primary);
		border-color: color-mix(in oklab, var(--accent) 70%, var(--border));
	}

	textarea {
		resize: none;
		max-height: 200px;
		min-height: 72px;
		padding: 10px 12px;
		border: none;
		background: transparent;
		color: var(--text-primary);
		font-family: inherit;
		font-size: 1.05rem;
		line-height: 1.5;
		flex-grow: 1;
	}

	textarea::placeholder {
		color: var(--text-secondary);
	}

	textarea:focus {
		outline: none;
	}

	.control-bar {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding-top: 10px;
		margin-top: 4px;
	}

	button {
		border: none;
		border-radius: 999px;
		padding: 8px 16px;
		font-size: 0.9rem;
		font-weight: 500;
		cursor: pointer;
		transition: background 0.2s, opacity 0.2s;
	}

	button.send {
		background: color-mix(in oklab, var(--accent) 24%, var(--bg-surface));
		color: var(--text-primary);
	}
	
	button.send:not(:disabled):hover {
		background: color-mix(in oklab, var(--bg-primary) 80%, var(--accent));
	}

	button.ghost {
		background: transparent;
		color: var(--text-secondary);
	}
	
	button.ghost:not(:disabled):hover {
		background: var(--bg-secondary);
	}

	button:disabled {
		opacity: 0.5;
		cursor: not-allowed;
	}

	.left-controls {
		display: flex;
		align-items: center;
	}

	.right-controls {
		display: flex;
		align-items: center;
		gap: 8px;
	}

	.advanced {
		font-size: 0.82rem;
		opacity: 0.78;
	}

	.advanced-row {
		display: flex;
		justify-content: flex-end;
		padding-top: 8px;
	}

	.starter-grid {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 8px;
		margin-top: 14px;
	}

	.starter-pill {
		text-align: left;
		border: 1px solid var(--border);
		background: transparent;
		color: var(--text-secondary);
		padding: 10px 12px;
		border-radius: 10px;
		line-height: 1.35;
		font-size: 0.85rem;
		min-height: 36px;
	}

	.starter-pill:hover {
		background: var(--bg-secondary);
		color: var(--text-primary);
	}

	@media (max-width: 768px) {
		.unified-input-container {
			padding: 14px;
		}

		.starter-grid {
			grid-template-columns: 1fr;
		}
	}

</style>
