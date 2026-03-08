import { writable } from 'svelte/store';
import type { ChatMessage } from '$lib/api';

export type ActiveModel = {
	model: string;
	roleId: string | null;
};

export type ConversationTurn = {
	id: string; // Unique string for the turn
	userMessage: string;
	responses: Array<{
		model: string;
		roleId: string | null;
		content: string;
		isStreaming: boolean;
		error?: string;
	}>;
};

export const conversations = writable<Array<{ id: string; title: string }>>([]);
export const activeConversation = writable<string | null>(null);
export const activeModels = writable<ActiveModel[]>([
	{ model: 'gpt-4o', roleId: null },
	{ model: 'claude-sonnet', roleId: null }
]);
export const maxModels = writable<number>(3);
export const turns = writable<ConversationTurn[]>([]);
