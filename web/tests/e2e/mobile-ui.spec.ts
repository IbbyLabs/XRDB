import { test, expect } from '@playwright/test';

test.describe('touch layout', () => {
  // hasTouch is what flips `(pointer: coarse)`; spreading a whole device
  // descriptor here would force a new worker.
  test.use({ hasTouch: true, isMobile: true, viewport: { width: 390, height: 844 } });

  test('standalone secondary links are thumb-sized', async ({ page }) => {
    await page.goto('/');
    const footerLinks = page.locator('footer .foot-links a');
    await expect(footerLinks.first()).toBeVisible();

    for (const box of await footerLinks.evaluateAll(els =>
      els.map(e => e.getBoundingClientRect().height))) {
      expect(box).toBeGreaterThanOrEqual(44);
    }
    // The server-keys list with its docs links lives behind the admin gate
    // now, so the footer is the standalone link a test can reach without a key.
  });

  test('preview actions sit in even rows, never one stranded button', async ({ page }) => {
    await page.goto('/configurator-classic');
    const actions = page.locator('.preview-actions');
    await expect(actions).toBeVisible();

    const rows = await actions.evaluate(el => {
      const tops = [...el.children].map(c => Math.round(c.getBoundingClientRect().top));
      return [...new Set(tops)].map(t => tops.filter(x => x === t).length);
    });
    expect(rows.length).toBeGreaterThan(0);
    // a lone button on its own row is the layout this guards against
    expect(rows.filter(n => n === 1)).toHaveLength(0);
  });
});

test('the footer credits IbbyLabs and links every way to reach the developer', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.goto('/');
  await expect(page.locator('footer .credit')).toHaveAttribute('href', 'https://ibbylabs.dev');
  for (const href of ['https://discord.ibbylabs.dev', 'https://dm.ibbylabs.dev', 'https://kofi.ibbylabs.dev']) {
    await expect(page.locator(`footer .foot-links a[href="${href}"]`)).toHaveCount(1);
  }
});
