<script lang="ts">
	import SkeletonLoader from '$lib/components/SkeletonLoader.svelte';
	import type { ConversationTurn } from '$lib/stores/chat';

	export let responses: ConversationTurn['responses'] = [];
	
	let activeIndex = 0;
	
	$: safeIndex = activeIndex >= responses.length ? 0 : activeIndex;
	$: activeResponse = responses[safeIndex];
</script>

<div class="comparison-container card">
	{#if responses.length > 1}
		<div class="tabs" role="tablist">
			{#each responses as response, i}
				<button 
					type="button" 
					role="tab" 
					aria-selected={safeIndex === i}
					class="tab-btn" 
					class:active={safeIndex === i}
					on:click={() => (activeIndex = i)}
				>
					{response.model}
					{#if response.isStreaming}
						<span class="pulse"></span>
					{/if}
				</button>
			{/each}
		</div>
	{/if}

	{#if activeResponse}
		<div class="response-content">
			{#if activeResponse.content}
				<div class="content markdown-body">{activeResponse.content}</div>
			{/if}
			{#if activeResponse.isStreaming}
				<SkeletonLoader />
			{/if}
			{#if activeResponse.error}
				<p class="error">{activeResponse.error}</p>
			{/if}
			{#if !activeResponse.content && !activeResponse.isStreaming && !activeResponse.error}
				<p class="empty">No response generated.</p>
			{/if}
		</div>
	{/if}
</div>

<style>
	.comparison-container {
		margin-bottom: 24px;
		display: flex;
		flex-direction: column;
		overflow: hidden;
		padding: 0;
		border: 1px solid var(--border);
	}

	.tabs {
		display: flex;
		border-bottom: 1px solid var(--border);
		background: color-mix(in oklab, var(--bg-surface) 80%, var(--bg-secondary));
		overflow-x: auto;
	}

	.tab-btn {
		flex: 1;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 8px;
		padding: 12px 16px;
		background: transparent;
		border: none;
		border-bottom: 2px solid transparent;
		color: var(--text-secondary);
		font-size: 0.9rem;
		cursor: pointer;
		white-space: nowrap;
		transition: all 0.2s ease;
	}

	.tab-btn:hover {
		background: color-mix(in oklab, var(--bg-surface) 50%, transparent);
		color: var(--text-primary);
	}

	.tab-btn.active {
		color: var(--text-primary);
		border-bottom-color: var(--accent);
		background: var(--bg-surface);
		font-weight: 500;
	}

	.response-content {
		padding: 20px;
		min-height: 100px;
	}

	.content {
		white-space: pre-wrap;
		line-height: 1.6;
		color: var(--text-primary);
	}

	.pulse {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--accent);
		animation: pulse 1.5s cubic-bezier(0.4, 0, 0.6, 1) infinite;
	}

	@keyframes pulse {
		0%, 100% { opacity: 1; }
		50% { opacity: .5; }
	}

	.error {
		color: #ef4444;
		margin: 0;
	}

	.empty {
		color: var(--text-secondary);
		margin: 0;
		font-style: italic;
	}
</style>
