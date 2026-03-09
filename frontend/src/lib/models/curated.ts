import type { ActiveModelInfo } from '$lib/api';

type CuratedTarget = {
	name: string;
	matchTerms: string[];
};

const CURATED_TARGETS: CuratedTarget[] = [
	{ name: 'Claude Opus 4', matchTerms: ['claude opus 4', 'opus 4', 'claude opus', 'opus'] },
	{
		name: 'Claude 3.5 Sonnet',
		matchTerms: ['claude 3.5 sonnet', 'claude sonnet 3.5', 'claude sonnet', 'sonnet']
	},
	{ name: 'GPT-4.1', matchTerms: ['gpt-4.1', 'gpt 4.1', 'gpt4.1'] },
	{ name: 'Gemini 2.5 Pro', matchTerms: ['gemini 2.5 pro', 'gemini-2.5-pro', 'gemini pro', 'gemini-pro'] }
];

function includesAny(text: string, terms: string[]): boolean {
	return terms.some((term) => text.includes(term));
}

function modelText(model: ActiveModelInfo): string {
	return `${model.display_name} ${model.id}`.toLowerCase();
}

export function getCuratedModels(models: ActiveModelInfo[]): ActiveModelInfo[] {
	const selected: ActiveModelInfo[] = [];

	for (const target of CURATED_TARGETS) {
		const match = models.find((model) => {
			if (selected.some((picked) => picked.id === model.id)) {
				return false;
			}
			return includesAny(modelText(model), target.matchTerms);
		});

		if (match) {
			selected.push(match);
		}
	}

	return selected;
}

export function getInitialModelID(models: ActiveModelInfo[]): string {
	const curated = getCuratedModels(models);
	if (curated.length > 0) {
		return curated[0].id;
	}
	return models[0]?.id ?? '';
}
