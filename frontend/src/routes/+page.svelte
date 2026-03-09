<script lang="ts">
	import ModelComparison from '$lib/components/ModelComparison.svelte';
	import ChatInput from '$lib/components/ChatInput.svelte';
	import { fetchConversation, streamChat, uploadDocument } from '$lib/api';
	import { activeRole, roles } from '$lib/stores/roles';
	import { availableModels } from '$lib/stores/models';
	import { activeConversation, activeModels, maxModels, turns, type ConversationTurn } from '$lib/stores/chat';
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

	$: modelOptions = $availableModels;
	$: isAnyStreaming = $turns.length > 0 && $turns[$turns.length - 1].responses.some((r) => r.isStreaming);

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
		if ($activeModels.length < $maxModels) {
			activeModels.update((items) => {
				const next = [...items];
				while (next.length < $maxModels) {
					next.push({
						model: modelOptions[next.length] ?? modelOptions[0] ?? 'gpt-4o',
						roleId: null
					});
				}
				return next;
			});
		}
	}

	async function handleSend(event: CustomEvent<{ text: string }>) {
		if (isAnyStreaming) {
			return;
		}
		const userText = event.detail.text;
		lastSentText = userText;

		const message: ChatMessage = {
			role: 'user',
			content: userText
		};

		requestError = '';
		
		const modelsToQuery = $activeModels.slice(0, $maxModels);
		
		const newTurn: ConversationTurn = {
			id: crypto.randomUUID(),
			userMessage: userText,
			responses: modelsToQuery.map(m => ({
				model: m.model,
				roleId: m.roleId,
				content: '',
				isStreaming: true
			}))
		};

		turns.update(t => [...t, newTurn]);

		const models = modelsToQuery.map((m) => m.model);
		const roleId = modelsToQuery[0]?.roleId ?? $activeRole ?? undefined;

		try {
			await streamChat(
				{
					conversation_id: $activeConversation ?? undefined,
					models,
					messages: buildMessageHistory($turns),
					role_id: roleId ?? undefined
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
					last.responses = last.responses.map(r => ({ ...r, isStreaming: false }));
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
		}
		return history;
	}

	function applyStreamEvent(event: StreamEvent) {
		if (event.conversation_id && !$activeConversation) {
			activeConversation.set(event.conversation_id);
		}

		if (typeof event.column !== 'number') {
			return;
		}

		turns.update(items => {
			if (items.length === 0) return items;
			const next = [...items];
			const lastTurn = next[next.length - 1];
			const responseToUpdate = lastTurn.responses[event.column];
			
			if (!responseToUpdate) return items;

			if (event.error) {
				responseToUpdate.error = event.error;
				responseToUpdate.isStreaming = false;
				showToast('A model request failed in one tab.');
			} else if (event.token) {
				responseToUpdate.content += event.token;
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
		await handleSend(new CustomEvent('send', { detail: { text: lastSentText } }));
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
				loadingConversationId = conversationId;
			}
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
					responses: []
				};
			} else if (msg.role === 'assistant' && currentTurn) {
				const colIndex = Number.isInteger(msg.column_index) ? msg.column_index : 0;
				while (currentTurn.responses.length <= colIndex) {
					currentTurn.responses.push({
						model: 'Unknown Model',
						roleId: null,
						content: '',
						isStreaming: false
					});
				}
				currentTurn.responses[colIndex] = {
					model: msg.model || 'Unknown',
					roleId: null,
					content: msg.content,
					isStreaming: false
				};
			}
		}

		
		turns.set(newTurns);
	}
</script>
<div class="page-layout" class:empty-state={$turns.length === 0}>
	<div class="chat-feed-container" class:hidden={$turns.length === 0}>
		<div class="unified-feed">
			{#each $turns as turn (turn.id)}
				<div class="turn">
					<div class="user-message">
						<div class="bubble user">{turn.userMessage}</div>
					</div>
					<ModelComparison responses={turn.responses} />
				</div>
			{/each}
		</div>
	</div>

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
		max-width: 800px;
		margin: 0 auto;
		display: flex;
		flex-direction: column;
		gap: 24px;
		padding: 24px 0 100px 0;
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
		max-width: 85%;
		border-radius: 16px;
		padding: 12px 18px;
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
		display: flex;
		flex-direction: column;
		align-items: center;
		transition: all 0.5s cubic-bezier(0.2, 0.8, 0.2, 1);
		padding: 0 16px;
	}

	.input-wrapper.centered {
		position: absolute;
		top: 50%;
		left: 0;
		right: 0;
		transform: translateY(-50%);
		bottom: auto;
	}
</style>
