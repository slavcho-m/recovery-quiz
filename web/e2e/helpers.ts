import { expect } from '@playwright/test';
import AxeBuilder from '@axe-core/playwright';
import type { Page } from '@playwright/test';

/** "Question 3 of 12" on screen, or null on any other screen. */
export const counter = (page: Page) => page.getByText(/^Question \d+ of \d+$/);
export const resultHeading = (page: Page) => page.getByRole('heading', { name: 'Your recovery score' });

export async function startQuiz(page: Page) {
  await page.goto('/');
  await page.getByRole('button', { name: 'Start' }).click();
  await expect(counter(page)).toHaveText('Question 1 of 12');
}

/** The text of the question on screen. */
export const questionText = (page: Page) => page.locator('fieldset legend').innerText();

/** Waits until the screen is no longer the one that showed `previous` (next question or the result). */
async function leave(page: Page, previous: string) {
  await page.waitForFunction(
    (prev) => {
      const legend = document.querySelector('fieldset legend');
      return !legend || legend.textContent !== prev;
    },
    previous,
  );
}

/** Taps option number `pick` (0 = first): a pointer tap selects, saves and moves on. */
export async function tapOption(page: Page, pick = 0) {
  const previous = await questionText(page);
  await page.locator('fieldset label').nth(pick).click();
  await leave(page, previous);
}

export async function finishByTapping(page: Page) {
  for (let i = 0; i < 20 && !(await resultHeading(page).isVisible()); i++) {
    await tapOption(page);
  }
  await expect(resultHeading(page)).toBeVisible();
}

/** Zero WCAG 2.2 A/AA violations on what is on screen now. */
export async function expectAccessible(page: Page) {
  // A screen fades in; axe must see the final colours, not a half-transparent frame.
  await page.evaluate(() => Promise.all(document.getAnimations().map((a) => a.finished)));
  const { violations } = await new AxeBuilder({ page })
    .withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'])
    .analyze();
  expect(violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.target.join(' ')).join(', ')}`)).toEqual([]);
}
