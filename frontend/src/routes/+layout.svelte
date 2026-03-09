<script lang="ts">
	import { onMount } from 'svelte';
	import '../app.css';
	import { fetchConversations, fetchModels, fetchSpaces } from '$lib/api';
	import { conversations, selectedModel } from '$lib/stores/chat';
	import { availableModels } from '$lib/stores/models';
	import { spaces } from '$lib/stores/spaces';
	import { sidebarOpen } from '$lib/stores/sidebar';
	import Sidebar from '$lib/components/Sidebar.svelte';
	import { getInitialModelID } from '$lib/models/curated';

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
			selectedModel.set(getInitialModelID(models));
		} catch {
			availableModels.set([]);
		}

		try {
			const list = await fetchConversations();
			conversations.set(list);
		} catch {
			conversations.set([]);
		}

		try {
			spaces.set(await fetchSpaces());
		} catch {
			spaces.set([]);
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
