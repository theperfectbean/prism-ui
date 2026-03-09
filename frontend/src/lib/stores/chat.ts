import { writable } from 'svelte/store';

export type ConversationTurn = {
	id: string;
	userMessage: string;
	response: {
		model: string;
		content: string;
		isStreaming: boolean;
		error?: string;
	};
};

export type ConversationItem = {
	id: string;
	title: string;
	space_id?: string;
	created_at?: string;
	updated_at?: string;
};

export const conversations = writable<ConversationItem[]>([]);
export const activeConversation = writable<string | null>(null);
export const selectedModel = writable<string>('');
export const turns = writable<ConversationTurn[]>([]);
