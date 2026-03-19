import { test, expect } from '@playwright/test';

test.describe('Navigation', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/');
  });

  test('should navigate to projects page', async ({ page }) => {
    await page.goto('/projects');
    await expect(page).toHaveURL(/.*projects/);
  });

  test('should navigate to analytics page', async ({ page }) => {
    await page.goto('/analytics');
    await expect(page).toHaveURL(/.*analytics/);
  });

  test('should navigate to settings page', async ({ page }) => {
    await page.goto('/settings');
    await expect(page).toHaveURL(/.*settings/);
  });

  test('should navigate back to dashboard from other pages', async ({ page }) => {
    // Navigate to projects first
    await page.goto('/projects');
    await expect(page).toHaveURL(/.*projects/);

    // Navigate back to dashboard via direct URL
    await page.goto('/');
    await expect(page).toHaveURL('/');
  });

  test('should handle mobile routes', async ({ page }) => {
    // Test mobile dashboard
    await page.goto('/m');
    await expect(page).toHaveURL('/m');

    // Test mobile projects
    await page.goto('/m/projects');
    await expect(page).toHaveURL(/.*\/m\/projects/);

    // Test mobile analytics
    await page.goto('/m/analytics');
    await expect(page).toHaveURL(/.*\/m\/analytics/);

    // Test mobile settings
    await page.goto('/m/settings');
    await expect(page).toHaveURL(/.*\/m\/settings/);
  });
});
