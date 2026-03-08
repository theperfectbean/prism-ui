<script lang="ts">
	import { columnCount } from '$lib/stores/chat';

	function setCount(value: 2 | 3) {
		columnCount.set(value);
	}
</script>

<div class="selector" role="group" aria-label="Column count">
	<button type="button" class:active={$columnCount === 2} on:click={() => setCount(2)}>2</button>
	<button type="button" class:active={$columnCount === 3} on:click={() => setCount(3)}>3</button>
</div>

<style>
	.selector {
		display: inline-flex;
		border: 1px solid var(--border);
		border-radius: 10px;
		overflow: hidden;
	}

	button {
		border: 0;
		background: transparent;
		color: var(--text-secondary);
		padding: 6px 12px;
		cursor: pointer;
	}

	button.active {
		background: color-mix(in oklab, var(--accent) 18%, transparent);
		color: var(--text-primary);
	}
</style>
