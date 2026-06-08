import { test, expect } from '@playwright/test';

const API_BASE = process.env.API_BASE_URL || 'http://localhost:8080/api';

test.describe('Login Flow', () => {
	test('shows login page with form elements', async ({ page }) => {
		await page.goto('/login');

		await expect(page.locator('h1')).toContainText('Welcome');
		await expect(page.locator('#email')).toBeVisible();
		await expect(page.locator('#password')).toBeVisible();
		await expect(page.getByRole('button', { name: /sign in/i })).toBeVisible();
	});

	test('shows error on empty form submission', async ({ page }) => {
		await page.goto('/login');
		await page.getByRole('button', { name: /sign in/i }).click();
		await expect(page.locator('text=Email and password are required')).toBeVisible();
	});

	test('shows error on invalid credentials', async ({ page }) => {
		await page.goto('/login');
		await page.fill('#email', 'wrong@example.com');
		await page.fill('#password', 'wrongpass');
		await page.getByRole('button', { name: /sign in/i }).click();

		await expect(page.locator('text=Invalid')).toBeVisible({ timeout: 10000 });
	});

	test('successful login redirects to dashboard', async ({ page }) => {
		// First register a user via API
		const email = `test-${Date.now()}@example.com`;
		const password = 'Password123';

		const res = await page.request.post(`${API_BASE}/auth/register`, {
			data: { email, password, full_name: 'Test User' },
		});
		expect(res.status()).toBe(201);
		const token = (await res.json()).token;
		expect(token).toBeDefined();

		// Login via UI
		await page.goto('/login');
		await page.fill('#email', email);
		await page.fill('#password', password);
		await page.getByRole('button', { name: /sign in/i }).click();

		await page.waitForURL(/dashboard/, { timeout: 10000 });
	});
});
