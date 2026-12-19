import { expect, test } from '@playwright/test';
import { expectAccessible } from './helpers';

const arch = (page: import('@playwright/test').Page) => page.locator('#architecture');

test.beforeEach(async ({ page }) => {
  await page.goto('/rundown');
  await expect(page.getByRole('heading', { level: 1, name: 'How Recovery Quiz is built' })).toBeVisible();
});

test('the rundown has no WCAG 2.2 A/AA violations, light and dark', async ({ page }) => {
  await expectAccessible(page);
  await page.emulateMedia({ colorScheme: 'dark' });
  await expectAccessible(page);
});

test('every section is on the page, and the quiz links back', async ({ page }) => {
  await expect(page.getByRole('heading', { level: 2 })).toHaveCount(9);
  await expect(page.getByRole('link', { name: 'Take the quiz' })).toHaveAttribute('href', '/');
});

test('an architecture node opens its panel; no violations with it open', async ({ page }) => {
  await arch(page).getByRole('button', { name: 'CloudFront' }).click();
  const panel = page.getByRole('complementary', { name: 'Component details' }).or(page.locator('aside[aria-label="Component details"]'));
  await expect(panel.getByRole('heading', { name: 'CloudFront' })).toBeVisible();
  await expect(panel.getByRole('link', { name: /ADR: (one origin|CloudFront as the single origin)/ })).toBeVisible();
  await expectAccessible(page);
});

test('"Designed for" adds the dashed nodes with no violations', async ({ page }) => {
  await expect(arch(page).getByRole('button', { name: /^Cognito/ })).toHaveCount(0);
  await arch(page).getByRole('button', { name: 'Designed for' }).click();
  await expect(arch(page).getByRole('button', { name: /^Cognito/ })).toBeVisible();
  await expectAccessible(page);
});

test('"Show as text" works and has no violations, in every diagram section', async ({ page }) => {
  for (const id of ['architecture', 'one-answer', 'question-flow', 'pipeline']) {
    await page.locator(`#${id}`).getByRole('button', { name: 'Show as text' }).click();
    await expect(page.locator(`#${id}`).getByRole('button', { name: 'Show as diagram' })).toBeVisible();
  }
  await expect(arch(page).getByRole('group', { name: /as text/ })).toBeVisible();
  await expectAccessible(page);
});

test('the step-through moves with the buttons', async ({ page }) => {
  const s = page.locator('#one-answer');
  await expect(s.getByText('Step 1 of 7')).toBeVisible();
  await s.getByRole('button', { name: 'Next' }).click();
  await expect(s.getByText('Step 2 of 7')).toBeVisible();
  await s.getByRole('button', { name: 'Back' }).click();
  await expect(s.getByText('Step 1 of 7')).toBeVisible();
});

test('keyboard only: Tab to a node, Enter opens the panel, Esc closes it', async ({ page }) => {
  await arch(page).getByRole('button', { name: 'Designed for' }).focus();
  await page.keyboard.press('Tab'); // Show as text
  await page.keyboard.press('Tab'); // the first node
  const first = arch(page).getByRole('button', { name: 'Browser' });
  await expect(first).toBeFocused();
  await page.keyboard.press('Enter');
  const heading = page.getByRole('heading', { name: 'Browser', level: 3 });
  await expect(heading).toBeVisible();
  await expect(first).toHaveAttribute('aria-pressed', 'true');
  await page.keyboard.press('Escape');
  await expect(first).toHaveAttribute('aria-pressed', 'false');
  await expect(heading).toHaveCount(0);
});

test('the quiz start screen links to the rundown', async ({ page }) => {
  await page.goto('/');
  await page.getByRole('link', { name: 'How this was built' }).click();
  await expect(page).toHaveURL(/\/rundown$/);
  await expect(page.getByRole('heading', { level: 1, name: 'How Recovery Quiz is built' })).toBeVisible();
});
