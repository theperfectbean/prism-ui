<script lang="ts">
	import { createConversation, createSpace } from '$lib/api';
	import { activeConversation, conversations } from '$lib/stores/chat';
	import { activeSpace, spaces } from '$lib/stores/spaces';
	import { sidebarOpen } from '$lib/stores/sidebar';
	import { get } from 'svelte/store';

	type ConversationItem = {
		id: string;
		title: string;
		space_id?: string;
		created_at?: string;
		updated_at?: string;
	};

	let creatingConversation = false;
	let creatingSpace = false;
	let query = '';
	let touchStartX = 0;
	let touchCurrentX = 0;
	let touchFromLeftEdge = false;
	let touchStartedInSidebar = false;
	let theme: 'dark' | 'light' = 'dark';
	let historyOpen = true;
	let spacesOpen = true;

	$: visibleConversations = ($conversations as ConversationItem[]).filter((item) => {
		if (!query.trim()) return true;
		return item.title.toLowerCase().includes(query.trim().toLowerCase());
	});
	$: grouped = groupConversations(visibleConversations);
	$: if (typeof document !== 'undefined') {
		theme = (document.documentElement.getAttribute('data-theme') as 'dark' | 'light') || 'dark';
	}

	async function handleNewThread() {
		if (creatingConversation) return;
		creatingConversation = true;
		try {
			const created = await createConversation(get(activeSpace) ?? undefined);
			conversations.update((items) => [{ id: created.id, title: created.title || 'New Thread' }, ...items]);
			activeConversation.set(created.id);
		} catch {
			const fallbackId = `local-${Date.now()}`;
			conversations.update((items) => [{ id: fallbackId, title: 'New Thread' }, ...items]);
			activeConversation.set(fallbackId);
		}
		creatingConversation = false;
	}

	async function handleNewSpace() {
		if (creatingSpace) return;
		creatingSpace = true;
		try {
			const created = await createSpace({ name: 'New Space', instructions: '' });
			spaces.update((items) => [created, ...items]);
			activeSpace.set(created.id);
		} finally {
			creatingSpace = false;
		}
	}

	function selectConversation(id: string) {
		activeConversation.set(id);
	}

	function selectSpace(id: string) {
		activeSpace.set(id);
	}

	function toggleSidebar() {
		sidebarOpen.update((value) => !value);
	}

	function onTouchStart(event: TouchEvent) {
		const touch = event.touches[0];
		touchStartX = touch.clientX;
		touchCurrentX = touch.clientX;
		touchFromLeftEdge = touchStartX <= 24;
		touchStartedInSidebar = touchStartX <= 280;
	}

	function onTouchMove(event: TouchEvent) {
		touchCurrentX = event.touches[0].clientX;
	}

	function onTouchEnd() {
		const delta = touchCurrentX - touchStartX;
		const isOpen = get(sidebarOpen);
		if (!isOpen && touchFromLeftEdge && delta > 60) {
			sidebarOpen.set(true);
		}
		if (isOpen && touchStartedInSidebar && delta < -60) {
			sidebarOpen.set(false);
		}
		touchFromLeftEdge = false;
		touchStartedInSidebar = false;
	}

	function groupConversations(items: ConversationItem[]) {
		const groups = {
			today: [] as ConversationItem[],
			yesterday: [] as ConversationItem[],
			older: [] as ConversationItem[]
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
			if (date >= startToday) groups.today.push(item);
			else if (date >= startYesterday && date < startToday) groups.yesterday.push(item);
			else groups.older.push(item);
		}
		return groups;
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
	</div>

	<div class="sidebar-actions">
		<input class="search" bind:value={query} placeholder="Search" />
		<button type="button" class="new-chat" on:click={handleNewThread} disabled={creatingConversation}>
			{creatingConversation ? 'Creating...' : 'New Thread'}
		</button>
	</div>

	<div class="history-list">
		<div class="section history-section">
			<button type="button" class="section-toggle" on:click={() => (historyOpen = !historyOpen)}>
				<span class="history-label">History</span>
				<span class="chevron">{historyOpen ? '−' : '+'}</span>
			</button>
			{#if historyOpen}
				<div class="section-body">
					{#if grouped.today.length > 0}
						<div class="history-group">
							<div class="history-label">Today</div>
							{#each grouped.today as item}
								<button type="button" class="history-item" class:active={item.id === $activeConversation} on:click={() => selectConversation(item.id)}>
									{item.title}
								</button>
							{/each}
						</div>
					{/if}
					{#if grouped.yesterday.length > 0}
						<div class="history-group">
							<div class="history-label">Yesterday</div>
							{#each grouped.yesterday as item}
								<button type="button" class="history-item" class:active={item.id === $activeConversation} on:click={() => selectConversation(item.id)}>
									{item.title}
								</button>
							{/each}
						</div>
					{/if}
					{#if grouped.older.length > 0}
						<div class="history-group">
							<div class="history-label">Older</div>
							{#each grouped.older as item}
								<button type="button" class="history-item" class:active={item.id === $activeConversation} on:click={() => selectConversation(item.id)}>
									{item.title}
								</button>
							{/each}
						</div>
					{/if}
				</div>
			{/if}
		</div>

		<div class="section spaces-section">
			<button type="button" class="section-toggle" on:click={() => (spacesOpen = !spacesOpen)}>
				<span class="history-label">Spaces</span>
				<span class="chevron">{spacesOpen ? '−' : '+'}</span>
			</button>
			{#if spacesOpen}
				<div class="section-body">
					<div class="spaces-head">
						<button type="button" class="nav-link" on:click={handleNewSpace} disabled={creatingSpace}>+ New</button>
					</div>
					{#each $spaces as space}
						<button type="button" class="history-item" class:active={space.id === $activeSpace} on:click={() => selectSpace(space.id)}>
							{space.name}
						</button>
					{/each}
				</div>
			{/if}
		</div>
	</div>

	<div class="sidebar-footer">
		<span>{theme === 'dark' ? 'Dark' : 'Light'} mode</span>
		<button type="button" class="sidebar-toggle" on:click={toggleTheme}>Switch</button>
	</div>
</div>

<style>
	.sidebar-root { display: flex; flex-direction: column; height: 100%; gap: 12px; }
	.sidebar-edge-toggle { border: none; background: transparent; color: var(--text-secondary); cursor: pointer; align-self: flex-end; }
	.sidebar-header { padding: 2px 8px; }
	.sidebar-actions { display: flex; flex-direction: column; gap: 8px; }
	.search {
		border: 1px solid var(--border);
		border-radius: 8px;
		padding: 7px 10px;
		background: var(--bg-surface);
		color: var(--text-primary);
	}
	.new-chat, .nav-link, .history-item, .sidebar-toggle {
		border: none;
		border-radius: 8px;
		padding: 7px 10px;
		text-align: left;
		cursor: pointer;
		background: var(--bg-secondary);
		color: var(--text-primary);
	}
	.new-chat, .nav-link, .history-item { min-height: 36px; }
	.history-list { display: flex; flex-direction: column; gap: 8px; }
	.history-group { display: flex; flex-direction: column; gap: 6px; }
	.history-label { font-size: 0.75rem; text-transform: uppercase; color: var(--text-secondary); letter-spacing: 0.05em; }
	.history-item.active { outline: 1px solid var(--accent); }
	.spaces-head { display: flex; justify-content: flex-end; align-items: center; }
	.sidebar-footer { margin-top: auto; display: flex; justify-content: space-between; align-items: center; font-size: 0.85rem; color: var(--text-secondary); }
	.section { display: grid; gap: 8px; }
	.section-toggle {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding: 2px 0;
		border: none;
		background: transparent;
		cursor: pointer;
	}
	.section-body {
		display: grid;
		gap: 8px;
	}
	.chevron {
		color: var(--text-secondary);
		font-size: 0.9rem;
		line-height: 1;
	}
</style>
