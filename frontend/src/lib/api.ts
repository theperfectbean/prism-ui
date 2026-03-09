export type ChatMessage = {
	role: 'system' | 'user' | 'assistant';
	content: string;
};

export type ActiveModelInfo = {
	id: string;
	display_name: string;
	provider: string;
	tier: string;
};

export type ModelInfo = {
	id: string;
	object: string;
	created: number;
	owned_by: string;
};

export type Space = {
	id: string;
	name: string;
	instructions: string;
	created_at?: string;
	updated_at?: string;
};

export type SpaceDetail = {
	space: Space;
	documents: DocumentSummary[];
	conversations: Conversation[];
};

export type DocumentSummary = {
	id: string;
	filename: string;
	content_type: string;
	chunk_count: number;
	created_at: string;
};

export type Conversation = {
	id: string;
	title: string;
	space_id?: string;
	created_at?: string;
	updated_at?: string;
};

export type ConversationMessage = {
	id: string;
	conversation_id: string;
	column_index: number;
	role: 'system' | 'user' | 'assistant';
	content: string;
	model?: string;
	created_at?: string;
};

export type ConversationDetail = {
	conversation: Conversation;
	messages: ConversationMessage[];
};

export type ChatStreamParams = {
	conversation_id?: string;
	model: string;
	messages: ChatMessage[];
	space_id?: string;
	search_mode?: 'web' | 'academic' | 'files';
};

export type StreamEvent = {
	column: number;
	model: string;
	token?: string;
	done?: boolean;
	error?: string;
	conversation_id?: string;
};

async function request<T>(url: string, options?: RequestInit): Promise<T> {
	const response = await fetch(url, {
		headers: {
			'Content-Type': 'application/json',
			...(options?.headers ?? {})
		},
		...options
	});

	if (!response.ok) {
		const body = await response.text();
		throw new Error(body || `Request failed with ${response.status}`);
	}

	if (response.status === 204) {
		return undefined as T;
	}

	return (await response.json()) as T;
}

export async function fetchModels(): Promise<ActiveModelInfo[]> {
	const payload = await request<{ data: ActiveModelInfo[] }>('/api/models/curated');
	return payload.data ?? [];
}

export async function fetchConversations(): Promise<Conversation[]> {
	const payload = await request<{ conversations: Conversation[] }>('/api/conversations');
	return payload.conversations ?? [];
}

export async function createConversation(space_id?: string): Promise<Conversation> {
	return await request<Conversation>('/api/conversations', {
		method: 'POST',
		body: JSON.stringify(space_id ? { space_id } : {})
	});
}

export async function fetchConversation(id: string): Promise<ConversationDetail> {
	return await request<ConversationDetail>(`/api/conversations/${id}`);
}

export async function deleteConversation(id: string): Promise<void> {
	await request<void>(`/api/conversations/${id}`, { method: 'DELETE' });
}

export async function fetchSpaces(): Promise<Space[]> {
	const payload = await request<{ spaces: Space[] }>('/api/spaces');
	return payload.spaces ?? [];
}

export async function createSpace(space: Partial<Space>): Promise<Space> {
	return await request<Space>('/api/spaces', { method: 'POST', body: JSON.stringify(space) });
}

export async function fetchSpace(id: string): Promise<SpaceDetail> {
	return await request<SpaceDetail>(`/api/spaces/${id}`);
}

export async function updateSpace(id: string, payload: { name: string; instructions: string; document_ids: string[] }): Promise<void> {
	await request<void>(`/api/spaces/${id}`, { method: 'PUT', body: JSON.stringify(payload) });
}

export async function deleteSpace(id: string): Promise<void> {
	await request<void>(`/api/spaces/${id}`, { method: 'DELETE' });
}

export async function attachSpaceDocument(spaceID: string, documentID: string): Promise<void> {
	await request<void>(`/api/spaces/${spaceID}/documents`, {
		method: 'POST',
		body: JSON.stringify({ document_id: documentID })
	});
}

export async function detachSpaceDocument(spaceID: string, documentID: string): Promise<void> {
	await request<void>(`/api/spaces/${spaceID}/documents/${documentID}`, { method: 'DELETE' });
}

export async function fetchDocuments(): Promise<DocumentSummary[]> {
	const payload = await request<{ documents: DocumentSummary[] }>('/api/documents');
	return payload.documents ?? [];
}

export async function uploadDocument(file: File): Promise<{ id: string; chunk_count: number }> {
	const formData = new FormData();
	formData.append('file', file);

	const response = await fetch('/api/documents/upload', {
		method: 'POST',
		body: formData
	});

	if (!response.ok) {
		throw new Error(await response.text());
	}

	return (await response.json()) as { id: string; chunk_count: number };
}

export async function submitUrl(url: string): Promise<{ id: string; chunk_count: number }> {
	return await request<{ id: string; chunk_count: number }>('/api/documents/url', {
		method: 'POST',
		body: JSON.stringify({ url })
	});
}

export async function deleteDocument(id: string): Promise<void> {
	await request<void>(`/api/documents/${id}`, { method: 'DELETE' });
}

export async function streamChat(
	params: ChatStreamParams,
	onEvent: (event: StreamEvent) => void
): Promise<void> {
	const response = await fetch('/api/chat/stream', {
		method: 'POST',
		headers: { 'Content-Type': 'application/json' },
		body: JSON.stringify(params)
	});

	if (!response.ok || !response.body) {
		throw new Error(await response.text());
	}

	const reader = response.body.getReader();
	const decoder = new TextDecoder();
	let buffer = '';

	while (true) {
		const { value, done } = await reader.read();
		if (done) {
			break;
		}

		buffer += decoder.decode(value, { stream: true });
		const frames = buffer.split('\n\n');
		buffer = frames.pop() ?? '';

		for (const frame of frames) {
			const line = frame
				.split('\n')
				.find((entry) => entry.startsWith('data:'));
			if (!line) {
				continue;
			}
			const raw = line.replace(/^data:\s*/, '');
			try {
				onEvent(JSON.parse(raw) as StreamEvent);
			} catch {
				// ignore malformed frame
			}
		}
	}
}
