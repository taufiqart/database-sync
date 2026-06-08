import { test, expect } from '@playwright/test';

const API_BASE = process.env.API_BASE_URL || 'http://localhost:8080/api';

test.describe('Jobs Page', () => {
	let authToken: string;
	let srcConnId: string;
	let dstConnId: string;

	test.beforeAll(async ({ request }) => {
		const email = `job-test-${Date.now()}@example.com`;
		const reg = await request.post(`${API_BASE}/auth/register`, {
			data: { email, password: 'Password123', full_name: 'Job Test' },
		});
		authToken = (await reg.json()).token;

		// Create connections for job testing
		const src = await request.post(`${API_BASE}/connections`, {
			headers: { Authorization: `Bearer ${authToken}` },
			data: { name: 'Src PG', type: 'postgresql', host: 'localhost', port: 5432, username: 'postgres', password: 'pass', database_name: 'srcdb' },
		});
		srcConnId = (await src.json()).id;

		const dst = await request.post(`${API_BASE}/connections`, {
			headers: { Authorization: `Bearer ${authToken}` },
			data: { name: 'Dst PG', type: 'postgresql', host: 'localhost', port: 5432, username: 'postgres', password: 'pass', database_name: 'dstdb' },
		});
		dstConnId = (await dst.json()).id;
	});

	test('shows create job page', async ({ page }) => {
		await page.evaluate((token) => {
			localStorage.setItem('auth_token', token);
		}, authToken);
		await page.goto('/jobs/new');
		await expect(page.locator('h1')).toContainText('Create', { timeout: 5000 });
	});
});
