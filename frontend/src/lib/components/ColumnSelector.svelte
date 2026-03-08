<script lang="ts">
	import { activeModels, maxModels } from '$lib/stores/chat';
	import { availableModels } from '$lib/stores/models';
	import { activeRole, roles } from '$lib/stores/roles';
	
	$: modelOptions = $availableModels;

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

	function setModelCount(count: number) {
		maxModels.set(count);
	}
</script>

<div class="model-configuration">
	<div class="selectors-row">
		{#each $activeModels.slice(0, $maxModels) as activeModel, i}
			<div class="selector-group">
				<select value={activeModel.model} on:change={(e) => updateModel(i, e.currentTarget.value)}>
					{#each modelOptions as option}
						<option value={option}>{option}</option>
					{/each}
				</select>
				<select value={activeModel.roleId ?? ''} on:change={(e) => updateRole(i, e.currentTarget.value === '' ? null : e.currentTarget.value)}>
					<option value="">Default Role</option>
					{#each $roles as role}
						<option value={role.id}>{role.name}</option>
					{/each}
				</select>
			</div>
		{/each}
	</div>

	<div class="count-selector" role="group" aria-label="Model count">
		<span class="label">Compare</span>
		<button type="button" class:active={$maxModels === 1} on:click={() => setModelCount(1)}>1</button>
		<button type="button" class:active={$maxModels === 2} on:click={() => setModelCount(2)}>2</button>
		<button type="button" class:active={$maxModels === 3} on:click={() => setModelCount(3)}>3</button>
	</div>
</div>

<style>
	.model-configuration {
		display: flex;
		flex-direction: column;
		gap: 12px;
		background: var(--bg-surface);
		border: 1px solid var(--border);
		border-radius: 12px;
		padding: 12px;
	}

	.selectors-row {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem;
		align-items: center;
	}

	.selector-group {
		display: flex;
		align-items: center;
		gap: 8px;
		flex: 1;
		min-width: 200px;
	}

	.label {
		font-size: 0.8rem;
		text-transform: uppercase;
		color: var(--text-secondary);
		white-space: nowrap;
	}

	select {
		border: 1px solid var(--border);
		border-radius: 8px;
		padding: 6px 8px;
		background: transparent;
		font-size: 0.9rem;
		color: var(--text-primary);
		flex: 1;
		min-width: 140px;
		text-overflow: ellipsis;
	}

	select:focus {
		outline: none;
		border-color: var(--accent);
	}

	.count-selector {
		display: inline-flex;
		align-items: center;
		border: 1px solid var(--border);
		border-radius: 10px;
		overflow: hidden;
		align-self: flex-start;
		background: var(--bg-primary);
	}

	.count-selector .label {
		padding: 0 12px;
		border-right: 1px solid var(--border);
	}

	.count-selector button {
		border: 0;
		background: transparent;
		color: var(--text-secondary);
		padding: 6px 12px;
		cursor: pointer;
		font-weight: 500;
	}

	.count-selector button.active {
		background: color-mix(in oklab, var(--accent) 18%, transparent);
		color: var(--text-primary);
	}
</style>
