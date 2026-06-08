import { apiPost, apiGet } from '$lib/api';
import type { User } from '$lib/types';

export class AuthStore {
	token = $state<string | null>(null);
	user = $state<User | null>(null);
	loginError = $state<string | null>(null);

	constructor() {
		if (typeof localStorage !== 'undefined') {
			const stored = localStorage.getItem('auth_token');
			if (stored) {
				this.token = stored;
			}
			const storedUser = localStorage.getItem('auth_user');
			if (storedUser) {
				try {
					this.user = JSON.parse(storedUser);
				} catch (e) {}
			}
		}
	}

	async login(email: string, password: string): Promise<boolean> {
		this.loginError = null;
		try {
			const data = await apiPost<{ token: string; user: User }>('/auth/login', { email, password });
			this.token = data.token;
			this.user = data.user;
			localStorage.setItem('auth_token', data.token);
			localStorage.setItem('auth_user', JSON.stringify(data.user));
			return true;
		} catch (e: unknown) {
			const msg = e instanceof Error ? e.message : 'Login failed';
			this.loginError = msg;
			return false;
		}
	}

	logout(): void {
		this.token = null;
		this.user = null;
		localStorage.removeItem('auth_token');
		localStorage.removeItem('auth_user');
		if (typeof window !== 'undefined') {
			window.location.href = '/login';
		}
	}

	get isAuthenticated(): boolean {
		return this.token !== null;
	}
}

export const auth = new AuthStore();
