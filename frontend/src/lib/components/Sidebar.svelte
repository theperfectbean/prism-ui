<script lang="ts">
	import { createConversation } from '$lib/api';
	import { activeConversation, conversations } from '$lib/stores/chat';
	import { sidebarOpen } from '$lib/stores/sidebar';
	import { get } from 'svelte/store';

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

	$: grouped = groupConversations($conversations as ConversationItem[]);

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
		<button type="button" class="nav-link">Documents</button>
		<button type="button" class="nav-link">Roles</button>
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
</div>
