<script lang="ts">
	import { createEventDispatcher } from 'svelte';
	import type { Role } from '$lib/api';

	export let roles: Role[] = [];
	export let activeRoleId: string | null = null;

	const dispatch = createEventDispatcher<{
		create: void;
		edit: { role: Role };
		select: { roleId: string | null };
		delete: { role: Role };
	}>();

	function selectRole(roleId: string | null) {
		dispatch('select', { roleId });
	}
</script>

<div class="role-list">
	<div class="role-head">
		<div class="role-title">Roles</div>
		<button type="button" on:click={() => dispatch('create')}>New</button>
	</div>

	<button class="role-item" class:active={activeRoleId === null} type="button" on:click={() => selectRole(null)}>
		<div class="name">Default</div>
		<div class="preview">No custom behavior</div>
	</button>

	{#each roles as role}
		<div class="role-item" class:active={activeRoleId === role.id}>
			<button class="role-main" type="button" on:click={() => selectRole(role.id)}>
				<div class="name">{role.name}</div>
				<div class="preview">{role.rules || 'No behavior rules yet'}</div>
			</button>
			<div class="actions">
				<button type="button" on:click={() => dispatch('edit', { role })}>Edit</button>
				<button type="button" on:click={() => dispatch('delete', { role })}>Delete</button>
			</div>
		</div>
	{/each}

	{#if roles.length === 0}
		<p class="preview">No custom assistants yet.</p>
	{/if}
</div>

<style>
	.role-list {
		display: grid;
		gap: 8px;
	}

	.role-head {
		display: flex;
		justify-content: space-between;
		align-items: center;
	}

	.role-title {
		font-size: 0.78rem;
		text-transform: uppercase;
		letter-spacing: 0.03em;
		color: var(--text-secondary);
	}

	.role-head button,
	.actions button {
		border: 1px solid var(--border);
		border-radius: 8px;
		background: transparent;
		padding: 4px 8px;
		cursor: pointer;
	}

	.role-item {
		border: 1px solid var(--border);
		border-radius: 10px;
		background: transparent;
		padding: 8px;
		display: grid;
		gap: 8px;
	}

	.role-item.active {
		border-color: var(--accent);
		background: color-mix(in oklab, var(--accent) 12%, transparent);
	}

	.role-main {
		border: 0;
		background: transparent;
		padding: 0;
		text-align: left;
		cursor: pointer;
	}

	.name {
		font-size: 0.9rem;
		font-weight: 600;
	}

	.preview {
		margin-top: 4px;
		font-size: 0.8rem;
		color: var(--text-secondary);
		overflow: hidden;
		text-overflow: ellipsis;
		display: -webkit-box;
		-webkit-line-clamp: 2;
		-webkit-box-orient: vertical;
	}

	.actions {
		display: flex;
		gap: 6px;
	}
</style>
