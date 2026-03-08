<script lang="ts">
	import { onMount } from 'svelte';
	import '../app.css';
	import { fetchConversations, fetchModels, fetchRoles } from '$lib/api';
	import { conversations } from '$lib/stores/chat';
	import { availableModels } from '$lib/stores/models';
	import { roles } from '$lib/stores/roles';
	import { sidebarOpen } from '$lib/stores/sidebar';

	onMount(async () => {
		try {
			const models = await fetchModels();
			availableModels.set(models);
		} catch {
			availableModels.set([]);
		}

		try {
			const list = await fetchConversations();
			conversations.set(list.map((item) => ({ id: item.id, title: item.title })));
		} catch {
			conversations.set([]);
		}

		try {
			const roleList = await fetchRoles();
			roles.set(roleList);
		} catch {
			roles.set([]);
		}
	});
</script>

<div class="app-shell">
	<aside class="sidebar-slot" class:collapsed={!$sidebarOpen}>
		<div class="card" style="margin: 16px; position: sticky; top: 16px;">
			<div style="display: flex; justify-content: space-between; align-items: center; gap: 8px;">
				<strong>Prism</strong>
				<button type="button" on:click={() => sidebarOpen.update((value) => !value)}>
					{$sidebarOpen ? 'Hide' : 'Show'}
				</button>
			</div>
			<p style="margin: 12px 0 0; color: var(--text-secondary); font-size: 0.9rem;">
				Sidebar and navigation components are added in the next phase.
			</p>
		</div>
	</aside>
	<main class="main-slot">
		<slot />
	</main>
</div>
