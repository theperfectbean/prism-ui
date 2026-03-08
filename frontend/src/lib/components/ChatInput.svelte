<script lang="ts">
	import { createEventDispatcher } from 'svelte';

	const dispatch = createEventDispatcher<{
		send: { text: string };
		upload: { file: File };
	}>();

	export let disabled = false;
	let text = '';
	let textareaEl: HTMLTextAreaElement;
	let fileInputEl: HTMLInputElement;
	let resizeFrame = 0;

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
		dispatch('send', { text: value });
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
</script>

<div class="input-wrap">
	<button type="button" class="ghost" on:click={openPicker} disabled={disabled}>Attach</button>
	<textarea
		bind:this={textareaEl}
		bind:value={text}
		on:input={autoresize}
		on:keydown={onKeydown}
		rows="1"
		placeholder="Ask anything"
		disabled={disabled}
	></textarea>
	<button type="button" class="send" on:click={submit} disabled={disabled || text.trim().length === 0}>
		Send
	</button>
	<input bind:this={fileInputEl} type="file" hidden on:change={onPickFile} />
</div>

<style>
	.input-wrap {
		position: relative;
		display: grid;
		grid-template-columns: auto 1fr auto;
		gap: 10px;
		padding: 8px 12px;
		border: none;
		border-radius: 16px;
		background: var(--bg-surface);
		box-shadow: 0 8px 32px rgba(0, 0, 0, 0.15);
		margin: 0 auto 24px auto;
		max-width: 800px;
	}

	textarea {
		resize: none;
		max-height: 200px;
		min-height: 42px;
		padding: 10px 12px;
		border: none;
		border-radius: 10px;
		background: transparent;
	}

	textarea:focus {
		outline: none;
	}

	button {
		border: 1px solid var(--border);
		border-radius: 10px;
		padding: 0 14px;
		cursor: pointer;
	}

	button.send {
		background: color-mix(in oklab, var(--accent) 25%, transparent);
	}

	button.ghost {
		background: transparent;
	}

	button:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}
</style>
