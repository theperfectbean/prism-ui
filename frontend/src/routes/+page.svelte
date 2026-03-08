<script lang="ts">
	import ChatColumn from '$lib/components/ChatColumn.svelte';
	import ChatInput from '$lib/components/ChatInput.svelte';
	import ColumnSelector from '$lib/components/ColumnSelector.svelte';
	import { fetchConversation, streamChat, uploadDocument } from '$lib/api';
	import { activeRole, roles } from '$lib/stores/roles';
	import { availableModels } from '$lib/stores/models';
	import { activeConversation, columnCount, columns } from '$lib/stores/chat';
	import type { ChatMessage, ConversationMessage, StreamEvent } from '$lib/api';
 	import { onMount } from 'svelte';

	let requestError = '';
	let columnErrors: string[] = [];
	let toastMessage = '';
	let mobileMode = false;
	let activeMobileColumn = 0;
	let lastSentText = '';
	let toastTimer: ReturnType<typeof setTimeout> | null = null;
	let loadingConversationId: string | null = null;

	$: modelOptions = $availableModels.map((model) => model.id);
	$: visibleColumns = mobileMode ? $columns.slice(activeMobileColumn, activeMobileColumn + 1) : $columns.slice(0, $columnCount);
	$: isAnyStreaming = visibleColumns.some((column) => column.isStreaming);
	$: if (mobileMode && activeMobileColumn >= $columnCount) {
		activeMobileColumn = 0;
	}

	$: if ($activeConversation && $activeConversation !== loadingConversationId) {
		void hydrateConversation($activeConversation);
	}

	onMount(() => {
		const media = window.matchMedia('(max-width: 767px)');
		const apply = () => {
			mobileMode = media.matches;
		};
		apply();
		media.addEventListener('change', apply);
		return () => media.removeEventListener('change', apply);
	});

	$: {
		if ($columns.length < $columnCount) {
			columns.update((items) => {
				const next = [...items];
				while (next.length < $columnCount) {
					next.push({
						model: modelOptions[next.length] ?? modelOptions[0] ?? 'gpt-4o',
						roleId: null,
						messages: [],
						isStreaming: false
					});
				}
				return next;
			});
		}
	}

	function updateColumnModel(index: number, model: string) {
		columns.update((items) =>
			items.map((item, currentIndex) =>
				currentIndex === index
					? {
							...item,
							model
						}
					: item
			)
		);
	}

	function updateColumnRole(index: number, roleId: string | null) {
		columns.update((items) =>
			items.map((item, currentIndex) =>
				currentIndex === index
					? {
							...item,
							roleId
						}
					: item
			)
		);
	}

	async function handleSend(event: CustomEvent<{ text: string }>) {
		if (isAnyStreaming) {
			return;
		}
		lastSentText = event.detail.text;

		const message: ChatMessage = {
			role: 'user',
			content: event.detail.text
		};

		requestError = '';
		columnErrors = Array.from({ length: $columnCount }, () => '');

		columns.update((items) =>
			items.map((item, index) => {
				if (index >= $columnCount) {
					return item;
				}
				return {
					...item,
					messages: [...item.messages, message, { role: 'assistant', content: '' }],
					isStreaming: true
				};
			})
		);

		const selected = $columns.slice(0, $columnCount);
		const models = selected.map((column) => column.model);
		const roleId = selected[0]?.roleId ?? $activeRole ?? undefined;

		try {
			await streamChat(
				{
					conversation_id: $activeConversation ?? undefined,
					models,
					messages: [message],
					role_id: roleId ?? undefined
				},
				(streamEvent) => applyStreamEvent(streamEvent)
			);
		} catch (error) {
			requestError = error instanceof Error ? error.message : 'Failed to stream response';
			showToast('Network error. Please try again.');
			columns.update((items) =>
				items.map((item, index) => (index < $columnCount ? { ...item, isStreaming: false } : item))
			);
		}
	}

	function applyStreamEvent(event: StreamEvent) {
		if (event.conversation_id && !$activeConversation) {
			activeConversation.set(event.conversation_id);
		}

		if (typeof event.column !== 'number') {
			return;
		}

		if (event.error) {
			columnErrors[event.column] = event.error;
			showToast('A model request failed in one column.');
		}

		columns.update((items) =>
			items.map((item, index) => {
				if (index !== event.column) {
					return item;
				}

				const nextMessages = [...item.messages];
				const lastIndex = nextMessages.length - 1;
				if (lastIndex >= 0 && nextMessages[lastIndex].role === 'assistant' && event.token) {
					nextMessages[lastIndex] = {
						...nextMessages[lastIndex],
						content: `${nextMessages[lastIndex].content}${event.token}`
					};
				}

				return {
					...item,
					messages: nextMessages,
					isStreaming: event.done ? false : item.isStreaming
				};
			})
		);
	}

	async function handleUpload(event: CustomEvent<{ file: File }>) {
		requestError = '';
		try {
			await uploadDocument(event.detail.file);
			showToast('File uploaded. It will be used in future responses.');
		} catch (error) {
			requestError = error instanceof Error ? error.message : 'Failed to upload file';
			showToast('Upload failed. Please try again.');
		}
	}

	function showToast(message: string) {
		toastMessage = message;
		if (toastTimer) {
			clearTimeout(toastTimer);
		}
		toastTimer = setTimeout(() => {
			toastMessage = '';
		}, 5000);
	}

	async function retryLastMessage() {
		if (!lastSentText) return;
		await handleSend(new CustomEvent('send', { detail: { text: lastSentText } }));
	}

	async function hydrateConversation(conversationId: string) {
		loadingConversationId = conversationId;
		requestError = '';
		columnErrors = Array.from({ length: $columnCount }, () => '');

		try {
			const detail = await fetchConversation(conversationId);
			applyConversationMessages(detail.messages);
		} catch (error) {
			requestError = error instanceof Error ? error.message : 'Failed to load conversation';
		} finally {
			if (loadingConversationId === conversationId) {
				loadingConversationId = conversationId;
			}
		}
	}

	function applyConversationMessages(messages: ConversationMessage[]) {
		const nextMessages: ChatMessage[][] = Array.from({ length: $columnCount }, () => []);

		for (const message of messages) {
			if (message.role === 'user' || message.role === 'system') {
				for (let index = 0; index < $columnCount; index += 1) {
					nextMessages[index].push({ role: message.role, content: message.content });
				}
				continue;
			}

			const columnIndex = Number.isInteger(message.column_index) ? message.column_index : 0;
			if (columnIndex >= 0 && columnIndex < $columnCount) {
				nextMessages[columnIndex].push({ role: message.role, content: message.content });
			}
		}

		columns.update((items) =>
			items.map((item, index) =>
				index < $columnCount
					? {
							...item,
							messages: nextMessages[index],
							isStreaming: false
					  }
					: item
			)
		);
	}
</script>

<section class="chat-topbar card">
	<div>
		<h1>Prism UI</h1>
		<p>Compare model answers side by side.</p>
	</div>
	<ColumnSelector />
</section>

{#if mobileMode}
	<div class="mobile-tabs card" role="tablist" aria-label="Model output tabs">
		{#each $columns.slice(0, $columnCount) as column, index}
			<button
				type="button"
				role="tab"
				aria-selected={activeMobileColumn === index}
				class:active={activeMobileColumn === index}
				on:click={() => (activeMobileColumn = index)}
			>
				{column.model || `Column ${index + 1}`}
			</button>
		{/each}
	</div>
{/if}

{#if requestError}
	<p class="request-error">{requestError}</p>
{/if}

{#if toastMessage}
	<div class="toast" role="status" aria-live="polite">
		<span>{toastMessage}</span>
		<button type="button" on:click={retryLastMessage}>Retry</button>
	</div>
{/if}

{#if $columns.every((column) => column.messages.length === 0)}
	<section class="card empty-state">
		<p>Start a new chat to get going.</p>
	</section>
{/if}

<section class="chat-grid" style={`--col-count:${$columnCount};`}>
	{#each visibleColumns as column, index}
		<ChatColumn
			title={`Column ${index + 1}`}
			model={column.model}
			roleId={column.roleId}
			modelOptions={modelOptions}
			roleOptions={$roles}
			messages={column.messages}
			isStreaming={column.isStreaming}
			error={columnErrors[index] ?? null}
			on:modelChange={(event) => updateColumnModel(index, event.detail.model)}
			on:roleChange={(event) => updateColumnRole(index, event.detail.roleId)}
		/>
	{/each}
</section>

<section class="input-row">
	<ChatInput disabled={isAnyStreaming} on:send={handleSend} on:upload={handleUpload} />
</section>

<style>
	.chat-topbar {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
		margin-bottom: 12px;
	}

	.chat-topbar h1 {
		margin: 0;
		font-size: 1.1rem;
	}

	.chat-topbar p {
		margin: 4px 0 0;
		color: var(--text-secondary);
	}

	.request-error {
		color: #ef4444;
		margin: 0 0 10px;
	}

	.chat-grid {
		display: grid;
		grid-template-columns: repeat(var(--col-count), minmax(0, 1fr));
		gap: 12px;
		margin-bottom: 12px;
	}

	.mobile-tabs {
		display: none;
		gap: 8px;
		margin-bottom: 12px;
	}

	.mobile-tabs button {
		border: 1px solid var(--border);
		border-radius: 10px;
		background: transparent;
		padding: 10px 12px;
		cursor: pointer;
	}

	.mobile-tabs button.active {
		border-color: var(--accent);
		background: color-mix(in oklab, var(--accent) 16%, transparent);
	}

	.toast {
		position: fixed;
		right: 14px;
		bottom: 16px;
		z-index: 60;
		display: flex;
		align-items: center;
		gap: 8px;
		border: 1px solid var(--border);
		background: var(--bg-surface);
		padding: 10px 12px;
		border-radius: 10px;
		max-width: min(420px, 92vw);
	}

	.toast button {
		border: 1px solid var(--border);
		background: transparent;
		border-radius: 8px;
		padding: 6px 10px;
		cursor: pointer;
	}

	.empty-state p {
		margin: 0;
		color: var(--text-secondary);
	}

	.input-row {
		position: sticky;
		bottom: 0;
		padding-top: 4px;
		background: linear-gradient(180deg, transparent 0%, var(--bg-primary) 18%);
	}

	@media (max-width: 767px) {
		.mobile-tabs {
			display: grid;
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}

		.chat-grid {
			grid-template-columns: 1fr;
		}
	}
</style>
