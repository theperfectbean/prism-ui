import { writable } from 'svelte/store';

export const availableModels = writable<string[]>([
    'openai/gpt-4o',
    'openai/gpt-4o-mini',
    'anthropic/claude-3.5-sonnet',
    'anthropic/claude-3.5-haiku',
    'gemini/gemini-2.5-pro',
    'gemini/gemini-2.0-flash'
]);
