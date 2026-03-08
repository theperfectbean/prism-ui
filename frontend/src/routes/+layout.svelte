<script lang="ts">
	import { onMount } from 'svelte';
	import '../app.css';
	import { fetchConversations, fetchModels, fetchRoles } from '$lib/api';
	import { conversations } from '$lib/stores/chat';
	import { availableModels } from '$lib/stores/models';
	import { roles } from '$lib/stores/roles';
	import { sidebarOpen } from '$lib/stores/sidebar';
	import Sidebar from '$lib/components/Sidebar.svelte';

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
		<Sidebar />
	</aside>
	<main class="main-slot">
		<slot />
	</main>
</div>
