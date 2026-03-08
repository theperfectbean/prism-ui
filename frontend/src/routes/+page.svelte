<script lang="ts">
	import ChatColumn from '$lib/components/ChatColumn.svelte';
	import ChatInput from '$lib/components/ChatInput.svelte';
	import ColumnSelector from '$lib/components/ColumnSelector.svelte';
	import { streamChat, uploadDocument } from '$lib/api';
	import { activeRole, roles } from '$lib/stores/roles';
	import { availableModels } from '$lib/stores/models';
	import { activeConversation, columnCount, columns } from '$lib/stores/chat';
	import type { ChatMessage, StreamEvent } from '$lib/api';

	let requestError = '';
	let columnErrors: string[] = [];

	$: modelOptions = $availableModels.map((model) => model.id);
	$: visibleColumns = $columns.slice(0, $columnCount);
	$: isAnyStreaming = visibleColumns.some((column) => column.isStreaming);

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
		} catch (error) {
			requestError = error instanceof Error ? error.message : 'Failed to upload file';
		}
	}
</script>

<section class="chat-topbar card">
	<div>
		<h1>Prism UI</h1>
		<p>Compare model answers side by side.</p>
	</div>
	<ColumnSelector />
</section>

{#if requestError}
	<p class="request-error">{requestError}</p>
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

	.input-row {
		position: sticky;
		bottom: 0;
		padding-top: 4px;
		background: linear-gradient(180deg, transparent 0%, var(--bg-primary) 18%);
	}
</style>
