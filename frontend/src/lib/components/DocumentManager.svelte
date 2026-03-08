<script lang="ts">
	import { createEventDispatcher, onMount } from 'svelte';
	import {
		deleteDocument,
		fetchDocuments,
		submitUrl,
		uploadDocument,
		type DocumentSummary
	} from '$lib/api';

	export let open = false;

	const dispatch = createEventDispatcher<{
		close: void;
		updated: void;
	}>();

	let documents: DocumentSummary[] = [];
	let loading = false;
	let error = '';
	let url = '';
	let urlBusy = false;
	let uploadBusy = false;
	let fileInput: HTMLInputElement;

	onMount(() => {
		if (open) {
			void loadDocuments();
		}
	});

	$: if (open) {
		void loadDocuments();
	}

	async function loadDocuments() {
		if (!open) {
			return;
		}
		loading = true;
		error = '';
		try {
			documents = await fetchDocuments();
		} catch (err) {
			error = err instanceof Error ? err.message : 'Failed to load documents';
		} finally {
			loading = false;
		}
	}

	function close() {
		dispatch('close');
	}

	async function onPickFile(event: Event) {
		const input = event.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		await uploadSingleFile(file);
		input.value = '';
	}

	async function uploadSingleFile(file: File) {
		uploadBusy = true;
		error = '';
		try {
			await uploadDocument(file);
			await loadDocuments();
			dispatch('updated');
		} catch (err) {
			error = err instanceof Error ? err.message : 'Upload failed';
		} finally {
			uploadBusy = false;
		}
	}

	function openPicker() {
		fileInput?.click();
	}

	async function handleDrop(event: DragEvent) {
		event.preventDefault();
		const file = event.dataTransfer?.files?.[0];
		if (!file) return;
		await uploadSingleFile(file);
	}

	function preventDefaults(event: DragEvent) {
		event.preventDefault();
	}

	async function ingestUrl() {
		const value = url.trim();
		if (!value || urlBusy) return;
		urlBusy = true;
		error = '';
		try {
			await submitUrl(value);
			url = '';
			await loadDocuments();
			dispatch('updated');
		} catch (err) {
			error = err instanceof Error ? err.message : 'Failed to fetch URL';
		} finally {
			urlBusy = false;
		}
	}

	async function removeDocument(id: string) {
		try {
			await deleteDocument(id);
			documents = documents.filter((document) => document.id !== id);
			dispatch('updated');
		} catch (err) {
			error = err instanceof Error ? err.message : 'Delete failed';
		}
	}

	function onOverlayClick(event: MouseEvent) {
		if (event.target === event.currentTarget) {
			close();
		}
	}
</script>

{#if open}
	<div class="overlay" role="presentation" on:click={onOverlayClick}>
		<section class="panel" role="dialog" aria-modal="true" tabindex="-1">
			<header>
				<h2>Your Files</h2>
				<button type="button" on:click={close}>Close</button>
			</header>

			{#if error}
				<p class="error">{error}</p>
			{/if}

			<div
				class="dropzone"
				role="button"
				tabindex="0"
				aria-label="Drop files to upload"
				on:dragover={preventDefaults}
				on:dragleave={preventDefaults}
				on:drop={handleDrop}
				on:keydown={(event) => {
					if (event.key === 'Enter' || event.key === ' ') {
						event.preventDefault();
						openPicker();
					}
				}}
			>
				<p>Drop files here or</p>
				<button type="button" on:click={openPicker} disabled={uploadBusy}>
					{uploadBusy ? 'Uploading...' : 'Browse files'}
				</button>
				<input
					bind:this={fileInput}
					hidden
					type="file"
					accept=".pdf,.txt,.md,.docx,.html"
					on:change={onPickFile}
				/>
			</div>

			<div class="url-row">
				<input bind:value={url} placeholder="https://example.com" />
				<button type="button" on:click={ingestUrl} disabled={urlBusy || !url.trim()}>
					{urlBusy ? 'Fetching...' : 'Fetch'}
				</button>
			</div>

			<div class="docs">
				{#if loading}
					<p class="muted">Loading files...</p>
				{:else if documents.length === 0}
					<p class="muted">Upload files to give your assistants more context.</p>
				{:else}
					{#each documents as doc}
						<div class="doc-card">
							<div class="meta">
								<div class="name">{doc.filename}</div>
								<div class="sub">{doc.content_type} • {doc.chunk_count} pieces</div>
							</div>
							<button type="button" on:click={() => removeDocument(doc.id)}>Delete</button>
						</div>
					{/each}
				{/if}
			</div>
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
		z-index: 45;
	}

	.panel {
		width: min(760px, 92vw);
		max-height: 88vh;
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

	.dropzone {
		border: 1px dashed var(--border);
		border-radius: 12px;
		padding: 18px;
		display: flex;
		align-items: center;
		gap: 10px;
		justify-content: center;
	}

	.dropzone p {
		margin: 0;
		color: var(--text-secondary);
	}

	.url-row {
		display: grid;
		grid-template-columns: 1fr auto;
		gap: 8px;
	}

	input,
	button {
		border: 1px solid var(--border);
		border-radius: 10px;
		background: transparent;
		padding: 10px;
		color: inherit;
	}

	button {
		cursor: pointer;
	}

	.docs {
		display: grid;
		gap: 8px;
	}

	.doc-card {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 10px;
		padding: 10px;
		border: 1px solid var(--border);
		border-radius: 10px;
	}

	.meta {
		min-width: 0;
	}

	.name {
		font-weight: 600;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.sub {
		font-size: 0.8rem;
		color: var(--text-secondary);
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
