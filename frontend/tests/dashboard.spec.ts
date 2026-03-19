import { test, expect } from '@playwright/test';

test.describe('Dashboard', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/');
  });

  test('should load the dashboard page', async ({ page }) => {
    // Verify the dashboard loads without errors
    await expect(page).toHaveURL('/');
  });

  test('should display chat window component', async ({ page }) => {
    // The dashboard contains a ChatWindow component
    // Check for any visible chat elements or the main container
    const chatContainer = page.locator('.h-full');
    await expect(chatContainer).toBeVisible({ timeout: 10000 });
  });

  test('should handle page without crashing', async ({ page }) => {
    // Verify the page loads and doesn't have critical errors
    const errors: string[] = [];
    page.on('console', (msg) => {
      if (msg.type() === 'error') {
        errors.push(msg.text());
      }
    });

    await page.goto('/');
    await page.waitForLoadState('networkidle');

    // Allow WebSocket connection errors (expected when backend isn't running)
    const criticalErrors = errors.filter(
      (e) => !e.includes('WebSocket') && !e.includes('ws://localhost:8080')
    );
    expect(criticalErrors).toHaveLength(0);
  });
});
