<script lang="ts">
	import { get } from 'svelte/store';
	import { availableModels } from '$lib/stores/models';
	import { conversations, columnCount } from '$lib/stores/chat';
</script>

<section class="card" style="margin-bottom: 16px;">
	<h1 style="margin-top: 0;">Prism UI</h1>
	<p style="margin-bottom: 0; color: var(--text-secondary);">
		Frontend shell is active. Multi-column chat components are implemented in Phase 6.
	</p>
</section>

<section class="card" style="display: grid; gap: 12px;">
	<div>
		<strong>Available Models</strong>
		<p style="margin: 6px 0 0; color: var(--text-secondary);">
			{get(availableModels).length} loaded
		</p>
	</div>
	<div>
		<strong>Conversations</strong>
		<p style="margin: 6px 0 0; color: var(--text-secondary);">{get(conversations).length} loaded</p>
	</div>
	<div>
		<strong>Column Mode</strong>
		<p style="margin: 6px 0 0; color: var(--text-secondary);">{$columnCount} columns</p>
	</div>
</section>
