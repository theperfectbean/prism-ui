import type { ActiveModelInfo } from '$lib/api';

type CuratedTarget = {
	name: string;
	matchTerms: string[];
};

const CURATED_TARGETS: CuratedTarget[] = [
	{ name: 'Claude Opus', matchTerms: ['claude opus', 'opus'] },
	{ name: 'Claude Sonnet', matchTerms: ['claude sonnet', 'sonnet'] },
	{ name: 'GPT-4.1 / GPT-4o', matchTerms: ['gpt-4.1', 'gpt 4.1', 'gpt-4o', 'gpt 4o', 'gpt4.1', 'gpt4o'] },
	{ name: 'Gemini Pro', matchTerms: ['gemini pro', 'gemini-pro', 'gemini 1.5 pro', 'gemini-1.5-pro'] }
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
