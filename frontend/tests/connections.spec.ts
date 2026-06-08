import { test, expect } from '@playwright/test';

const API_BASE = process.env.API_BASE_URL || 'http://localhost:8080/api';

test.describe('Connections Page', () => {
	let authToken: string;

	test.beforeAll(async ({ request }) => {
		const email = `conn-test-${Date.now()}@example.com`;
		const res = await request.post(`${API_BASE}/auth/register`, {
			data: { email, password: 'Password123', full_name: 'Conn Test' },
		});
		authToken = (await res.json()).token;
	});

	test.beforeEach(async ({ page }) => {
		await page.goto('/connections');
	});

	test('shows connections page heading', async ({ page }) => {
		await expect(page.locator('h1')).toContainText('Connections');
	});

	test('can add a new connection via modal', async ({ page }) => {
		// Set auth token in localStorage
		await page.evaluate((token) => {
			localStorage.setItem('auth_token', token);
		}, authToken);
		await page.goto('/connections');
		await page.waitForLoadState('networkidle');

		await page.getByRole('button', { name: /add connection/i }).click();
		await page.waitForSelector('#conn-name');

		await page.fill('#conn-name', 'Playwright Test DB');
		await page.fill('#conn-host', 'localhost');
		await page.fill('#conn-port', '5432');
		await page.fill('#conn-db', 'testdb');
		await page.fill('#conn-user', 'postgres');
		await page.fill('#conn-pass', 'secret');

		await page.getByRole('button', { name: /save/i }).click();
		await page.waitForTimeout(500);

		await expect(page.getByText('Playwright Test DB')).toBeVisible();
	});
});
