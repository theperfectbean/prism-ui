<script lang="ts">
	import { afterUpdate, createEventDispatcher } from 'svelte';
	import type { ChatMessage, Role } from '$lib/api';
	import SkeletonLoader from '$lib/components/SkeletonLoader.svelte';

	export let model = '';
	export let roleId: string | null = null;
	export let modelOptions: string[] = [];
	export let roleOptions: Role[] = [];
	export let messages: ChatMessage[] = [];
	export let isStreaming = false;
	export let error: string | null = null;

	const dispatch = createEventDispatcher<{
		modelChange: { model: string };
		roleChange: { roleId: string | null };
	}>();

	let scrollerEl: HTMLDivElement;
	let autoScroll = true;
	let lastMessageCount = 0;

	function onScroll() {
		if (!scrollerEl) return;
		const threshold = 40;
		autoScroll = scrollerEl.scrollTop + scrollerEl.clientHeight >= scrollerEl.scrollHeight - threshold;
	}

	afterUpdate(() => {
		if (!scrollerEl) return;
		if (autoScroll && messages.length >= lastMessageCount) {
			scrollerEl.scrollTop = scrollerEl.scrollHeight;
		}
		lastMessageCount = messages.length;
	});

	function updateModel(event: Event) {
		const value = (event.currentTarget as HTMLSelectElement).value;
		dispatch('modelChange', { model: value });
	}

	function updateRole(event: Event) {
		const value = (event.currentTarget as HTMLSelectElement).value;
		dispatch('roleChange', { roleId: value === '' ? null : value });
	}
</script>

<section class="column">
	<header class="column-header">
		<div class="selectors">
			<select value={model} on:change={updateModel}>
				{#each modelOptions as option}
					<option value={option}>{option}</option>
				{/each}
			</select>
			<select value={roleId ?? ''} on:change={updateRole}>
				<option value="">Default</option>
				{#each roleOptions as role}
					<option value={role.id}>{role.name}</option>
				{/each}
			</select>
			<slot name="actions"></slot>
		</div>
	</header>

	<div class="messages" bind:this={scrollerEl} on:scroll={onScroll} aria-live={isStreaming ? 'polite' : undefined}>
		{#if messages.length === 0}
			<p class="empty">Start the conversation.</p>
		{/if}
		{#each messages as message}
			<article class="bubble" class:user={message.role === 'user'} aria-label={`${message.role} message`}>
				<div class="label">{message.role}</div>
				<div class="content">{message.content}</div>
			</article>
		{/each}
		{#if isStreaming}
			<SkeletonLoader />
		{/if}
		{#if error}
			<p class="error">{error}</p>
		{/if}
	</div>
</section>

<style>
	.column {
		display: flex;
		flex-direction: column;
		min-height: 520px;
		padding: 0;
		overflow: hidden;
		background: var(--bg-primary);
		border-right: 1px solid color-mix(in oklab, var(--border) 50%, transparent);
	}

	.column:last-child {
		border-right: none;
	}

	.column-header {
		position: sticky;
		top: 0;
		z-index: 10;
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 10px;
		padding: 8px 12px;
		border-bottom: 1px solid color-mix(in oklab, var(--border) 50%, transparent);
		background: color-mix(in oklab, var(--bg-primary) 80%, transparent);
		backdrop-filter: blur(8px);
		-webkit-backdrop-filter: blur(8px);
	}

	.selectors {
		display: flex;
		gap: 8px;
		align-items: center;
		flex-wrap: wrap;
	}

	select {
		border: 1px solid var(--border);
		border-radius: 8px;
		padding: 6px 8px;
		background: transparent;
	}

	.messages {
		flex: 1;
		overflow-y: auto;
		padding: 12px;
		display: grid;
		gap: 10px;
	}

	.empty {
		margin: 0;
		color: var(--text-secondary);
	}

	.bubble {
		border: none;
		border-radius: 10px;
		padding: 10px 14px;
		background: var(--bg-surface);
	}

	.bubble.user {
		background: color-mix(in oklab, var(--accent) 15%, transparent);
	}

	.label {
		font-size: 0.72rem;
		text-transform: uppercase;
		letter-spacing: 0.03em;
		color: var(--text-secondary);
		margin-bottom: 6px;
	}

	.content {
		white-space: pre-wrap;
		line-height: 1.45;
	}

	.error {
		margin: 0;
		color: #ef4444;
	}
</style>
