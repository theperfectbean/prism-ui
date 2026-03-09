export type ChatMessage = {
	role: 'system' | 'user' | 'assistant';
	content: string;
};

export type ModelInfo = {
	id: string;
	object: string;
	created: number;
	owned_by: string;
};

export type Role = {
	id: string;
	name: string;
	rules: string;
	default_files: string[];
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
	models: string[];
	messages: ChatMessage[];
	role_id?: string;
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

export async function fetchModels(): Promise<string[]> {
	const payload = await request<{ data: Array<{ id: string }> }>('/api/models');
	const allModels = payload.data?.map((m: any) => m.id) ?? [];
	return allModels.filter(id => {
		if (!id || id.trim() === '') return false;
		if (/^\*+$/.test(id.trim())) return false;

		const lower = id.toLowerCase();
		return !lower.includes('-audio') &&
			!lower.includes('-transcribe') &&
			!lower.includes('-realtime') &&
			!lower.includes('-search');
	});
}

export async function fetchConversations(): Promise<Conversation[]> {
	const payload = await request<{ conversations: Conversation[] }>('/api/conversations');
	return payload.conversations ?? [];
}

export async function createConversation(): Promise<Conversation> {
	return await request<Conversation>('/api/conversations', { method: 'POST' });
}

export async function fetchConversation(id: string): Promise<ConversationDetail> {
	return await request<ConversationDetail>(`/api/conversations/${id}`);
}

export async function deleteConversation(id: string): Promise<void> {
	await request<void>(`/api/conversations/${id}`, { method: 'DELETE' });
}

export async function fetchRoles(): Promise<Role[]> {
	const payload = await request<{ roles: Role[] }>('/api/roles');
	return payload.roles ?? [];
}

export async function createRole(role: Omit<Role, 'id'>): Promise<Role> {
	return await request<Role>('/api/roles', { method: 'POST', body: JSON.stringify(role) });
}

export async function updateRole(id: string, role: Omit<Role, 'id'>): Promise<Role> {
	return await request<Role>(`/api/roles/${id}`, { method: 'PUT', body: JSON.stringify(role) });
}

export async function deleteRole(id: string): Promise<void> {
	await request<void>(`/api/roles/${id}`, { method: 'DELETE' });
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
