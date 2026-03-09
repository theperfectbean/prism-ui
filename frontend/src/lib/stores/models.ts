import { writable } from 'svelte/store';
import type { ActiveModelInfo } from '$lib/api';

export const availableModels = writable<ActiveModelInfo[]>([]);
