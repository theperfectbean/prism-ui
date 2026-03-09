<script lang="ts">
	export let model = '';
	export let content = '';
	export let isStreaming = false;
	export let error = '';

	async function copyContent() {
		if (!content) return;
		await navigator.clipboard.writeText(content);
	}
</script>

<div class="response">
	<div class="response-head">
		<span class="model">{model || 'Assistant'}</span>
		<button type="button" on:click={copyContent} disabled={!content}>Copy</button>
	</div>

	{#if error}
		<p class="error">{error}</p>
	{:else}
		<div class="body">{content}</div>
		{#if isStreaming}
			<div class="streaming">Generating…</div>
		{/if}
	{/if}
</div>

<style>
	.response {
		background: var(--bg-surface);
		border: 1px solid var(--border);
		border-radius: 14px;
		padding: 14px;
	}
	.response-head {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: 10px;
	}
	.model {
		font-size: 0.8rem;
		text-transform: uppercase;
		letter-spacing: 0.04em;
		color: var(--text-secondary);
	}
	button {
		border: none;
		background: var(--bg-secondary);
		color: var(--text-primary);
		padding: 6px 10px;
		border-radius: 999px;
		cursor: pointer;
	}
	.body {
		white-space: pre-wrap;
		line-height: 1.55;
	}
	.error {
		margin: 0;
		color: #ef4444;
	}
	.streaming {
		margin-top: 8px;
		font-size: 0.85rem;
		color: var(--text-secondary);
	}
</style>
