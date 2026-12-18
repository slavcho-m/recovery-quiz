import { expect, test } from '@playwright/test';
import { counter, expectAccessible, finishByTapping, questionText, resultHeading, startQuiz, tapOption } from './helpers';

test('a whole quiz by tapping the first option shows the full result', async ({ page }) => {
  await startQuiz(page);
  await finishByTapping(page);

  await expect(page.getByRole('img', { name: /^Recovery score \d+ out of 100, .+/ })).toBeVisible();
  await expect(page.getByRole('meter')).toHaveCount(4);
  for (const name of ['Sleep', 'Training', 'Wellbeing', 'Stress']) {
    await expect(page.getByRole('meter', { name })).toBeVisible();
  }
  const suggestions = await page.getByText('Because you answered').count();
  expect(suggestions).toBeGreaterThanOrEqual(2);
  expect(suggestions).toBeLessThanOrEqual(3);
  await expect(page.getByRole('button', { name: 'View as FHIR record' })).toBeVisible();
});

test('going back and changing an answer changes the questions that follow', async ({ page }) => {
  await startQuiz(page);
  // The four openers first; the fifth question is a follow-up chosen by the first answer.
  for (let i = 0; i < 4; i++) await tapOption(page, 0);
  await expect(counter(page)).toHaveText('Question 5 of 12');
  const followUpBefore = await questionText(page);

  for (let i = 0; i < 4; i++) await page.getByRole('button', { name: 'Back' }).click();
  await expect(counter(page)).toHaveText('Question 1 of 12');
  await tapOption(page, 1); // a different sleep answer
  // Unchanged answers just move on.
  for (let i = 0; i < 3; i++) await tapOption(page, 0);
  await expect(counter(page)).toHaveText('Question 5 of 12');
  expect(await questionText(page)).not.toBe(followUpBefore);
});

test('a refresh mid-quiz offers to resume on the same question', async ({ page }) => {
  await startQuiz(page);
  await tapOption(page);
  await tapOption(page);
  await expect(counter(page)).toHaveText('Question 3 of 12');
  const where = await questionText(page);

  await page.reload();
  await expect(page.getByRole('heading', { name: 'Pick up where you left off?' })).toBeVisible();
  await page.getByRole('button', { name: 'Continue' }).click();
  await expect(counter(page)).toHaveText('Question 3 of 12');
  expect(await questionText(page)).toBe(where);
});

test('a double click on an option saves once', async ({ page }) => {
  await startQuiz(page);
  const puts: string[] = [];
  page.on('request', (r) => {
    if (r.method() === 'PUT') puts.push(r.url());
  });
  await page.locator('fieldset label').first().dblclick();
  await expect(counter(page)).toHaveText('Question 2 of 12');
  expect(puts).toHaveLength(1);
});

test('the quiz can be finished with the keyboard alone', async ({ page }) => {
  await startQuiz(page);
  for (let i = 0; i < 20 && !(await resultHeading(page).isVisible()); i++) {
    const previous = await questionText(page);
    // Focus starts on the question; Tab enters the options, an arrow selects, Tab reaches Next.
    await page.keyboard.press('Tab');
    await page.keyboard.press('ArrowDown');
    await page.keyboard.press('Tab');
    await page.keyboard.press('Enter');
    await page.waitForFunction((prev) => {
      const legend = document.querySelector('fieldset legend');
      return !legend || legend.textContent !== prev;
    }, previous);
  }
  await expect(resultHeading(page)).toBeVisible();
});

test('the FHIR link downloads a QuestionnaireResponse', async ({ page }) => {
  await startQuiz(page);
  await finishByTapping(page);
  const download = page.waitForEvent('download');
  await page.getByRole('button', { name: 'View as FHIR record' }).click();
  const file = await download;
  expect(file.suggestedFilename()).toBe('recovery-quiz-response.json');
  const stream = await file.createReadStream();
  const chunks: Buffer[] = [];
  for await (const chunk of stream) chunks.push(chunk as Buffer);
  expect(JSON.parse(Buffer.concat(chunks).toString('utf8')).resourceType).toBe('QuestionnaireResponse');
});

test.describe('accessibility (WCAG 2.2 A and AA)', () => {
  test('start screen', async ({ page }) => {
    await page.goto('/');
    await expect(page.getByRole('button', { name: 'Start' })).toBeVisible();
    await expectAccessible(page);
  });

  test('a question', async ({ page }) => {
    await startQuiz(page);
    await expectAccessible(page);
  });

  test('the result', async ({ page }) => {
    await startQuiz(page);
    await finishByTapping(page);
    await page.getByText('Because you answered').first().click();
    await expectAccessible(page);
  });

  test('the expired state', async ({ page }) => {
    await page.addInitScript(() => localStorage.setItem('rq.sessionId', 'A'.repeat(22)));
    await page.goto('/');
    await expect(page.getByRole('heading', { name: /couldn.t find that session/ })).toBeVisible();
    await expectAccessible(page);
  });
});
