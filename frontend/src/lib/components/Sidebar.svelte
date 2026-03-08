<script lang="ts">
	import {
		createConversation,
		createRole,
		deleteRole,
		fetchDocuments,
		updateRole,
		type DocumentSummary,
		type Role
	} from '$lib/api';
	import { activeConversation, conversations } from '$lib/stores/chat';
	import { activeRole, roles } from '$lib/stores/roles';
	import { sidebarOpen } from '$lib/stores/sidebar';
	import { get } from 'svelte/store';
	import RoleBuilder from '$lib/components/RoleBuilder.svelte';
	import RoleList from '$lib/components/RoleList.svelte';
	import DocumentManager from '$lib/components/DocumentManager.svelte';

	type ConversationItem = {
		id: string;
		title: string;
		created_at?: string;
		updated_at?: string;
	};

	type GroupedConversations = {
		today: ConversationItem[];
		yesterday: ConversationItem[];
		older: ConversationItem[];
	};

	let creatingConversation = false;
	let touchStartX = 0;
	let touchCurrentX = 0;
	let touchFromLeftEdge = false;
	let touchStartedInSidebar = false;
	let roleBuilderOpen = false;
	let editingRole: Role | null = null;
	let roleBusy = false;
	let roleError = '';
	let roleDocuments: DocumentSummary[] = [];
	let documentManagerOpen = false;
	let theme: 'dark' | 'light' = 'dark';

	$: grouped = groupConversations($conversations as ConversationItem[]);
	$: if (typeof document !== 'undefined') {
		theme = (document.documentElement.getAttribute('data-theme') as 'dark' | 'light') || 'dark';
	}

	async function handleNewChat() {
		if (creatingConversation) {
			return;
		}

		creatingConversation = true;
		try {
			const created = await createConversation();
			conversations.update((items) => [{ id: created.id, title: created.title || 'New Chat' }, ...items]);
			activeConversation.set(created.id);
		} catch {
			const fallbackId = `local-${Date.now()}`;
			conversations.update((items) => [{ id: fallbackId, title: 'New Chat' }, ...items]);
			activeConversation.set(fallbackId);
		}
		creatingConversation = false;
	}

	function selectConversation(id: string) {
		activeConversation.set(id);
	}

	function toggleSidebar() {
		sidebarOpen.update((value) => !value);
	}

	function openSidebar() {
		sidebarOpen.set(true);
	}

	function closeSidebar() {
		sidebarOpen.set(false);
	}

	function onTouchStart(event: TouchEvent) {
		const touch = event.touches[0];
		touchStartX = touch.clientX;
		touchCurrentX = touch.clientX;
		touchFromLeftEdge = touchStartX <= 24;
		touchStartedInSidebar = touchStartX <= 280;
	}

	function onTouchMove(event: TouchEvent) {
		const touch = event.touches[0];
		touchCurrentX = touch.clientX;
	}

	function onTouchEnd() {
		const delta = touchCurrentX - touchStartX;
		const isOpen = get(sidebarOpen);

		if (!isOpen && touchFromLeftEdge && delta > 60) {
			openSidebar();
		}

		if (isOpen && touchStartedInSidebar && delta < -60) {
			closeSidebar();
		}

		touchFromLeftEdge = false;
		touchStartedInSidebar = false;
	}

	function groupConversations(items: ConversationItem[]): GroupedConversations {
		const groups: GroupedConversations = {
			today: [],
			yesterday: [],
			older: []
		};

		const now = new Date();
		const startToday = new Date(now.getFullYear(), now.getMonth(), now.getDate());
		const startYesterday = new Date(startToday);
		startYesterday.setDate(startToday.getDate() - 1);

		for (const item of items) {
			const stamp = item.updated_at ?? item.created_at;
			if (!stamp) {
				groups.today.push(item);
				continue;
			}

			const date = new Date(stamp);
			if (date >= startToday) {
				groups.today.push(item);
			} else if (date >= startYesterday && date < startToday) {
				groups.yesterday.push(item);
			} else {
				groups.older.push(item);
			}
		}

		return groups;
	}

	async function openRoleBuilder(role: Role | null = null) {
		editingRole = role;
		roleError = '';
		roleBuilderOpen = true;
		try {
			roleDocuments = await fetchDocuments();
		} catch {
			roleDocuments = [];
		}
	}

	function openDocumentManager() {
		documentManagerOpen = true;
	}

	function closeDocumentManager() {
		documentManagerOpen = false;
	}

	async function refreshRoleDocuments() {
		try {
			roleDocuments = await fetchDocuments();
		} catch {
			roleDocuments = [];
		}
	}

	function closeRoleBuilder() {
		roleBuilderOpen = false;
		editingRole = null;
		roleError = '';
	}

	async function handleSaveRole(event: CustomEvent<{ id: string | null; name: string; rules: string; default_files: string[] }>) {
		roleBusy = true;
		roleError = '';
		try {
			if (event.detail.id) {
				const updated = await updateRole(event.detail.id, {
					name: event.detail.name,
					rules: event.detail.rules,
					default_files: event.detail.default_files
				});
				roles.update((items) => items.map((role) => (role.id === updated.id ? updated : role)));
			} else {
				const created = await createRole({
					name: event.detail.name,
					rules: event.detail.rules,
					default_files: event.detail.default_files
				});
				roles.update((items) => [created, ...items]);
				activeRole.set(created.id);
			}
			closeRoleBuilder();
		} catch (error) {
			roleError = error instanceof Error ? error.message : 'Failed to save role';
		}
		roleBusy = false;
	}

	async function handleDeleteRole(role: Role) {
		const confirmed = confirm(`Delete role "${role.name}"?`);
		if (!confirmed) {
			return;
		}

		try {
			await deleteRole(role.id);
			roles.update((items) => items.filter((item) => item.id !== role.id));
			if (get(activeRole) === role.id) {
				activeRole.set(null);
			}
		} catch {
			roleError = 'Failed to delete role';
		}
	}

	function toggleTheme() {
		theme = theme === 'dark' ? 'light' : 'dark';
		document.documentElement.setAttribute('data-theme', theme);
		localStorage.setItem('theme', theme);
	}
</script>

<svelte:window on:touchstart={onTouchStart} on:touchmove={onTouchMove} on:touchend={onTouchEnd} />

<div class="sidebar-root">
	<button class="sidebar-edge-toggle" type="button" on:click={toggleSidebar} aria-label="Toggle sidebar">
		{$sidebarOpen ? '←' : '→'}
	</button>

	<div class="sidebar-header">
		<strong>Prism</strong>
		<button type="button" class="sidebar-toggle" on:click={toggleSidebar}>
			{$sidebarOpen ? 'Hide' : 'Show'}
		</button>
	</div>

	<div class="sidebar-actions">
		<button type="button" class="new-chat" on:click={handleNewChat} disabled={creatingConversation}>
			{creatingConversation ? 'Creating...' : 'New Chat'}
		</button>
		<button type="button" class="nav-link" on:click={openDocumentManager}>Documents</button>
		<button type="button" class="nav-link" on:click={() => openRoleBuilder()}>Create Role</button>
		<RoleList
			roles={$roles}
			activeRoleId={$activeRole}
			on:create={() => openRoleBuilder()}
			on:edit={(event) => openRoleBuilder(event.detail.role)}
			on:select={(event) => activeRole.set(event.detail.roleId)}
			on:delete={(event) => handleDeleteRole(event.detail.role)}
		/>
		{#if $roles.length === 0}
			<p class="empty-history">Create an assistant to customize how the AI responds.</p>
		{/if}
	</div>

	<div class="history-list">
		{#if grouped.today.length > 0}
			<div class="history-group">
				<div class="history-label">Today</div>
				{#each grouped.today as item}
					<button
						type="button"
						class="history-item"
						class:active={item.id === $activeConversation}
						on:click={() => selectConversation(item.id)}
					>
						{item.title}
					</button>
				{/each}
			</div>
		{/if}

		{#if grouped.yesterday.length > 0}
			<div class="history-group">
				<div class="history-label">Yesterday</div>
				{#each grouped.yesterday as item}
					<button
						type="button"
						class="history-item"
						class:active={item.id === $activeConversation}
						on:click={() => selectConversation(item.id)}
					>
						{item.title}
					</button>
				{/each}
			</div>
		{/if}

		{#if grouped.older.length > 0}
			<div class="history-group">
				<div class="history-label">Older</div>
				{#each grouped.older as item}
					<button
						type="button"
						class="history-item"
						class:active={item.id === $activeConversation}
						on:click={() => selectConversation(item.id)}
					>
						{item.title}
					</button>
				{/each}
			</div>
		{/if}

		{#if grouped.today.length === 0 && grouped.yesterday.length === 0 && grouped.older.length === 0}
			<p class="empty-history">Start a chat to see your history.</p>
		{/if}
	</div>

	<RoleBuilder
		open={roleBuilderOpen}
		role={editingRole}
		documents={roleDocuments}
		busy={roleBusy}
		error={roleError}
		on:close={closeRoleBuilder}
		on:save={handleSaveRole}
	/>

	<DocumentManager
		open={documentManagerOpen}
		on:close={closeDocumentManager}
		on:updated={refreshRoleDocuments}
	/>

	<div class="sidebar-footer">
		<span>{theme === 'dark' ? 'Dark' : 'Light'} mode</span>
		<button type="button" class="sidebar-toggle" on:click={toggleTheme}>
			Switch
		</button>
	</div>
</div>
