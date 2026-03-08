<script lang="ts">
	import { createEventDispatcher } from 'svelte';
	import type { DocumentSummary, Role } from '$lib/api';

	export let open = false;
	export let role: Role | null = null;
	export let documents: DocumentSummary[] = [];
	export let busy = false;
	export let error = '';

	const dispatch = createEventDispatcher<{
		close: void;
		save: { id: string | null; name: string; rules: string; default_files: string[] };
	}>();

	let name = '';
	let rules = '';
	let selectedFiles: string[] = [];

	$: if (open) {
		name = role?.name ?? '';
		rules = role?.rules ?? '';
		selectedFiles = [...(role?.default_files ?? [])];
	}

	function toggleFile(id: string) {
		if (selectedFiles.includes(id)) {
			selectedFiles = selectedFiles.filter((item) => item !== id);
			return;
		}
		selectedFiles = [...selectedFiles, id];
	}

	function save() {
		dispatch('save', {
			id: role?.id ?? null,
			name: name.trim(),
			rules: rules.trim(),
			default_files: selectedFiles
		});
	}

	function handleOverlayClick(event: MouseEvent) {
		if (event.target === event.currentTarget) {
			dispatch('close');
		}
	}
</script>

{#if open}
	<div class="overlay" role="presentation" on:click={handleOverlayClick}>
		<section class="panel" role="dialog" aria-modal="true" tabindex="-1">
			<header>
				<h2>{role ? 'Edit role' : 'Create role'}</h2>
				<button type="button" on:click={() => dispatch('close')}>Close</button>
			</header>

			{#if error}
				<p class="error">{error}</p>
			{/if}

			<label>
				<span>Role Name</span>
				<input bind:value={name} placeholder="Research Helper" />
			</label>

			<label>
				<span>Behavioral Rules</span>
				<textarea bind:value={rules} rows="7" placeholder="How should this assistant behave?"></textarea>
			</label>

			<fieldset>
				<legend>Default Files</legend>
				{#if documents.length === 0}
					<p class="muted">No uploaded files yet.</p>
				{:else}
					<div class="file-grid">
						{#each documents as document}
							<label class="file-item">
								<input
									type="checkbox"
									checked={selectedFiles.includes(document.id)}
									on:change={() => toggleFile(document.id)}
								/>
								<span>{document.filename}</span>
							</label>
						{/each}
					</div>
				{/if}
			</fieldset>

			<footer>
				<button type="button" on:click={() => dispatch('close')} disabled={busy}>Cancel</button>
				<button type="button" class="save" on:click={save} disabled={busy || !name.trim()}>
					{busy ? 'Saving...' : 'Save'}
				</button>
			</footer>
		</section>
	</div>
{/if}

<style>
	.overlay {
		position: fixed;
		inset: 0;
		background: rgba(2, 6, 23, 0.6);
		display: grid;
		place-items: center;
		z-index: 40;
	}

	.panel {
		width: min(680px, 92vw);
		max-height: 86vh;
		overflow: auto;
		background: var(--bg-surface);
		border: 1px solid var(--border);
		border-radius: 14px;
		padding: 16px;
		display: grid;
		gap: 12px;
	}

	header {
		display: flex;
		justify-content: space-between;
		align-items: center;
	}

	h2 {
		margin: 0;
		font-size: 1.05rem;
	}

	label {
		display: grid;
		gap: 6px;
	}

	input,
	textarea {
		border: 1px solid var(--border);
		background: transparent;
		border-radius: 10px;
		padding: 10px;
	}

	fieldset {
		border: 1px solid var(--border);
		border-radius: 10px;
		padding: 10px;
		display: grid;
		gap: 10px;
	}

	legend {
		padding: 0 6px;
		color: var(--text-secondary);
	}

	.file-grid {
		display: grid;
		gap: 8px;
	}

	.file-item {
		display: flex;
		align-items: center;
		gap: 8px;
		padding: 8px;
		border: 1px solid var(--border);
		border-radius: 8px;
	}

	footer {
		display: flex;
		justify-content: flex-end;
		gap: 8px;
	}

	button {
		border: 1px solid var(--border);
		background: transparent;
		border-radius: 10px;
		padding: 8px 12px;
		cursor: pointer;
	}

	button.save {
		background: color-mix(in oklab, var(--accent) 20%, transparent);
	}

	.error {
		margin: 0;
		color: #ef4444;
	}

	.muted {
		margin: 0;
		color: var(--text-secondary);
	}
</style>
