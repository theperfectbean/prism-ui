import { writable } from 'svelte/store';
import type { ChatMessage } from '$lib/api';

export type ColumnState = {
	model: string;
	messages: ChatMessage[];
	isStreaming: boolean;
};

export const conversations = writable<Array<{ id: string; title: string }>>([]);
export const activeConversation = writable<string | null>(null);
export const columnCount = writable<2 | 3>(2);
export const columns = writable<ColumnState[]>([
	{ model: 'gpt-4o', messages: [], isStreaming: false },
	{ model: 'claude-sonnet', messages: [], isStreaming: false }
]);
