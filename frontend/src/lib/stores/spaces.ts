import { writable } from 'svelte/store';
import type { Space } from '$lib/api';

export const spaces = writable<Space[]>([]);
export const activeSpace = writable<string | null>(null);
