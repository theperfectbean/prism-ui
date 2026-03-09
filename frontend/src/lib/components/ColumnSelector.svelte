<script lang="ts">
	import { activeModels, maxModels } from '$lib/stores/chat';
	import { availableModels } from '$lib/stores/models';
	import { activeRole, roles } from '$lib/stores/roles';
	import CustomDropdown from './CustomDropdown.svelte';
	
	function formatModelName(raw: string): string {
		if (!raw) return raw;
		
		const lower = raw.toLowerCase();
		if (lower.includes('gpt-4o-mini')) return 'GPT-4o Mini';
		if (lower.includes('gpt-4o')) return 'GPT-4o';
		if (lower.includes('claude-3-5-sonnet') || lower.includes('claude-3.5-sonnet') || lower.includes('claude-3-5-sonnet-20241022')) return 'Claude 3.5 Sonnet';
		if (lower.includes('claude-3-5-haiku') || lower.includes('claude-3.5-haiku')) return 'Claude 3.5 Haiku';
		if (lower.includes('claude-3-opus') || lower.includes('claude-3.opus')) return 'Claude 3 Opus';
		if (lower.includes('gemini-1.5-pro')) return 'Gemini 1.5 Pro';
		if (lower.includes('gemini-1.5-flash')) return 'Gemini 1.5 Flash';
		if (lower.includes('gemini-2.5-pro')) return 'Gemini 2.5 Pro';
		if (lower.includes('gemini-2.5-flash')) return 'Gemini 2.5 Flash';
		if (lower.includes('o1-mini')) return 'o1 Mini';
		if (lower.includes('o1-preview')) return 'o1 Preview';
		if (lower.includes('o3-mini')) return 'o3 Mini';

		const parts = raw.split('/');
		let name = parts[parts.length - 1];
		
		return name.split('-').map(word => word.charAt(0).toUpperCase() + word.slice(1)).join(' ');
	}

	$: modelOptions = $availableModels || [];
	$: modelDropdownOptions = modelOptions.map(m => ({ value: m, label: formatModelName(m) }));
	$: roleDropdownOptions = [{ value: '', label: 'Default Role' }, ...($roles || []).map(r => ({ value: r.id, label: r.name }))];

	function updateModel(index: number, model: string) {
		activeModels.update(items => {
			const next = [...items];
			if (next[index]) {
				next[index].model = model;
			}
			return next;
		});
	}

	function updateRole(index: number, roleId: string | null) {
		activeModels.update(items => {
			const next = [...items];
			if (next[index]) {
				next[index].roleId = roleId;
			}
			return next;
		});
	}
</script>

<div class="selectors-row">
	{#each $activeModels.slice(0, $maxModels) as activeModel, i}
		<div class="selector-group">
			<CustomDropdown 
				value={activeModel.model} 
				options={modelDropdownOptions} 
				placeholder="Model..." 
				on:change={(e) => updateModel(i, e.detail)}
			/>
			<CustomDropdown 
				value={activeModel.roleId ?? ''} 
				options={roleDropdownOptions} 
				placeholder="Default Role" 
				on:change={(e) => updateRole(i, e.detail === '' ? null : e.detail)}
			/>
		</div>
	{/each}
</div>

<style>
	.selectors-row {
		display: flex;
		gap: 8px;
		align-items: center;
		flex-wrap: wrap;
		justify-content: center;
	}

	.selector-group {
		display: flex;
		gap: 4px;
		align-items: center;
	}
</style>
