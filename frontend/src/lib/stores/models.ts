import { writable } from 'svelte/store';
import type { ModelInfo } from '$lib/api';

export const availableModels = writable<ModelInfo[]>([]);
