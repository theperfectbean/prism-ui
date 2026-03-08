import { writable } from 'svelte/store';

export const availableModels = writable<string[]>([]);
