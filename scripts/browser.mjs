// Checks the running site in Chromium: axe (WCAG 2.2 AA) on each kind of
// page in light and dark at 390 and 1440 pixels, no sideways scroll, the
// weight of each page before images, no request to another site, no
// cookie for a visitor, the keyboard (the skip link first, every focus
// visible), and the pages without JavaScript. With --shots <dir> it saves
// screenshots.
//
//   SITE=http://localhost:8490 node scripts/browser.mjs [--shots dir]
//
// Playwright and axe-core come from PLAYWRIGHT_MODULES, a node_modules
// directory that has @playwright/test and @axe-core/playwright (such as a
// Pannier checkout's admin/node_modules after npm ci).
import { createRequire } from 'node:module';
import { mkdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

const modules = process.env.PLAYWRIGHT_MODULES;
if (!modules) {
    console.error('Set PLAYWRIGHT_MODULES to a node_modules directory with @playwright/test and @axe-core/playwright.');
    process.exit(2);
}
const require = createRequire(join(modules, 'noop.js'));
const { chromium } = require('@playwright/test');
const axeSource = readFileSync(require.resolve('axe-core/axe.min.js'), 'utf8');

const site = (process.env.SITE || 'http://localhost:8490').replace(/\/$/, '');
const shotsAt = process.argv.indexOf('--shots');
const shots = shotsAt > 0 ? process.argv[shotsAt + 1] : '';
if (shots) mkdirSync(shots, { recursive: true });

const pages = [
    ['home', '/'],
    ['guides', '/guides'],
    ['guide', '/guides/forms'],
    ['guide-long', '/guides/api'],
    ['search', '/guides/search?q=upload'],
    ['changelog', '/changelog'],
    ['starters', '/starters'],
    ['page', '/about'],
    ['notfound', '/guides/uplaod-folders'],
];
const budget = 200 * 1024;
let failures = 0;
const fail = (msg) => { failures++; console.log('  ✗ ' + msg); };

const browser = await chromium.launch();
for (const [name, path] of pages) {
    for (const width of [390, 1440]) {
        for (const scheme of ['light', 'dark']) {
            const label = `${name} ${width} ${scheme}`;
            const context = await browser.newContext({ viewport: { width, height: 900 }, colorScheme: scheme, reducedMotion: 'reduce' });
            const page = await context.newPage();
            const sizes = [];
            const foreign = [];
            page.on('requestfinished', (req) => {
                const url = new URL(req.url());
                if (url.origin !== new URL(site).origin) foreign.push(req.url());
                if (req.resourceType() === 'image') return;
                // What crossed the network: compressed bodies, as sent.
                sizes.push(req.sizes().then((s) => s.responseBodySize).catch(() => 0));
            });
            const res = await page.goto(site + path, { waitUntil: 'networkidle' });
            if (!res) { fail(`${label}: no answer`); continue; }
            const status = res.status();
            if (status !== (name === 'notfound' ? 404 : 200)) fail(`${label}: status ${status}`);
            await page.evaluate(axeSource);
            const result = await page.evaluate(() => window.axe.run(document, {
                runOnly: { type: 'tag', values: ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'] },
            }));
            for (const v of result.violations) {
                fail(`${label}: axe ${v.id} (${v.impact}): ${v.help} — ${v.nodes.slice(0, 3).map((n) => n.target.join(' ')).join(', ')}`);
            }
            const over = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth);
            if (over > 0) fail(`${label}: scrolls sideways by ${over}px`);
            if (foreign.length) fail(`${label}: asked another site for ${foreign.join(', ')}`);
            const cookies = await context.cookies();
            if (cookies.length) fail(`${label}: set cookies ${cookies.map((c) => c.name).join(', ')}`);
            if (width === 390 && scheme === 'light') {
                const bytes = (await Promise.all(sizes)).reduce((a, b) => a + b, 0);
                const kb = Math.round(bytes / 1024);
                console.log(`  ${name}: ${kb} KB sent before images`);
                if (bytes > budget) fail(`${label}: ${kb} KB before images, over 200 KB`);
                // The keyboard: the skip link comes first, and every stop
                // shows where the focus is.
                await page.keyboard.press('Tab');
                const first = await page.evaluate(() => document.activeElement && document.activeElement.className);
                if (first !== 'skip') fail(`${label}: the first tab stop is "${first}", not the skip link`);
                for (let i = 0; i < 25; i++) {
                    const shown = await page.evaluate(() => {
                        const el = document.activeElement;
                        if (!el || el === document.body) return true;
                        const s = getComputedStyle(el);
                        const r = el.getBoundingClientRect();
                        return (s.outlineStyle !== 'none' && parseFloat(s.outlineWidth) > 0) || s.boxShadow !== 'none' || r.width === 0;
                    });
                    if (!shown) { fail(`${label}: tab stop ${i + 2} has no visible focus`); break; }
                    await page.keyboard.press('Tab');
                }
            }
            if (shots && (width === 1440 || scheme === 'light')) {
                await page.evaluate(async () => {
                    if (document.activeElement) document.activeElement.blur();
                    scrollTo(0, 0);
                    document.querySelectorAll('img').forEach((i) => { i.loading = 'eager'; });
                    await Promise.all([...document.images].map((i) => i.decode().catch(() => {})));
                });
                await page.screenshot({ path: join(shots, `${name}-${scheme}-${width}.png`), fullPage: width === 390 || name !== 'guide-long' });
            }
            await context.close();
        }
    }
    // Without JavaScript: the page shows, the search form submits.
    const context = await browser.newContext({ javaScriptEnabled: false, viewport: { width: 1440, height: 900 } });
    const page = await context.newPage();
    const res = await page.goto(site + path);
    if (!res || res.status() >= 500) fail(`${name} without JavaScript: ${res && res.status()}`);
    await context.close();
}
// The search works without JavaScript: the form leads to results.
{
    const context = await browser.newContext({ javaScriptEnabled: false, viewport: { width: 1440, height: 900 } });
    const page = await context.newPage();
    await page.goto(site + '/guides');
    await page.fill('#q-side', 'passkey');
    await page.press('#q-side', 'Enter');
    await page.waitForLoadState();
    const found = await page.locator('.result-list li').count();
    if (!found) fail('search without JavaScript found nothing for "passkey"');
    else console.log(`  search without JavaScript: ${found} results for "passkey"`);
    await context.close();
}
// As one types, with JavaScript: results appear under the box.
{
    const context = await browser.newContext({ viewport: { width: 1440, height: 900 } });
    const page = await context.newPage();
    await page.goto(site + '/guides/forms');
    await page.fill('#q-side', 'trailing sla');
    await page.waitForSelector('#live-q-side:not([hidden]) li', { timeout: 3000 }).catch(() => {});
    const live = await page.locator('#live-q-side li').count();
    if (!live) fail('no results as one types "trailing sla"');
    else console.log(`  as one types "trailing sla": ${live} results`);
    await page.keyboard.press('ArrowDown');
    const focused = await page.evaluate(() => document.activeElement && document.activeElement.closest('.live-results') !== null);
    if (!focused) fail('ArrowDown does not reach the first result');
    if (shots) await page.screenshot({ path: join(shots, 'search-as-you-type-light-1440.png') });
    await context.close();
}
await browser.close();
console.log(failures ? `${failures} problems` : 'Browser checks passed.');
process.exit(failures ? 1 : 0);
