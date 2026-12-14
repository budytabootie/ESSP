/**
 * End-to-end UI verification for the admin console.
 *
 * Run against a live dev server:  npm run verify:ui
 * Requires the API at NEXT_PUBLIC_API_URL and the dashboard at BASE_URL.
 *
 * Every check prints PASS/FAIL with the measured value, so a claim like
 * "tap targets are 44px" is backed by a number rather than an eyeball.
 */
import { chromium } from 'playwright';

const BASE_URL = process.env.VERIFY_BASE_URL ?? 'http://localhost:3000';
const EMAIL = process.env.VERIFY_EMAIL ?? 'admin@essp.local';
const PASSWORD = process.env.VERIFY_PASSWORD ?? 'admin123';

const results = [];
const record = (name, pass, detail) => {
  results.push({ name, pass, detail });
  console.log(`${pass ? 'PASS' : 'FAIL'}  ${name}${detail ? `  (${detail})` : ''}`);
};

// Injected into every page: contrast helpers usable from page.evaluate.
const CONTRAST_INIT = `
window.__contrast = (() => {
  const cv = document.createElement('canvas');
  cv.width = cv.height = 1;
  const ctx = cv.getContext('2d', { willReadFrequently: true });
  const parse = (s) => {
    ctx.clearRect(0, 0, 1, 1);
    ctx.fillStyle = '#000';
    ctx.fillStyle = s;
    ctx.fillRect(0, 0, 1, 1);
    const d = ctx.getImageData(0, 0, 1, 1).data;
    return [d[0], d[1], d[2], d[3] / 255];
  };
  const lin = (v) => {
    v /= 255;
    return v <= 0.04045 ? v / 12.92 : Math.pow((v + 0.055) / 1.055, 2.4);
  };
  const lum = ([r, g, b]) => 0.2126 * lin(r) + 0.7152 * lin(g) + 0.0722 * lin(b);
  const over = (fg, bg) => {
    const a = fg[3];
    return [0, 1, 2].map((i) => fg[i] * a + bg[i] * (1 - a));
  };
  return {
    parse,
    over,
    ratio: (a, b) => {
      const la = lum(a);
      const lb = lum(b);
      return (Math.max(la, lb) + 0.05) / (Math.min(la, lb) + 0.05);
    },
    bgOf: (el) => {
      let cur = el;
      let acc = [0, 0, 0, 0];
      let depth = 0;
      while (cur && depth < 20) {
        const bg = parse(getComputedStyle(cur).backgroundColor);
        if (bg[3] > 0) {
          acc = over(acc, bg);
          if (bg[3] >= 0.99) return acc;
        }
        cur = cur.parentElement;
        depth++;
      }
      return over(acc, [255, 255, 255, 1]);
    },
  };
})();
`;

async function login(page) {
  await page.addInitScript(CONTRAST_INIT);
  await page.goto(`${BASE_URL}/login`, { waitUntil: 'networkidle' });
  await page.fill('input[type="email"]', EMAIL);
  await page.fill('input[type="password"]', PASSWORD);
  await page.click('button[type="submit"]');
  await page.waitForURL('**/dashboard', { timeout: 20000 });
}

const browser = await chromium.launch(
  // Use the system Edge when Playwright's bundled Chromium is not installed.
  process.env.PLAYWRIGHT_CHROMIUM_PATH
    ? { executablePath: process.env.PLAYWRIGHT_CHROMIUM_PATH }
    : process.platform === 'win32'
      ? { executablePath: 'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe' }
      : {}
);
const errors = [];

try {
  // ---------- 1. Tap targets at phone width ----------
  {
    const ctx = await browser.newContext({
      viewport: { width: 375, height: 812 },
      hasTouch: true,
      isMobile: true,
    });
    const page = await ctx.newPage();
    page.on('pageerror', (e) => errors.push(e.message));
    await login(page);

    const pages = ['', '/tenants', '/webhooks', '/admin-users'];
    const undersized = [];
    for (const slug of pages) {
      await page.goto(`${BASE_URL}/dashboard${slug}`, { waitUntil: 'networkidle' });
      await page.waitForTimeout(700);
      const found = await page.evaluate(() => {
        const out = [];
        for (const el of document.querySelectorAll(
          'button, a[href], [role="menuitem"], select'
        )) {
          const r = el.getBoundingClientRect();
          const cs = getComputedStyle(el);
          if (cs.visibility === 'hidden' || cs.display === 'none') continue;
          if (r.width === 0 || r.height === 0) continue;
          if (r.width < 44 || r.height < 44) {
            out.push({
              label:
                el.getAttribute('aria-label') || (el.textContent || '').trim().slice(0, 24),
              w: Math.round(r.width),
              h: Math.round(r.height),
            });
          }
        }
        return out;
      });
      undersized.push(...found.map((f) => ({ ...f, page: slug || '/dashboard' })));
    }
    record(
      'tap targets >= 44x44 at 375px (coarse pointer)',
      undersized.length === 0,
      undersized.length
        ? `${undersized.length} undersized: ${JSON.stringify(undersized.slice(0, 5))}`
        : 'all controls measured'
    );

    const media = await page.evaluate(() => {
      const btn = [...document.querySelectorAll('button')].find((b) =>
        /New Admin|New Tenant|New Webhook/.test(b.textContent ?? '')
      );
      const cs = btn ? getComputedStyle(btn) : null;
      return {
        coarse: matchMedia('(pointer: coarse)').matches,
        narrow: matchMedia('(max-width: 767px)').matches,
        anyPointerCoarse: matchMedia('(any-pointer: coarse)').matches,
        sample: btn
          ? {
              text: (btn.textContent ?? '').trim().slice(0, 20),
              slot: btn.getAttribute('data-slot'),
              height: cs.height,
              minHeight: cs.minHeight,
              classes: btn.className.slice(0, 90),
            }
          : null,
      };
    });
    record(
      'touch media query matches in the emulated phone context',
      media.coarse || media.narrow,
      JSON.stringify({ ...media, sample: media.sample })
    );

    // ---------- 2. cursor: pointer ----------
    const cursors = await page.evaluate(() => {
      const sample = [
        document.querySelector('button'),
        document.querySelector('[role="menuitem"]'),
        document.querySelector('a[href]'),
      ].filter(Boolean);
      return sample.map((el) => ({
        tag: el.tagName,
        cursor: getComputedStyle(el).cursor,
      }));
    });
    record(
      'enabled controls show cursor: pointer',
      cursors.length > 0 && cursors.every((c) => c.cursor === 'pointer'),
      JSON.stringify(cursors)
    );

    await ctx.close();
  }

  // ---------- 3. Focus ring visibility ----------
  {
    const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
    const page = await ctx.newPage();
    await login(page);

    for (const scheme of ['light', 'dark']) {
      await page.emulateMedia({ colorScheme: scheme });
      await page.goto(`${BASE_URL}/dashboard/tenants`, { waitUntil: 'networkidle' });
      await page.evaluate(() => localStorage.removeItem('essp-theme'));
      await page.reload({ waitUntil: 'networkidle' });
      await page.waitForTimeout(600);

      // Focus the search input, then read the ring color actually painted.
      const probe = await page.evaluate((schemeName) => {
        const { parse, over, ratio } = window.__contrast;
        const btn = document.querySelector('button');
        if (!btn) return { error: 'no button' };
        btn.focus();
        const cs = getComputedStyle(btn);
        const ringRaw = cs.getPropertyValue('--ring').trim();
        const body = parse(getComputedStyle(document.body).backgroundColor);
        const ring = parse(ringRaw || 'transparent');
        const ringOnSurface = ring[3] > 0 ? over(ring, body) : null;
        return {
          scheme: schemeName,
          ringRaw,
          ringAlpha: ring[3],
          ratioOnBody: ringOnSurface ? Math.round(ratio(ringOnSurface, body) * 100) / 100 : null,
          outlineStyle: cs.outlineStyle,
          boxShadow: cs.boxShadow !== 'none',
        };
      }, scheme);

      record(
        `focus ring resolves to a solid color in ${scheme}`,
        probe.ratioOnBody !== null && probe.ratioOnBody >= 3,
        `--ring=${probe.ringRaw} alpha=${probe.ringAlpha} contrast=${probe.ratioOnBody}`
      );
    }
    await ctx.close();
  }

  // ---------- 4. ConfirmDialog behavior ----------
  {
    const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
    const page = await ctx.newPage();
    page.on('pageerror', (e) => errors.push(e.message));
    await login(page);
    await page.goto(`${BASE_URL}/dashboard/tenants`, { waitUntil: 'networkidle' });
    await page.waitForTimeout(900);

    // Native confirm() would block the page; assert it is never used.
    let nativeConfirmUsed = false;
    page.on('dialog', async (d) => {
      nativeConfirmUsed = true;
      await d.dismiss();
    });

    const deleteBtn = page.locator('button[aria-label^="Delete tenant"]').first();
    await deleteBtn.click();
    await page.waitForTimeout(600);

    const dialog = await page.evaluate(() => {
      const d = document.querySelector('[data-slot="dialog-content"]');
      if (!d) return null;
      const title = d.querySelector('[data-slot="dialog-title"]');
      const desc = d.querySelector('[data-slot="dialog-description"]');
      return {
        title: title?.textContent?.trim() ?? '',
        description: desc?.textContent?.trim() ?? '',
        hasCancel: [...d.querySelectorAll('button')].some((b) =>
          /cancel/i.test(b.textContent ?? '')
        ),
      };
    });

    record(
      'ConfirmDialog opens instead of window.confirm',
      Boolean(dialog) && !nativeConfirmUsed,
      dialog ? `title="${dialog.title}"` : 'no dialog rendered'
    );
    record(
      'ConfirmDialog names the record and the consequence',
      Boolean(dialog && /tenant/i.test(dialog.title) && dialog.description.length > 40),
      dialog ? `${dialog.description.length} chars of description` : 'none'
    );
    record('ConfirmDialog offers Cancel', Boolean(dialog?.hasCancel), '');

    // Escape closes it.
    await page.keyboard.press('Escape');
    await page.waitForTimeout(500);
    const closed = (await page.locator('[data-slot="dialog-content"]').count()) === 0;
    record('ConfirmDialog closes on Escape', closed, '');

    await ctx.close();
  }

  // ---------- 5. TableError on API failure ----------
  {
    const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
    const page = await ctx.newPage();
    await login(page);

    // Fail every admin API call, then load a page that fetches data.
    // Predicate matcher: the API lives on a different origin, so a path
    // glob is easier to get wrong than checking the pathname directly.
    // Auth endpoints stay up so the session survives to the page under test.
    await ctx.route(
      (url) => url.pathname.startsWith('/admin/') && !url.pathname.startsWith('/admin/auth/'),
      (route) => route.abort('failed')
    );
    await page.goto(`${BASE_URL}/dashboard/tenants`, { waitUntil: 'domcontentloaded' });
    await page.waitForTimeout(2500);

    const state = await page.evaluate(() => {
      const alert = document.querySelector('[role="alert"]');
      const retry = [...document.querySelectorAll('button')].find((b) =>
        /try again/i.test(b.textContent ?? '')
      );
      const empty = document.body.textContent?.includes('No tenants yet') ?? false;
      return {
        hasAlert: Boolean(alert),
        alertText: alert?.textContent?.trim().slice(0, 80) ?? '',
        hasRetry: Boolean(retry),
        showsEmptyState: empty,
        bodySample: (document.body.textContent ?? '').trim().slice(0, 160),
      };
    });

    record(
      'API failure shows an error state, not an empty state',
      state.hasAlert && !state.showsEmptyState,
      `alert="${state.alertText}" body="${state.bodySample}"`
    );
    record('error state offers a retry action', state.hasRetry, '');
    await ctx.close();
  }

  // ---------- 6. Loading state is announced ----------
  {
    const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
    const page = await ctx.newPage();
    await login(page);

    await ctx.route('**/admin/tenants**', async (route) => {
      await new Promise((r) => setTimeout(r, 2500));
      await route.continue();
    });
    await page.goto(`${BASE_URL}/dashboard/tenants`, { waitUntil: 'domcontentloaded' });
    await page.waitForTimeout(400);

    const loading = await page.evaluate(() => {
      // react-hot-toast also renders a role="status" container, so pick the
      // one that actually carries a label.
      const statuses = [...document.querySelectorAll('[role="status"]')];
      const labelled = statuses.find((s) => (s.textContent ?? '').trim().length > 0);
      return {
        count: statuses.length,
        hasStatus: Boolean(labelled),
        text: labelled?.textContent?.trim() ?? '',
      };
    });
    record(
      'loading state exposes a text label to assistive tech',
      loading.hasStatus && loading.text.length > 0,
      `role=status text="${loading.text}"`
    );
    await ctx.close();
  }

  // ---------- 7. Contrast sweep, both themes ----------
  {
    for (const scheme of ['light', 'dark']) {
      const ctx = await browser.newContext({
        viewport: { width: 1440, height: 1000 },
        colorScheme: scheme,
      });
      const page = await ctx.newPage();
      page.on('pageerror', (e) => errors.push(e.message));
      await login(page);

      const violations = [];
      for (const slug of [
        '',
        '/tenants',
        '/environments',
        '/api-keys',
        '/provider-configs',
        '/scenarios',
        '/webhooks',
        '/transactions',
        '/audit-logs',
        '/admin-users',
      ]) {
        await page.goto(`${BASE_URL}/dashboard${slug}`, { waitUntil: 'networkidle' });
        await page.waitForTimeout(700);
        const found = await page.evaluate(() => {
          const { parse, over, ratio, bgOf } = window.__contrast;
          const out = [];
          for (const el of document.querySelectorAll('p, span, td, th, h1, h2, a, button, label')) {
            if (el.children.length > 0) continue;
            const txt = (el.textContent || '').trim();
            if (!txt) continue;
            const cs = getComputedStyle(el);
            if (cs.visibility === 'hidden' || cs.display === 'none' || cs.opacity === '0') continue;
            const r = el.getBoundingClientRect();
            if (r.width < 2 || r.height < 2) continue;
            const fg = parse(cs.color);
            if (fg[3] < 0.1) continue;
            const bg = bgOf(el);
            const ratioValue = ratio(over(fg, bg), bg);
            const size = parseFloat(cs.fontSize);
            const bold = parseInt(cs.fontWeight, 10) >= 600;
            const threshold = size >= 24 || (size >= 18.66 && bold) ? 3 : 4.5;
            if (ratioValue < threshold) {
              out.push({ text: txt.slice(0, 40), ratio: Math.round(ratioValue * 100) / 100, threshold });
            }
          }
          return out.slice(0, 5);
        });
        violations.push(...found.map((v) => ({ ...v, page: slug || '/dashboard' })));
      }

      record(
        `WCAG AA text contrast across 10 pages (${scheme})`,
        violations.length === 0,
        violations.length ? JSON.stringify(violations.slice(0, 3)) : '0 violations'
      );
      await ctx.close();
    }
  }

  record('no uncaught page errors during the run', errors.length === 0, errors.slice(0, 3).join(' | '));

  // ---------- 8. Every page loads its data ----------
  {
    const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
    const page = await ctx.newPage();
    page.on('pageerror', (e) => errors.push(e.message));
    await login(page);

    const pages = [
      ['', 'dashboard'],
      ['/tenants', 'tenants'],
      ['/environments', 'environments'],
      ['/api-keys', 'api-keys'],
      ['/provider-configs', 'provider-configs'],
      ['/scenarios', 'scenarios'],
      ['/webhooks', 'webhooks'],
      ['/transactions', 'transactions'],
      ['/audit-logs', 'audit-logs'],
      ['/admin-users', 'admin-users'],
    ];

    const broken = [];
    for (const [slug, name] of pages) {
      await page.goto(`${BASE_URL}/dashboard${slug}`, { waitUntil: 'networkidle' });
      await page.waitForTimeout(900);
      const state = await page.evaluate(() => ({
        skeletons: document.querySelectorAll('.animate-pulse').length,
        alerts: [...document.querySelectorAll('[role="alert"]')].map((a) =>
          (a.textContent ?? '').trim().slice(0, 60)
        ),
      }));
      // A skeleton left on screen means the query never settled.
      if (state.skeletons > 0 || state.alerts.length > 0) {
        broken.push({ page: name, ...state });
      }
    }
    record(
      'all 10 pages settle out of loading with no error state',
      broken.length === 0,
      broken.length ? JSON.stringify(broken.slice(0, 3)) : '10/10 loaded'
    );

    // Scope-dependent pages must resolve a tenant + environment automatically.
    const scoped = [];
    for (const slug of ['/api-keys', '/provider-configs', '/webhooks']) {
      await page.goto(`${BASE_URL}/dashboard${slug}`, { waitUntil: 'networkidle' });
      await page.waitForTimeout(1000);
      const picked = await page.evaluate(() =>
        [...document.querySelectorAll('[data-slot="select-trigger"]')].map((t) =>
          (t.textContent ?? '').trim()
        )
      );
      const resolved = picked.length >= 2 && picked.every((v) => v && !/^select/i.test(v));
      if (!resolved) scoped.push({ page: slug, picked });
    }
    record(
      'scoped pages auto-select a tenant that has an environment',
      scoped.length === 0,
      scoped.length ? JSON.stringify(scoped) : 'api-keys, provider-configs, webhooks'
    );

    await ctx.close();
  }

  // ---------- 9. Dashboard shows the documented overview metrics ----------
  {
    const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
    const page = await ctx.newPage();
    page.on('pageerror', (e) => errors.push(e.message));
    await login(page);
    await page.goto(`${BASE_URL}/dashboard`, { waitUntil: 'networkidle' });
    await page.waitForTimeout(1200);

    const cards = await page.evaluate(() =>
      [...document.querySelectorAll('[class*="rounded-xl"][class*="border"]')]
        .map((el) => (el.textContent ?? '').replace(/\s+/g, ' ').trim())
        .filter((t) => t.length > 0 && t.length < 120)
    );
    const joined = cards.join(' | ');
    record(
      'dashboard shows total tenants, active modules and transaction totals',
      /Total tenants/i.test(joined) && /Active modules/i.test(joined) && /Transactions/i.test(joined),
      joined.slice(0, 160)
    );
    record(
      'dashboard shows transaction failure count',
      /Failed transactions/i.test(joined),
      joined.slice(0, 160)
    );
    const bodyText = (await page.textContent('body')) ?? '';
    record(
      'dashboard shows recent activity section',
      /Recent activity/i.test(bodyText),
      ''
    );

    await ctx.close();
  }

  // ---------- 10. Webhook delivery history dialog opens ----------
  {
    const ctx = await browser.newContext({ viewport: { width: 1440, height: 900 } });
    const page = await ctx.newPage();
    page.on('pageerror', (e) => errors.push(e.message));
    await login(page);
    await page.goto(`${BASE_URL}/dashboard/webhooks`, { waitUntil: 'networkidle' });
    await page.waitForTimeout(1200);

    const historyBtn = page.locator('button[aria-label^="Delivery history"]').first();
    if ((await historyBtn.count()) === 0) {
      record('webhook delivery history opens from the row action', false, 'no webhook rows to test');
    } else {
      await historyBtn.click();
      await page.waitForTimeout(900);
      const dialog = await page.evaluate(() => {
        const d = document.querySelector('[data-slot="dialog-content"]');
        if (!d) return null;
        const title = d.querySelector('[data-slot="dialog-title"]');
        return {
          title: title?.textContent?.trim() ?? '',
          text: (d.textContent ?? '').replace(/\s+/g, ' ').trim().slice(0, 140),
        };
      });
      record(
        'webhook delivery history opens from the row action',
        Boolean(dialog && /Delivery history/i.test(dialog.title)),
        dialog ? dialog.text : 'no dialog'
      );
      await page.keyboard.press('Escape');
      await page.waitForTimeout(400);
      const closed = (await page.locator('[data-slot="dialog-content"]').count()) === 0;
      record('delivery history dialog closes on Escape', closed, '');
    }

    await ctx.close();
  }
} finally {
  await browser.close();
}

const failed = results.filter((r) => !r.pass);
console.log(
  `\n${results.length - failed.length}/${results.length} checks passed${failed.length ? `, ${failed.length} FAILED` : ''}`
);
process.exit(failed.length === 0 ? 0 : 1);
