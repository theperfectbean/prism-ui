<script lang="ts">
	import ResponseBlock from '$lib/components/ResponseBlock.svelte';
	import ChatInput from '$lib/components/ChatInput.svelte';
	import SpacePanel from '$lib/components/SpacePanel.svelte';
	import {
		deleteSpace,
		fetchConversation,
		fetchDocuments,
		fetchSpace,
		streamChat,
		updateSpace,
		uploadDocument,
		type DocumentSummary,
		type Space
	} from '$lib/api';
	import { activeSpace, spaces } from '$lib/stores/spaces';
	import { activeConversation, selectedModel, turns, type ConversationTurn } from '$lib/stores/chat';
	import type { ChatMessage, ConversationMessage, StreamEvent } from '$lib/api';
	import { get } from 'svelte/store';

	let requestError = '';
	let toastMessage = '';
	let lastSentText = '';
	let lastSentMode: 'web' | 'academic' | 'files' = 'web';
	let toastTimer: ReturnType<typeof setTimeout> | null = null;
	let loadingConversationId: string | null = null;
	let loadingSpaceId: string | null = null;
	let allDocuments: DocumentSummary[] = [];
	let activeSpaceDetail: { space: Space; documentIDs: string[] } | null = null;

	$: isAnyStreaming = $turns.length > 0 && $turns[$turns.length - 1].response.isStreaming;
	$: selectedSpace = $spaces.find((space) => space.id === $activeSpace) ?? null;

	$: if ($activeConversation && $activeConversation !== loadingConversationId) {
		void hydrateConversation($activeConversation);
	}
	$: if ($activeSpace && $activeSpace !== loadingSpaceId) {
		void hydrateSpace($activeSpace);
	}

	async function handleSend(event: CustomEvent<{ text: string; mode: 'web' | 'academic' | 'files' }>) {
		if (isAnyStreaming) {
			return;
		}
		const userText = event.detail.text;
		const searchMode = event.detail.mode;
		lastSentText = userText;
		lastSentMode = searchMode;

		requestError = '';
		
		const newTurn: ConversationTurn = {
			id: crypto.randomUUID(),
			userMessage: userText,
			response: {
				model: $selectedModel,
				content: '',
				isStreaming: true
			}
		};

		turns.update(t => [...t, newTurn]);

		try {
			await streamChat(
				{
					conversation_id: $activeConversation ?? undefined,
					model: $selectedModel,
					messages: buildMessageHistory($turns),
					space_id: $activeSpace ?? undefined,
					search_mode: searchMode
				},
				(streamEvent) => applyStreamEvent(streamEvent)
			);
		} catch (error) {
			requestError = error instanceof Error ? error.message : 'Failed to stream response';
			showToast('Network error. Please try again.');
			turns.update(items => {
				const next = [...items];
				const last = next[next.length - 1];
				if (last) {
					last.response = { ...last.response, isStreaming: false };
				}
				return next;
			});
		}
	}

	function buildMessageHistory(allTurns: ConversationTurn[]): ChatMessage[] {
		const history: ChatMessage[] = [];
		for (const turn of allTurns) {
			if (turn.userMessage) {
				history.push({ role: 'user', content: turn.userMessage });
			}
			if (turn.response.content) {
				history.push({ role: 'assistant', content: turn.response.content });
			}
		}
		return history;
	}

	function applyStreamEvent(event: StreamEvent) {
		if (event.conversation_id && !$activeConversation) {
			activeConversation.set(event.conversation_id);
		}

		turns.update(items => {
			if (items.length === 0) return items;
			const next = [...items];
			const lastTurn = next[next.length - 1];
			const responseToUpdate = lastTurn.response;

			if (event.error) {
				responseToUpdate.error = event.error;
				responseToUpdate.isStreaming = false;
				showToast('Model request failed.');
			} else if (event.token) {
				responseToUpdate.content += event.token;
				if (event.model) {
					responseToUpdate.model = event.model;
				}
			}

			if (event.done) {
				responseToUpdate.isStreaming = false;
			}

			return next;
		});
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
		await handleSend(new CustomEvent('send', { detail: { text: lastSentText, mode: lastSentMode } }));
	}

	async function hydrateConversation(conversationId: string) {
		loadingConversationId = conversationId;
		requestError = '';
		turns.set([]);

		try {
			const detail = await fetchConversation(conversationId);
			applyConversationMessages(detail.messages);
		} catch (error) {
			requestError = error instanceof Error ? error.message : 'Failed to load conversation';
		} finally {
			if (loadingConversationId === conversationId) {
				loadingConversationId = null;
			}
		}
	}

	async function hydrateSpace(spaceID: string) {
		loadingSpaceId = spaceID;
		requestError = '';
		try {
			const detail = await fetchSpace(spaceID);
			activeSpaceDetail = {
				space: detail.space,
				documentIDs: detail.documents.map((document) => document.id)
			};
			allDocuments = await fetchDocuments();
		} catch (error) {
			requestError = error instanceof Error ? error.message : 'Failed to load space';
		} finally {
			if (loadingSpaceId === spaceID) {
				loadingSpaceId = null;
			}
		}
	}

	async function saveSpace(event: CustomEvent<{ id: string; name: string; instructions: string; document_ids: string[] }>) {
		try {
			await updateSpace(event.detail.id, {
				name: event.detail.name,
				instructions: event.detail.instructions,
				document_ids: event.detail.document_ids
			});
			spaces.update((items) =>
				items.map((item) =>
					item.id === event.detail.id
						? { ...item, name: event.detail.name, instructions: event.detail.instructions }
						: item
				)
			);
			activeSpaceDetail = {
				space: {
					id: event.detail.id,
					name: event.detail.name,
					instructions: event.detail.instructions
				},
				documentIDs: event.detail.document_ids
			};
		} catch (error) {
			requestError = error instanceof Error ? error.message : 'Failed to save space';
		}
	}

	async function removeSpace(event: CustomEvent<{ id: string }>) {
		try {
			await deleteSpace(event.detail.id);
			spaces.update((items) => items.filter((item) => item.id !== event.detail.id));
			if (get(activeSpace) === event.detail.id) {
				activeSpace.set(null);
			}
			activeSpaceDetail = null;
		} catch (error) {
			requestError = error instanceof Error ? error.message : 'Failed to delete space';
		}
	}

	function applyConversationMessages(messages: ConversationMessage[]) {
		const newTurns: ConversationTurn[] = [];
		let currentTurn: ConversationTurn | null = null;
		
		for (const msg of messages) {
			if (msg.role === 'user') {
				if (currentTurn) newTurns.push(currentTurn);
				currentTurn = {
					id: msg.id,
					userMessage: msg.content,
					response: {
						model: msg.model || 'Assistant',
						content: '',
						isStreaming: false
					}
				};
			} else if (msg.role === 'assistant' && currentTurn) {
				currentTurn.response = {
					model: msg.model || 'Unknown',
					content: msg.content,
					isStreaming: false
				};
			}
		}

		if (currentTurn) newTurns.push(currentTurn);
		turns.set(newTurns);
	}
</script>
<div class="page-layout" class:empty-state={$turns.length === 0}>
	{#if $turns.length === 0}
		<div class="empty-state-body">
			<h1>Ask anything</h1>
			<p>Start a research thread and get an answer with sources.</p>
		</div>
	{/if}

	<div class="chat-feed-container" class:hidden={$turns.length === 0}>
		<div class="unified-feed">
			{#each $turns as turn (turn.id)}
				<div class="turn">
					<div class="user-message">
						<div class="bubble user">{turn.userMessage}</div>
					</div>
					<ResponseBlock
						model={turn.response.model}
						content={turn.response.content}
						isStreaming={turn.response.isStreaming}
						error={turn.response.error ?? ''}
					/>
				</div>
			{/each}
		</div>
	</div>

	{#if selectedSpace && activeSpaceDetail}
		<SpacePanel
			active={selectedSpace}
			documents={allDocuments}
			attachedDocumentIDs={activeSpaceDetail.documentIDs}
			on:save={saveSpace}
			on:delete={removeSpace}
		/>
	{/if}

	<div class="input-wrapper" class:centered={$turns.length === 0}>
		{#if requestError}
			<p class="request-error">{requestError}</p>
		{/if}
		<ChatInput disabled={isAnyStreaming} on:send={handleSend} on:upload={handleUpload} />
	</div>
</div>

{#if toastMessage}
	<div class="toast" role="status" aria-live="polite">
		<span>{toastMessage}</span>
		<button type="button" on:click={retryLastMessage}>Retry</button>
	</div>
{/if}

<style>


	.page-layout {
		display: flex;
		flex-direction: column;
		flex: 1;
		position: relative;
		min-height: calc(100vh - 84px);
		padding-top: 12px;
	}

	.page-layout.empty-state {
		justify-content: center;
		align-items: center;
		padding: 0 16px 90px;
	}

	.empty-state-body {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 12px;
		margin-bottom: 24px;
	}

	.empty-state-body h1 {
		margin: 0;
		font-size: clamp(2.4rem, 4.8vw, 3.4rem);
		letter-spacing: -0.02em;
	}

	.empty-state-body p {
		margin: 0;
		color: var(--text-secondary);
		font-size: 1.05rem;
	}

	.chat-feed-container {
		display: flex;
		flex-direction: column;
		flex: 1;
	}

	.chat-feed-container.hidden {
		display: none;
	}

	.unified-feed {
		width: 100%;
		max-width: 920px;
		margin: 0 auto;
		display: flex;
		flex-direction: column;
		gap: 30px;
		padding: 32px 0 110px 0;
		flex: 1;
	}

	.turn {
		display: flex;
		flex-direction: column;
		gap: 16px;
	}

	.user-message {
		display: flex;
		justify-content: flex-end;
		width: 100%;
	}

	.bubble {
		max-width: min(85%, 760px);
		border-radius: 16px;
		padding: 12px 16px;
		line-height: 1.5;
		white-space: pre-wrap;
	}

	.bubble.user {
		background: color-mix(in oklab, var(--accent) 15%, transparent);
		color: var(--text-primary);
		border-bottom-right-radius: 4px;
	}

	.request-error {
		color: #ef4444;
		margin: 0 auto 10px auto;
		max-width: 800px;
		text-align: center;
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

	.input-wrapper {
		position: sticky;
		bottom: 24px;
		z-index: 20;
		width: 100%;
		max-width: 980px;
		display: flex;
		flex-direction: column;
		align-items: center;
		transition: bottom 0.35s ease;
		padding: 0 24px;
	}

	.input-wrapper.centered {
		position: static;
		bottom: auto;
		max-width: min(980px, 100%);
	}

	@media (max-width: 768px) {
		.page-layout.empty-state {
			padding-bottom: 40px;
		}
		.empty-state-body {
			margin-bottom: 16px;
		}
		.unified-feed {
			gap: 22px;
			padding-top: 18px;
		}
	}
</style>
