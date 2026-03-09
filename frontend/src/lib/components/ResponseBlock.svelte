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
		<div class="sources">
			<div class="sources-label">Sources</div>
			<div class="sources-placeholder">Sources appear here when web or file context is used.</div>
		</div>
	{/if}
</div>

<style>
	.response {
		background: var(--bg-surface);
		border: 1px solid var(--border);
		border-radius: 16px;
		padding: 18px;
	}
	.response-head {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: 14px;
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
		line-height: 1.7;
		font-size: 1rem;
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

	.sources {
		margin-top: 18px;
		padding-top: 12px;
		border-top: 1px solid var(--border);
		display: grid;
		gap: 6px;
	}

	.sources-label {
		font-size: 0.78rem;
		text-transform: uppercase;
		letter-spacing: 0.05em;
		color: var(--text-secondary);
	}

	.sources-placeholder {
		font-size: 0.92rem;
		color: var(--text-secondary);
	}
</style>
