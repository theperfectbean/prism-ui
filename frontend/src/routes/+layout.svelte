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
		const storedTheme = localStorage.getItem('theme');
		if (storedTheme === 'light' || storedTheme === 'dark') {
			document.documentElement.setAttribute('data-theme', storedTheme);
		} else if (window.matchMedia('(prefers-color-scheme: light)').matches) {
			document.documentElement.setAttribute('data-theme', 'light');
		} else {
			document.documentElement.setAttribute('data-theme', 'dark');
		}

		if (window.innerWidth < 768) {
			sidebarOpen.set(false);
		}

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

<a class="skip-link" href="#main-content">Skip to content</a>

<div class="app-shell">
	<aside class="sidebar-slot" class:collapsed={!$sidebarOpen} aria-label="Sidebar">
		<Sidebar />
	</aside>
	<main id="main-content" class="main-slot" tabindex="-1">
		<slot />
	</main>
</div>
