export const API_BASE = (typeof import.meta !== 'undefined' && import.meta.env?.VITE_API_BASE) || 'http://localhost:8080/api';

function getToken(): string | null {
	if (typeof localStorage !== 'undefined') {
		return localStorage.getItem('auth_token');
	}
	return null;
}

async function handleResponse(res: Response) {
	if (res.status === 401) {
		localStorage.removeItem('auth_token');
		if (typeof window !== 'undefined') {
			window.location.href = '/login';
		}
		throw new Error('Unauthorized');
	}
	if (!res.ok) {
		const text = await res.text().catch(() => '');
		let body;
		try {
			body = JSON.parse(text);
		} catch {
			body = { error: text || res.statusText };
		}
		throw new Error(body.error || `Request failed: ${res.status}`);
	}
	
	if (res.status === 204) {
		return null as any;
	}
	
	const text = await res.text();
	if (!text) return null as any;
	return JSON.parse(text);
}

function headers() {
	const token = getToken();
	return {
		'Content-Type': 'application/json',
		...(token ? { Authorization: `Bearer ${token}` } : {})
	};
}

export async function apiGet<T = unknown>(path: string): Promise<T> {
	const res = await fetch(`${API_BASE}${path}`, { headers: headers() });
	return handleResponse(res);
}

export async function apiPost<T = unknown>(path: string, body: unknown): Promise<T> {
	const res = await fetch(`${API_BASE}${path}`, {
		method: 'POST',
		headers: headers(),
		body: JSON.stringify(body)
	});
	return handleResponse(res);
}

export async function apiPut<T = unknown>(path: string, body: unknown): Promise<T> {
	const res = await fetch(`${API_BASE}${path}`, {
		method: 'PUT',
		headers: headers(),
		body: JSON.stringify(body)
	});
	return handleResponse(res);
}

export async function apiPatch<T = unknown>(path: string, body: unknown): Promise<T> {
	const res = await fetch(`${API_BASE}${path}`, {
		method: 'PATCH',
		headers: headers(),
		body: JSON.stringify(body)
	});
	return handleResponse(res);
}

export async function apiDelete<T = unknown>(path: string): Promise<T> {
	const res = await fetch(`${API_BASE}${path}`, {
		method: 'DELETE',
		headers: headers()
	});
	return handleResponse(res);
}
