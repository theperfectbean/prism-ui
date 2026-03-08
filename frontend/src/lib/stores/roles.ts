import { writable } from 'svelte/store';
import type { Role } from '$lib/api';

export const roles = writable<Role[]>([]);
export const activeRole = writable<string | null>(null);
