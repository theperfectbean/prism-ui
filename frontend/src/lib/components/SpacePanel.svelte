<script lang="ts">
	import { createEventDispatcher } from 'svelte';
	import type { DocumentSummary, Space } from '$lib/api';

	export let active: Space | null = null;
	export let documents: DocumentSummary[] = [];
	export let attachedDocumentIDs: string[] = [];

	const dispatch = createEventDispatcher<{
		save: { id: string; name: string; instructions: string; document_ids: string[] };
		delete: { id: string };
	}>();

	let name = '';
	let instructions = '';
	let selected = new Set<string>();

	$: if (active) {
		name = active.name;
		instructions = active.instructions;
		selected = new Set(attachedDocumentIDs);
	}

	function toggleDocument(id: string) {
		if (selected.has(id)) {
			selected.delete(id);
		} else {
			selected.add(id);
		}
		selected = new Set(selected);
	}

	function save() {
		if (!active) return;
		dispatch('save', {
			id: active.id,
			name: name.trim(),
			instructions,
			document_ids: Array.from(selected)
		});
	}
</script>

{#if active}
	<div class="space-panel">
		<h3>Space</h3>
		<input bind:value={name} placeholder="Space name" />
		<textarea bind:value={instructions} rows="5" placeholder="Instructions for this space..."></textarea>
		<div class="docs">
			<p>Attached documents</p>
			{#each documents as doc}
				<label>
					<input type="checkbox" checked={selected.has(doc.id)} on:change={() => toggleDocument(doc.id)} />
					<span>{doc.filename}</span>
				</label>
			{/each}
		</div>
		<div class="actions">
			<button type="button" on:click={save}>Save</button>
			<button type="button" class="danger" on:click={() => dispatch('delete', { id: active.id })}>Delete</button>
		</div>
	</div>
{/if}

<style>
	.space-panel {
		border: 1px solid var(--border);
		border-radius: 12px;
		padding: 12px;
		margin-top: 12px;
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	input, textarea {
		border: 1px solid var(--border);
		background: var(--bg-surface);
		color: var(--text-primary);
		border-radius: 8px;
		padding: 8px;
	}
	.docs {
		display: flex;
		flex-direction: column;
		gap: 6px;
		max-height: 180px;
		overflow: auto;
	}
	.docs label {
		display: flex;
		gap: 8px;
		align-items: center;
		font-size: 0.9rem;
	}
	.actions { display: flex; gap: 8px; }
	button {
		border: none;
		border-radius: 8px;
		padding: 8px 10px;
		background: var(--bg-secondary);
		color: var(--text-primary);
		cursor: pointer;
	}
	button.danger { color: #ef4444; }
</style>
